import Foundation
import OSLog
import Observation
import OmasivKit
import OmasivSync

/// The app's state: the accounts and sites on this device, kept in step with the user's other devices through iCloud
/// (ADR 0099), and the calls that change them.
@MainActor
@Observable
public final class AppModel {
    public private(set) var sites: [Site] = []
    /// A note about the sign-in sync that did not finish. It is information, not a failure: the sites still sync (ADR 0121).
    public private(set) var signInNote: String?
    public private(set) var accounts: [SyncedAccount] = []
    /// Each site's counts, from its overview on this device. Filled by refreshHealth().
    public private(set) var health: [UUID: SiteHealth] = [:]
    /// Sites whose overview read has not finished yet, so a slow read is not started again.
    private var healthReading: Set<UUID> = []
    /// Each site's last deploy on the publish branch, from the last Refresh that asked for deploys.
    public private(set) var deploy: [UUID: DeployHealth] = [:]
    /// This device's saves, publishes and syncs, oldest first (ADR 0104).
    public private(set) var activity: [ActivityEvent] = []
    /// False until the state has been read and merged with iCloud.
    public private(set) var loaded = false
    public private(set) var problem: String?

    public let credentials: CredentialStore
    public let signIn: SignInClient
    public let client: SiteClient
    private var state = DeviceState()
    private let deviceStore: DeviceStateStore
    private let namespace: String
    /// The key-value store the state used before CloudKit (ADR 0122). Read once, to bring the list over.
    private let legacyKeyValues: KeyValueBacking?
    /// Whether this device syncs through iCloud (ADR 0110). Off until the device has decided.
    public private(set) var iCloudSync = false
    /// When this device last merged with iCloud. Nil while sync is off or before the first merge (ADR 0112).
    public private(set) var lastSynced: Date?
    /// True while a sync with iCloud is running, so the settings page can show progress (ADR 0122).
    public private(set) var isSyncing = false
    private let dataDir: URL
    private let githubAppSlug: String

    /// - Parameters:
    ///   - cloud: where the state is synced: CloudKit for the app, memory for tests (ADR 0122).
    ///   - legacyKeyValues: the iCloud key-value store the app used before CloudKit. Its list is merged once, on the first load.
    ///   - namespace: "" for the release app, "dev" for a debug build (ADR 0097, ADR 0099).
    public init(
        dataDir: URL, credentials: CredentialStore, signIn: SignInClient, cloud: StateBacking,
        legacyKeyValues: KeyValueBacking? = nil, namespace: String, githubAppSlug: String = ""
    ) {
        self.githubAppSlug = githubAppSlug
        self.dataDir = dataDir
        self.credentials = credentials
        self.signIn = signIn
        self.client = SiteClient(dataDir: dataDir, credentials: credentials, signIn: signIn)
        self.deviceStore = DeviceStateStore(backing: cloud, namespace: namespace)
        self.namespace = namespace
        self.legacyKeyValues = legacyKeyValues
    }

    /// Reads this device's copy, merges it with iCloud and publishes the result. A list written by an earlier shell
    /// build is brought over the first time, if it exists.
    public func load() async {
        activity = (try? activityLog.load()) ?? []
        loadICloudSetting()
        try? await credentials.setSynchronizable(iCloudSync)
        do {
            state = try readLocal() ?? migratedSites()
            try migrateLegacyState()
            try await syncNow()
            try await migrateSiteIDs()
            problem = nil
        } catch {
            problem = Self.describe(error)
        }
        loaded = true
    }

    /// Merges with iCloud and publishes, so a change made on another device shows here. The app calls it when it comes
    /// to the foreground (ADR 0109).
    public func refresh() async {
        isSyncing = true
        defer { isSyncing = false }
        do {
            try await syncNow()
            try await migrateSiteIDs()
            problem = nil
        } catch {
            problem = Self.describe(error)
        }
    }

    /// Moves sites whose ids are not derived from their repository (ADR 0109). Their clones follow, and the change syncs.
    private func migrateSiteIDs() async throws {
        let (migrated, moves) = state.migratingSiteIDs(now: Date())
        guard !moves.isEmpty else { return }
        for move in moves {
            moveClone(from: move.from, to: move.to)
        }
        state = migrated
        try await syncNow()
    }

    /// Moves a clone folder to its new site id, when the new folder does not exist yet. Otherwise the old clone stays.
    private func moveClone(from old: UUID, to new: UUID) {
        let fm = FileManager.default
        let source = client.folder(for: Site(id: old, name: "", url: ""))
        let target = client.folder(for: Site(id: new, name: "", url: ""))
        guard fm.fileExists(atPath: source.path), !fm.fileExists(atPath: target.path) else { return }
        try? fm.moveItem(at: source, to: target)
    }

    /// Turns iCloud sync on or off for this device (ADR 0110). Turning it on merges what iCloud holds. Turning it off
    /// keeps this device's list and stops further changes from moving; it does not change what iCloud holds.
    /// A failure to move sign-ins into iCloud Keychain does not stop the sites: it leaves a note instead (ADR 0121).
    public func setICloudSync(_ on: Bool) async throws {
        signInNote = nil
        do {
            try await credentials.setSynchronizable(on)
        } catch {
            Self.log.error(
                "sign-in sync (on: \(on, privacy: .public)) failed: \(String(describing: error), privacy: .public)")
            signInNote = "Sign-ins did not move to iCloud on this device. Sign in again here to keep them."
        }
        try DeviceSettingsStore(file: settingsFile).save(DeviceSettings(iCloudSync: on))
        iCloudSync = on
        Self.log.info("sites sync set to \(on, privacy: .public)")
        try await syncNow()
        Self.log.info("sites merged with iCloud: \(self.state.activeSites.count, privacy: .public) listed")
    }

    private static let log = Logger(subsystem: "app.omasiv", category: "sync")

    /// Turns iCloud sync on for this device and merges what iCloud holds. Returns whether iCloud has any sites. The
    /// onboarding's "Restore from iCloud" calls it (ADR 0110).
    public func restoreFromICloud() async throws -> Bool {
        try await setICloudSync(true)
        return !state.activeSites.isEmpty
    }

    /// Brings the list from the key-value store into this device's state, once. A marker file records that it ran, so a
    /// later load never merges the old copy again (ADR 0122).
    private func migrateLegacyState() throws {
        guard let legacy = legacyKeyValues, !FileManager.default.fileExists(atPath: migrationMarker.path) else {
            return
        }
        if let old = try DeviceStateStore.legacyKeyValueState(in: legacy, namespace: namespace) {
            state = DeviceState.merged(state, old)
        }
        try FileManager.default.createDirectory(
            at: migrationMarker.deletingLastPathComponent(), withIntermediateDirectories: true)
        try Data().write(to: migrationMarker)
    }

    private var migrationMarker: URL {
        dataDir.appendingPathComponent(SiteClient.shellFolder, isDirectory: true).appendingPathComponent(
            "cloudkit-migrated")
    }

    /// Clones a new site and adds it to the list. The site is kept only when the clone succeeds; a partial clone is
    /// removed. The address must be https. A live address is optional; when given it must be http or https.
    public func addSite(
        url: String, name: String, branch: String = Site.defaultBranch, prefix: String = Site.defaultPrefix,
        liveURL: String, progress: @escaping @Sendable (SyncProgress) -> Void
    ) async throws -> Site {
        let address = url.trimmingCharacters(in: .whitespacesAndNewlines)
        guard let parsed = URL(string: address), parsed.scheme == "https", let host = parsed.host, !host.isEmpty else {
            throw OmasivError(code: "invalid", message: "Enter an https address for the repository.")
        }
        let live = liveURL.trimmingCharacters(in: .whitespacesAndNewlines)
        if !live.isEmpty && !LiveAddress.isValid(live) {
            throw OmasivError(code: "invalid", message: "The live address must start with http:// or https://.")
        }
        let publishBranch = branch.trimmingCharacters(in: .whitespacesAndNewlines)
        guard Self.isValidRef(publishBranch) else {
            throw OmasivError(code: "invalid", message: "Enter the branch the site publishes from, such as main.")
        }
        let draftFolder = prefix.trimmingCharacters(in: .whitespacesAndNewlines)
        guard Self.isValidRef(draftFolder), !draftFolder.hasPrefix("/"), !draftFolder.hasSuffix("/") else {
            throw OmasivError(code: "invalid", message: "Enter the folder for drafts, such as omasiv.")
        }
        let given = name.trimmingCharacters(in: .whitespacesAndNewlines)
        let site = Site(
            id: SiteIdentity.id(url: address, branch: publishBranch, prefix: draftFolder),
            name: given.isEmpty ? Self.defaultName(for: parsed) : given, url: address,
            liveURL: live.isEmpty ? nil : live, branch: publishBranch, prefix: draftFolder)
        // The id is derived from the repository (ADR 0109), so the same repository is the same site: it is not added twice.
        if state.activeSites.contains(where: { $0.id == site.id }) {
            throw OmasivError(code: "exists", message: "\(site.name) is already on this device.")
        }
        // A clone that was already here is never deleted: only a copy this attempt made is removed on failure.
        let hadCopy = client.hasClone(site)
        do {
            try await client.clone(site, progress: progress)
        } catch {
            record(.sync, site: site, ok: false, message: Self.describe(error))
            if !hadCopy { try? FileManager.default.removeItem(at: client.folder(for: site)) }
            throw error
        }
        record(.sync, site: site, ok: true, message: "Added \(site.name)")
        state.upsert(
            SyncedSite(
                id: site.id, name: site.name, url: site.url, liveURL: site.liveURL,
                branch: site.branch, prefix: site.prefix, updatedAt: Date()))
        try await syncNow()
        return site
    }

    /// Sets a site's deploy host and project, and saves its token when one is given (ADR 0103). A nil host clears the
    /// deploy. The first save for a host needs a token; later saves may leave it empty to keep the saved one.
    public func setDeploy(for site: Site, host: DeployHost?, project: String, token: String) async throws {
        let project = project.trimmingCharacters(in: .whitespacesAndNewlines)
        let token = token.trimmingCharacters(in: .whitespacesAndNewlines)
        if let host {
            guard !project.isEmpty else {
                throw OmasivError(
                    code: "invalid", message: "Enter the \(host.projectHint.lowercased()) on \(host.title).")
            }
            if token.isEmpty, try await credentials.load(host: host.credentialKey) == nil {
                throw OmasivError(code: "invalid", message: "Enter the \(host.title) access token.")
            }
            if !token.isEmpty {
                try await credentials.save(
                    GitCredential(provider: "deploy", username: "", token: token), host: host.credentialKey)
            }
        }
        guard let current = state.activeSites.first(where: { $0.id == site.id }) else { return }
        state.upsert(
            SyncedSite(
                id: current.id, name: current.name, url: current.url, liveURL: current.liveURL,
                branch: current.branch, prefix: current.prefix, deployHost: host?.rawValue,
                deployProject: host == nil ? nil : project, updatedAt: Date()))
        try await syncNow()
        deploy[site.id] = nil
    }

    /// Whether a token is saved for a deploy host. The token itself is never read back into the screen.
    public func hasDeployToken(for host: DeployHost) async -> Bool {
        (try? await credentials.load(host: host.credentialKey)) != nil
    }

    /// Fetches one site from a list's menu or swipe action. A failure shows as the model's problem, as a fetch from the
    /// site's own page does (ADR 0119).
    public func fetchSite(_ site: Site) async {
        problem = nil
        do {
            try await fetch(site)
        } catch {
            problem = Self.describe(error)
        }
    }

    /// Removes a site: its clone folder on this device is deleted, then the removal is recorded so it reaches the other
    /// devices that sync (ADR 0119, 0120). If the folder cannot be deleted the site stays listed and the problem shows.
    /// The caller confirms first: unpublished commits and drafts in the clone are lost.
    public func removeSite(_ site: Site) async {
        guard let current = state.sites.first(where: { $0.id == site.id && !$0.removed }) else { return }
        problem = nil
        let folder = client.folder(for: site)
        do {
            if FileManager.default.fileExists(atPath: folder.path) {
                try FileManager.default.removeItem(at: folder)
            }
        } catch {
            problem = Self.describe(error)
            return
        }
        var removed = current
        removed.removed = true
        removed.updatedAt = Date()
        state.upsert(removed)
        record(.sync, site: site, ok: true, message: "Removed \(site.name) from this device")
        do {
            try await syncNow()
        } catch {
            problem = Self.describe(error)
        }
    }

    /// Fetches the site's latest commits from its host, and logs the result (ADR 0104).
    public func fetch(_ site: Site, progress: @escaping @Sendable (SyncProgress) -> Void = { _ in }) async throws {
        do {
            try await client.fetch(site, progress: progress)
        } catch {
            record(.sync, site: site, ok: false, message: Self.describe(error))
            throw error
        }
        record(.sync, site: site, ok: true, message: "Fetched \(site.name)")
    }

    private var activityLog: ActivityLog {
        ActivityLog(
            file:
                dataDir
                .appendingPathComponent(SiteClient.shellFolder, isDirectory: true)
                .appendingPathComponent("activity.json"))
    }

    /// Adds a save, publish or sync to the device's log. A log that cannot be written is kept in memory for this run.
    private func record(_ kind: ActivityKind, site: Site, ok: Bool, message: String) {
        let event = ActivityEvent(kind: kind, siteID: site.id, siteName: site.name, ok: ok, message: message)
        if let kept = try? activityLog.append(event) {
            activity = kept
        } else {
            activity.append(event)
        }
    }

    /// Keeps a sign-in for a host, and records the account on the list that syncs to the user's other devices.
    public func saveCredential(_ credential: GitCredential, host: String) async throws {
        try await credentials.save(credential, host: host)
        state.upsert(
            SyncedAccount(host: host, provider: credential.provider, username: credential.username, updatedAt: Date()))
        try await syncNow()
        // A sign-in made here is the fix the note asks for, so the note goes (ADR 0121).
        signInNote = nil
    }

    /// The user closed the sign-in note.
    public func dismissSignInNote() {
        signInNote = nil
    }

    #if DEBUG
        /// Debug builds only. Removes every site from this device and from the synced list, and deletes the clones. Sign-ins
        /// stay. The removal is recorded as a tombstone, so it reaches the other devices too.
        public func resetDevData() async throws {
            for site in state.activeSites {
                state.upsert(
                    SyncedSite(
                        id: site.id, name: site.name, url: site.url, liveURL: site.liveURL,
                        branch: site.branch, prefix: site.prefix, deployHost: site.deployHost,
                        deployProject: site.deployProject, updatedAt: Date(), removed: true))
            }
            try await syncNow()
            let shell = dataDir.appendingPathComponent(SiteClient.shellFolder, isDirectory: true)
            try? FileManager.default.removeItem(at: shell.appendingPathComponent("clones", isDirectory: true))
            try? FileManager.default.removeItem(at: shell.appendingPathComponent("sites.json"))
        }
    #endif

    /// How long one site's counts may take before the list says so instead of waiting.
    static let healthTimeout: Duration = .seconds(60)

    /// Reads each site's overview from this device, for the list's columns and grouping. Makes no network calls. Each
    /// site's counts appear as soon as they are read, and a site that takes too long (or is not set up here) shows why.
    /// Reads each site's overview. With includeDeploy, also asks each site's deploy host for its last build on the publish
    /// branch (ADR 0103). The list calls it without deploys when it appears; the Refresh button asks for them too.
    public func refreshHealth(includeDeploy: Bool = false) async {
        let current = sites.filter { !healthReading.contains($0.id) }
        let client = self.client
        for site in current { healthReading.insert(site.id) }
        await withTaskGroup(of: Void.self) { group in
            for site in current {
                group.addTask {
                    // The read keeps running after the timeout, since a blocking core call cannot be cancelled.
                    // It is marked as done only when it really finishes, so a stuck site is not read again on top.
                    let value = await AppModel.race(
                        AppModel.healthTimeout,
                        fallback: .unavailable("Reading this site took too long.")
                    ) {
                        let result = await Self.measure(site, client: client)
                        await self.finishHealthRead(site.id)
                        return result
                    }
                    await self.setHealth(value, for: site.id)
                }
            }
            guard includeDeploy else { return }
            for site in current where site.deployHost != nil {
                group.addTask {
                    let value = await AppModel.race(
                        AppModel.healthTimeout,
                        fallback: .unavailable("Reading the deploy took too long.")
                    ) {
                        await Self.readDeploy(site, client: client)
                    }
                    await self.setDeploy(value, for: site.id)
                }
            }
        }
    }

    private func setDeploy(_ value: DeployHealth, for id: UUID) {
        deploy[id] = value
    }

    /// The last deploy on the publish branch, or why it could not be read.
    nonisolated static func readDeploy(_ site: Site, client: SiteClient) async -> DeployHealth {
        do {
            return .status(try await client.deployStatus(site))
        } catch {
            return .unavailable(AppModel.describe(error))
        }
    }

    private func setHealth(_ value: SiteHealth, for id: UUID) {
        health[id] = value
    }

    private func finishHealthRead(_ id: UUID) {
        healthReading.remove(id)
    }

    /// One site's counts from its overview, or why they could not be read.
    nonisolated static func measure(_ site: Site, client: SiteClient) async -> SiteHealth {
        do {
            return .measured(SiteStatus(overview: try await client.overview(site)))
        } catch {
            return .unavailable(AppModel.describe(error))
        }
    }

    /// Returns the result of work, or fallback if work has not finished within timeout. Work that is still running
    /// when the timeout passes is not cancelled, since a blocking core call cannot be; its result is dropped.
    nonisolated static func race<T: Sendable>(
        _ timeout: Duration, fallback: T,
        _ work: @escaping @Sendable () async -> T
    ) async -> T {
        await withCheckedContinuation { continuation in
            let once = OnceGate(continuation)
            Task {
                once.finish(await work())
            }
            Task {
                try? await Task.sleep(for: timeout)
                once.finish(fallback)
            }
        }
    }

    /// The repositories the signed-in account on a host can reach. Fails with "auth" when there is no sign-in.
    public func repositories(on host: String) async throws -> RepoList {
        guard let credential = try await credentials.load(host: host) else {
            throw OmasivError(code: "auth", message: "Sign in to \(host) first.")
        }
        return try await RepositoryList.load(host: host, token: credential.token, githubAppSlug: githubAppSlug)
    }

    // MARK: - State

    /// Merges with iCloud, writes this device's copy, and publishes the list.
    /// Merges with iCloud only when this device syncs (ADR 0110). Otherwise the change stays on the device.
    private func syncNow() async throws {
        if iCloudSync {
            state = try await deviceStore.sync(local: state)
            lastSynced = Date()
        }
        try writeLocal()
        publish()
    }

    private var settingsFile: URL {
        dataDir.appendingPathComponent(SiteClient.shellFolder, isDirectory: true).appendingPathComponent(
            "device-settings.json")
    }

    /// Reads the sync setting. A device that already keeps its state (from before this setting) is set to on, so
    /// it keeps syncing; the file is written once so the setting is then the user's choice.
    private func loadICloudSetting() {
        let store = DeviceSettingsStore(file: settingsFile)
        var settings = (try? store.load()) ?? DeviceSettings()
        if settings.iCloudSync == nil {
            settings.iCloudSync = FileManager.default.fileExists(atPath: localFile.path)
            try? store.save(settings)
        }
        iCloudSync = settings.iCloudSync ?? false
    }

    private func publish() {
        accounts = state.activeAccounts
        sites = state.activeSites.map {
            Site(
                id: $0.id, name: $0.name, url: $0.url, liveURL: $0.liveURL, branch: $0.branch, prefix: $0.prefix,
                deployHost: $0.deployHost, deployProject: $0.deployProject)
        }
    }

    private var localFile: URL {
        dataDir.appendingPathComponent(SiteClient.shellFolder, isDirectory: true).appendingPathComponent(
            "device-state.json")
    }

    private func readLocal() throws -> DeviceState? {
        guard FileManager.default.fileExists(atPath: localFile.path) else { return nil }
        return try JSONDecoder().decode(DeviceState.self, from: Data(contentsOf: localFile))
    }

    private func writeLocal() throws {
        try FileManager.default.createDirectory(
            at: localFile.deletingLastPathComponent(), withIntermediateDirectories: true)
        try JSONEncoder().encode(state).write(to: localFile, options: .atomic)
    }

    /// The site list written by the first shell build. It is dated at the epoch, so anything synced from iCloud wins.
    private func migratedSites() -> DeviceState {
        let legacy = SiteStore(
            file:
                dataDir
                .appendingPathComponent(SiteClient.shellFolder, isDirectory: true)
                .appendingPathComponent("sites.json"))
        let old = (try? legacy.load()) ?? []
        let epoch = Date(timeIntervalSince1970: 0)
        return DeviceState(
            sites: old.map {
                SyncedSite(
                    id: $0.id, name: $0.name, url: $0.url, liveURL: $0.liveURL,
                    branch: $0.branch, prefix: $0.prefix, updatedAt: epoch)
            })
    }

    /// A branch or folder name the core accepts: no spaces, control characters or the characters git refuses.
    static func isValidRef(_ value: String) -> Bool {
        !value.isEmpty && value.rangeOfCharacter(from: CharacterSet(charactersIn: " \t\n~^:?*[\\")) == nil
    }

    static func defaultName(for url: URL) -> String {
        var last = url.lastPathComponent
        if last.hasSuffix(".git") { last.removeLast(4) }
        return last.isEmpty ? (url.host ?? "Site") : last
    }

    nonisolated static func describe(_ error: Error) -> String {
        if let e = error as? OmasivError {
            return e.message.isEmpty ? "Something went wrong (\(e.code))." : e.message
        }
        return error.localizedDescription
    }
}

/// Resumes a continuation once, whichever of two racing tasks finishes first.
private final class OnceGate<T: Sendable>: @unchecked Sendable {
    private let lock = NSLock()
    private var continuation: CheckedContinuation<T, Never>?

    init(_ continuation: CheckedContinuation<T, Never>) {
        self.continuation = continuation
    }

    func finish(_ value: T) {
        lock.lock()
        let next = continuation
        continuation = nil
        lock.unlock()
        next?.resume(returning: value)
    }
}
