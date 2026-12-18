import Foundation
import Observation
import OmasivKit
import OmasivSync

/// The app's state: the accounts and sites on this device, kept in step with the user's other devices through iCloud
/// (ADR 0099), and the calls that change them.
@MainActor
@Observable
public final class AppModel {
    public private(set) var sites: [Site] = []
    public private(set) var accounts: [SyncedAccount] = []
    /// False until the state has been read and merged with iCloud.
    public private(set) var loaded = false
    public private(set) var problem: String?

    public let credentials: CredentialStore
    public let signIn: SignInClient
    public let client: SiteClient
    private var state = DeviceState()
    private let deviceStore: DeviceStateStore
    private let dataDir: URL
    private var cloudObserver: NSObjectProtocol?
    private let githubAppSlug: String

    /// - Parameters:
    ///   - cloud: where the state is synced. The app passes iCloud; tests pass memory.
    ///   - namespace: "" for the release app, "dev" for a debug build (ADR 0097, ADR 0099).
    public init(dataDir: URL, credentials: CredentialStore, signIn: SignInClient, cloud: KeyValueBacking, namespace: String,
                githubAppSlug: String = "") {
        self.githubAppSlug = githubAppSlug
        self.dataDir = dataDir
        self.credentials = credentials
        self.signIn = signIn
        self.client = SiteClient(dataDir: dataDir, credentials: credentials, signIn: signIn)
        self.deviceStore = DeviceStateStore(backing: cloud, namespace: namespace)
    }

    /// Reads this device's copy, merges it with iCloud and publishes the result. A list written by an earlier shell
    /// build is brought over the first time, if it exists.
    public func load() async {
        do {
            state = try readLocal() ?? migratedSites()
            try await syncNow()
            problem = nil
        } catch {
            problem = Self.describe(error)
        }
        loaded = true
    }

    /// Follows changes made on another device. Keep the returned token while the app runs.
    public func observeCloudChanges(in cloud: UbiquitousKeyValueBacking) {
        cloudObserver = cloud.observeChanges { [weak self] in
            Task { @MainActor in
                guard let self else { return }
                do {
                    try await self.syncNow()
                } catch {
                    self.problem = Self.describe(error)
                }
            }
        }
    }

    /// Clones a new site and adds it to the list. The site is kept only when the clone succeeds; a partial clone is
    /// removed. The address must be https. A live address is optional; when given it must be http or https.
    public func addSite(url: String, name: String, branch: String = Site.defaultBranch, prefix: String = Site.defaultPrefix,
                        liveURL: String, progress: @escaping @Sendable (SyncProgress) -> Void) async throws -> Site {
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
        let site = Site(name: given.isEmpty ? Self.defaultName(for: parsed) : given, url: address, liveURL: live.isEmpty ? nil : live,
                        branch: publishBranch, prefix: draftFolder)
        do {
            try await client.clone(site, progress: progress)
        } catch {
            try? FileManager.default.removeItem(at: await client.folder(for: site))
            throw error
        }
        state.upsert(SyncedSite(id: site.id, name: site.name, url: site.url, liveURL: site.liveURL,
                                branch: site.branch, prefix: site.prefix, updatedAt: Date()))
        try await syncNow()
        return site
    }

    /// Keeps a sign-in for a host, and records the account on the list that syncs to the user's other devices.
    public func saveCredential(_ credential: GitCredential, host: String) async throws {
        try await credentials.save(credential, host: host)
        state.upsert(SyncedAccount(host: host, provider: credential.provider, username: credential.username, updatedAt: Date()))
        try await syncNow()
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
    private func syncNow() async throws {
        state = try await deviceStore.sync(local: state)
        try writeLocal()
        publish()
    }

    private func publish() {
        accounts = state.activeAccounts
        sites = state.activeSites.map {
            Site(id: $0.id, name: $0.name, url: $0.url, liveURL: $0.liveURL, branch: $0.branch, prefix: $0.prefix)
        }
    }

    private var localFile: URL {
        dataDir.appendingPathComponent(SiteClient.shellFolder, isDirectory: true).appendingPathComponent("device-state.json")
    }

    private func readLocal() throws -> DeviceState? {
        guard FileManager.default.fileExists(atPath: localFile.path) else { return nil }
        return try JSONDecoder().decode(DeviceState.self, from: Data(contentsOf: localFile))
    }

    private func writeLocal() throws {
        try FileManager.default.createDirectory(at: localFile.deletingLastPathComponent(), withIntermediateDirectories: true)
        try JSONEncoder().encode(state).write(to: localFile, options: .atomic)
    }

    /// The site list written by the first shell build. It is dated at the epoch, so anything synced from iCloud wins.
    private func migratedSites() -> DeviceState {
        let legacy = SiteStore(file: dataDir
            .appendingPathComponent(SiteClient.shellFolder, isDirectory: true)
            .appendingPathComponent("sites.json"))
        let old = (try? legacy.load()) ?? []
        let epoch = Date(timeIntervalSince1970: 0)
        return DeviceState(sites: old.map {
            SyncedSite(id: $0.id, name: $0.name, url: $0.url, liveURL: $0.liveURL,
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

    static func describe(_ error: Error) -> String {
        if let e = error as? OmasivError {
            return e.message.isEmpty ? "Something went wrong (\(e.code))." : e.message
        }
        return error.localizedDescription
    }
}
