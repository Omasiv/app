import Foundation
import OmasivCore
import os

private let cloneLog = Logger(subsystem: "com.omasiv", category: "clone")
/// The Media page's saves (ADR 0202).
private let mediaLog = Logger(subsystem: "com.omasiv", category: "media")
/// The collections editor's saves (ADR 0201): what was sent, and why a save was refused.
private let collectionsLog = Logger(subsystem: "com.omasiv", category: "collections")

/// A progress step of a long operation (clone, fetch). done and total count objects; total is 0 when unknown.
public struct SyncProgress: Equatable, Sendable {
    public let phase: String
    public let done: Int64
    public let total: Int64
}

/// Runs the site calls against the core: clone, fetch, the overview, collections and entries. Each site is cloned into
/// its own folder under the shell folder of the data directory. Sign-ins come from the `TokenKeeper`, which keeps them fresh.
public actor SiteClient {
    /// The folder under the data directory that this app owns. The earlier app's files sit beside it and are not read.
    public static let shellFolder = "shell"

    let dataDir: URL
    private let credentials: CredentialStore
    private let tokens: TokenKeeper

    public init(dataDir: URL, credentials: CredentialStore, signIn: SignInClient) {
        self.dataDir = dataDir
        self.credentials = credentials
        self.tokens = TokenKeeper(credentials: credentials) { try await signIn.refresh($0) }
    }

    /// The folder the site's clone lives in.
    public nonisolated func folder(for site: Site) -> URL {
        dataDir
            .appendingPathComponent(SiteClient.shellFolder, isDirectory: true)
            .appendingPathComponent("clones", isDirectory: true)
            .appendingPathComponent(site.id.uuidString, isDirectory: true)
    }

    /// Whether the site's clone is on this device. A site synced from another device has none until it is cloned here.
    /// An empty folder is not a clone: it is only the place the clone is written into.
    public nonisolated func hasClone(_ site: Site) -> Bool {
        let entries = try? FileManager.default.contentsOfDirectory(atPath: folder(for: site).path)
        return !(entries ?? []).isEmpty
    }

    /// Clones the site into its folder. Logs the folder's state before and after, to find where an on-device clone fails.
    public func clone(_ site: Site, progress: @escaping @Sendable (SyncProgress) -> Void = { _ in }) async throws {
        let (user, token) = try await auth(for: site)
        let dir = folder(for: site).path
        cloneLog.info("clone start: dir=\(dir, privacy: .public) \(Self.describeFolder(dir), privacy: .public)")
        let events = ProgressForwarder(progress)
        do {
            try await Task.detached {
                try CoreReply.empty(BridgeClone(site.url, dir, user, token, events))
            }.value
        } catch {
            cloneLog.error(
                "clone failed: dir=\(dir, privacy: .public) \(Self.describeFolder(dir), privacy: .public) error=\(String(describing: error), privacy: .public)"
            )
            throw error
        }
    }

    /// What the device reports about a path: whether it exists, is a folder, and what the parent folder holds.
    private nonisolated static func describeFolder(_ path: String) -> String {
        let fm = FileManager.default
        var isDir: ObjCBool = false
        let exists = fm.fileExists(atPath: path, isDirectory: &isDir)
        let parent = (path as NSString).deletingLastPathComponent
        let parentItems = (try? fm.contentsOfDirectory(atPath: parent))?.count ?? -1
        return "exists=\(exists) isDir=\(isDir.boolValue) parentItems=\(parentItems)"
    }

    /// Brings the clone up to date with its origin.
    public func fetch(_ site: Site, progress: @escaping @Sendable (SyncProgress) -> Void = { _ in }) async throws {
        let (user, token) = try await auth(for: site)
        let dir = folder(for: site).path
        let events = ProgressForwarder(progress)
        try await Task.detached {
            try CoreReply.empty(BridgeFetch(dir, user, token, events))
        }.value
    }

    /// Whether a fetch would bring anything: a new commit, or a branch made or deleted elsewhere (ADR 0177). It lists the
    /// remote's branches and fetches nothing.
    public func incoming(_ site: Site) async throws -> Bool {
        let (user, token) = try await auth(for: site)
        let dir = folder(for: site).path
        return try await Task.detached {
            try CoreReply.value(SyncIncoming.self, from: BridgeSiteIncoming(dir, user, token)).incoming
        }.value
    }

    /// Fetches the site and sends its drafts in one push (ADR 0220). A file changed on two devices is a "syncConflict",
    /// and nothing is sent, unless choices gives a version for it, by draft and then by path.
    public func sync(
        _ site: Site, choices: [String: [String: VersionChoice]] = [:], author: (name: String, email: String)
    ) async throws {
        let (user, token) = try await auth(for: site)
        let dir = folder(for: site).path
        let resolve = choices.isEmpty ? "" : try Self.json(choices)
        try await Task.detached {
            try CoreReply.empty(
                BridgeSync(dir, site.branch, site.prefix, user, token, resolve, author.name, author.email))
        }.value
        Self.draftsChanged(site.id)
    }

    /// The site's status as this device sees it. Makes no network calls.
    public func overview(_ site: Site) async throws -> SiteOverview {
        let (user, token) = try await auth(for: site)
        let dir = folder(for: site).path
        return try await Task.detached {
            try CoreReply.value(SiteOverview.self, from: BridgeSiteOverview(dir, site.branch, site.prefix, user, token))
        }.value
    }

    /// The icons the live site at `liveURL` offers, best first (ADR 0193). Reads the network.
    public nonisolated func siteIcons(liveURL: String) async throws -> [SiteIcon] {
        try await Task.detached {
            try CoreReply.value([SiteIcon].self, from: BridgeSiteIcons(liveURL))
        }.value
    }

    /// The names of the site's drafts with saves that are not on the host yet (ADR 0193). Reads this device's copy.
    public func unpushedDrafts(_ site: Site) async throws -> [String] {
        let dir = folder(for: site).path
        return try await Task.detached {
            try CoreReply.value([String].self, from: BridgeSiteUnpushed(dir, site.branch, site.prefix))
        }.value
    }

    /// The newest build of the site's publish branch on its deploy host (ADR 0103). Throws when the site has no host
    /// or no token for it is saved.
    public func deployStatus(_ site: Site) async throws -> DeployStatus {
        let (host, project, token) = try await deployAccess(site)
        let branch = site.branch
        return try await Task.detached {
            try CoreReply.value(DeployStatus.self, from: BridgeDeployStatus(host.rawValue, token, project, branch))
        }.value
    }

    /// The deploy project's newest builds, every branch, newest first (ADR 0191).
    public func deployBuilds(_ site: Site, limit: Int = 20) async throws -> [DeployBuild] {
        let (host, project, token) = try await deployAccess(site)
        return try await Task.detached {
            try CoreReply.value(
                [DeployBuild].self, from: BridgeDeployBuilds(host.rawValue, token, project, limit))
        }.value
    }

    /// The last `tail` lines of one build's log (ADR 0191). `available` is false for a host that gives no logs.
    public func deployLog(_ site: Site, build: String, tail: Int = 2000) async throws -> DeployLog {
        let (host, project, token) = try await deployAccess(site)
        return try await Task.detached {
            try CoreReply.value(DeployLog.self, from: BridgeDeployLog(host.rawValue, token, project, build, tail))
        }.value
    }

    /// The site's deploy host, project and token. Throws, with words for the page, when one is missing.
    private func deployAccess(_ site: Site) async throws -> (DeployHost, String, String) {
        guard let host = site.deployHost.flatMap(DeployHost.init(rawValue:)),
            let project = site.deployProject, !project.isEmpty
        else {
            throw OmasivError(code: "invalid", message: "This site has no deploy host.")
        }
        guard let tokenID = site.deployTokenID else {
            throw OmasivError(code: "invalid", message: "Choose a deploy token in this site's settings.")
        }
        guard let credential = try await credentials.load(key: GitCredential.key(deployToken: tokenID)) else {
            throw OmasivError(code: "invalid", message: "This device has no token for \(host.title).")
        }
        guard !host.needsProjectAgain(project) else {
            throw OmasivError(code: "invalid", message: "Choose this site's project again.")
        }
        return (host, project, credential.token)
    }

    /// Checks a deploy token with its host and returns the accounts it reads (ADR 0126). Nothing is saved.
    /// - Parameter accountID: the Cloudflare account ID the user typed, or "".
    public nonisolated func deployAccounts(
        _ host: DeployHost, token: String, accountID: String
    ) async throws -> [DeployAccount] {
        try await Self.asking(host) {
            try CoreReply.value([DeployAccount].self, from: BridgeDeployAccounts(host.rawValue, token, accountID))
        }
    }

    /// The projects a deploy token can read. `accountID` is as for `deployAccounts`.
    public nonisolated func deployProjects(
        _ host: DeployHost, token: String, accountID: String
    ) async throws -> [DeployProject] {
        try await Self.asking(host) {
            try CoreReply.value([DeployProject].self, from: BridgeDeployProjects(host.rawValue, token, accountID))
        }
    }

    private nonisolated static func asking<T: Sendable>(
        _ host: DeployHost, _ call: @escaping @Sendable () throws -> T
    ) async throws -> T {
        do {
            return try await Task.detached { try call() }.value
        } catch let e as OmasivError {
            throw host.explained(e)
        }
    }

    /// The collections the site's schema declares.
    public func collections(_ site: Site) async throws -> [Collection] {
        let (user, token) = try await auth(for: site)
        let dir = folder(for: site).path
        return try await Task.detached {
            try CoreReply.value([Collection].self, from: BridgeCollections(dir, site.branch, site.prefix, user, token))
        }.value
    }

    /// The entries of one collection. limit 0 means the default cap.
    public func entries(_ site: Site, collection: String, limit: Int = 0) async throws -> EntryList {
        let (user, token) = try await auth(for: site)
        let dir = folder(for: site).path
        return try await Task.detached {
            try CoreReply.value(
                EntryList.self, from: BridgeEntries(dir, site.branch, site.prefix, user, token, collection, limit))
        }.value
    }

    /// The records of a data file that a field can point at (ADR 0228), under a top-level key, or of the file itself.
    public func dataRecords(_ site: Site, file: String, key: String) async throws -> [DataRecord] {
        try await onSite(site) { dir, user, token in
            try CoreReply.value(
                [DataRecord].self, from: BridgeDataRecords(dir, site.branch, site.prefix, user, token, file, key))
        }
    }

    /// One entry: its draft when it has one, else the published one. An empty collection is the one whose folder holds
    /// `path`, for a post known by its path alone, as on a map (ADR 0172).
    public func entry(_ site: Site, collection: String = "", path: String) async throws -> Entry {
        let (user, token) = try await auth(for: site)
        let dir = folder(for: site).path
        return try await Task.detached {
            try CoreReply.value(
                Entry.self, from: BridgeEntry(dir, site.branch, site.prefix, user, token, collection, path))
        }.value
    }

    /// The collections with their fields, as the schema declares them (ADR 0179).
    /// The collections editor's start (ADR 0201).
    public func collectionSchema(_ site: Site) async throws -> CollectionSchemaInfo {
        let got = try await onSite(site) { dir, user, token in
            try CoreReply.value(
                CollectionSchema.self, from: BridgeCollectionSchema(dir, site.branch, site.prefix, user, token))
        }
        let cols = try JSONDecoder().decode([SchemaCollection].self, from: Data(got.collections.utf8))
        return CollectionSchemaInfo(source: got.source, opened: got.collections, collections: cols, media: got.media, icons: got.icons)
    }

    /// Saves an edited list of collections to their draft. opened is the reply the editor started from. Returns the
    /// draft's tip, or nil when nothing changed.
    public func saveCollections(
        _ site: Site, opened: String, edits: [CollectionEdit], author: (name: String, email: String)
    ) async throws -> String? {
        let json = String(decoding: try JSONEncoder().encode(edits), as: UTF8.self)
        // The collections hold no secrets, so what was sent is logged whole: a refused save can be replayed.
        collectionsLog.debug("save \(edits.count) collections: \(json, privacy: .public)")
        do {
            return try await onSite(site) { dir, user, token in
                try Self.draftTip(
                    BridgeSaveCollections(dir, site.branch, site.prefix, user, token, opened, json, author.name, author.email))
            }
        } catch {
            let why = (error as? OmasivError).map { "\($0.code): \($0.message)" } ?? "\(error)"
            collectionsLog.error("save refused: \(why, privacy: .public)")
            collectionsLog.error("opened: \(opened, privacy: .public)")
            collectionsLog.error("sent: \(json, privacy: .public)")
            throw error
        }
    }

    /// The Media settings page's start (ADR 0202).
    public func mediaSettings(_ site: Site) async throws -> MediaSchemaInfo {
        let got = try await onSite(site) { dir, user, token in
            try CoreReply.value(MediaSchema.self, from: BridgeMediaSettings(dir, site.branch, site.prefix, user, token))
        }
        let media = try JSONDecoder().decode([SchemaMedia].self, from: Data(got.media.utf8))
        return MediaSchemaInfo(
            source: got.source, opened: got.media, media: media, defaultMaxWidth: Int(got.defaultMaxWidth))
    }

    /// Saves a site's media targets to their draft. Returns the draft's tip, or nil when nothing changed.
    public func saveMediaSettings(
        _ site: Site, opened: String, media: [SchemaMedia], author: (name: String, email: String)
    ) async throws -> String? {
        let json = String(decoding: try JSONEncoder().encode(media), as: UTF8.self)
        // The targets hold no secrets (the storage keys stay in the keychain), so what was sent is logged whole.
        mediaLog.debug("save \(media.count) media targets: \(json, privacy: .public)")
        do {
            return try await onSite(site) { dir, user, token in
                try Self.draftTip(
                    BridgeSaveMediaSettings(
                        dir, site.branch, site.prefix, user, token, opened, json, author.name, author.email))
            }
        } catch {
            let why = (error as? OmasivError).map { "\($0.code): \($0.message)" } ?? "\(error)"
            mediaLog.error("save refused: \(why, privacy: .public)")
            mediaLog.error("opened: \(opened, privacy: .public)")
            mediaLog.error("sent: \(json, privacy: .public)")
            throw error
        }
    }

    /// The draft that changes a site's media targets (ADR 0202).
    public static let mediaDraft = "site-files/media"

    /// The folder a site serves from its root, guessed or chosen, with its top-level folders (ADR 0211).
    public func publicSettings(_ site: Site) async throws -> PublicSettings {
        try await onSite(site) { dir, user, token in
            try CoreReply.value(PublicSettings.self, from: BridgePublicSettings(dir, site.branch, site.prefix, user, token))
        }
    }

    /// Saves a site's public folder to the general draft: opened is the folder omasiv.yml set when the page opened
    /// ("" for a guessed one), folder the new one ("" to follow the guess). Returns the draft's tip, or nil when
    /// nothing changed.
    public func savePublicSettings(
        _ site: Site, opened: String, folder: String, author: (name: String, email: String)
    ) async throws -> String? {
        try await onSite(site) { dir, user, token in
            try Self.draftTip(
                BridgeSavePublicSettings(
                    dir, site.branch, site.prefix, user, token, opened, folder, author.name, author.email))
        }
    }

    /// The draft that changes a site's general settings in omasiv.yml (ADR 0211).
    public static let generalDraft = "site-files/general"

    /// The draft that changes a site's collections (ADR 0090).
    public static let collectionsDraft = "site-files/collections"

    public func definitions(_ site: Site) async throws -> [CollectionDefinition] {
        let (user, token) = try await auth(for: site)
        let dir = folder(for: site).path
        return try await Task.detached {
            try CoreReply.value(
                [CollectionDefinition].self,
                from: BridgeCollectionDefinitions(dir, site.branch, site.prefix, user, token))
        }.value
    }

    /// Saves an edit to an entry in its draft: a local commit, nothing pushed (ADR 0044, 0179). `base` is the entry's
    /// base as opened, or the last save's `rev`. `fieldsJSON` is an object of changed fields, `deleteJSON` an array of
    /// fields to remove; a nil body is unchanged.
    public func saveEntry(
        _ site: Site, collection: String, path: String, base: String, fieldsJSON: String, deleteJSON: String = "",
        body: String?, author: (name: String, email: String)
    ) async throws -> Saved {
        let (user, token) = try await auth(for: site)
        let dir = folder(for: site).path
        let saved = try await Task.detached {
            try CoreReply.value(
                Saved.self,
                from: BridgeSaveEntry(
                    dir, site.branch, site.prefix, user, token, collection, path, base, fieldsJSON, deleteJSON, body ?? "",
                    body != nil, author.name, author.email))
        }.value
        Self.draftsChanged(site.id)
        return saved
    }

    /// Makes a new entry in a draft, its file named from the collection's pattern and `slug` (ADR 0184). The reply's
    /// `path` is the file it made, for the saves after it.
    public func newEntry(
        _ site: Site, collection: String, slug: String, fieldsJSON: String, body: String,
        author: (name: String, email: String)
    ) async throws -> Saved {
        let (user, token) = try await auth(for: site)
        let dir = folder(for: site).path
        let saved = try await Task.detached {
            try CoreReply.value(
                Saved.self,
                from: BridgeNewEntry(
                    dir, site.branch, site.prefix, user, token, collection, slug, fieldsJSON, body, author.name,
                    author.email))
        }.value
        Self.draftsChanged(site.id)
        return saved
    }

    /// The site's unpublished drafts, each with the files it touches.
    public func drafts(_ site: Site) async throws -> [Draft] {
        let (user, token) = try await auth(for: site)
        let dir = folder(for: site).path
        return try await Task.detached {
            try CoreReply.value([Draft].self, from: BridgeDrafts(dir, site.branch, site.prefix, user, token))
        }.value
    }

    /// What publishing a draft would change, and the field rules that stop it (ADR 0225). It is compared with the site as
    /// of the last sync, and changes nothing.
    public func draftReview(_ site: Site, draft: String) async throws -> DraftReview {
        let (user, token) = try await auth(for: site)
        let dir = folder(for: site).path
        return try await Task.detached {
            try CoreReply.value(
                DraftReview.self, from: BridgeDraftReview(dir, site.branch, site.prefix, user, token, draft))
        }.value
    }

    /// Publishes a draft: squashes it onto the publish branch and pushes it, deleting the draft (ADR 0045, 0186).
    /// `expectTip` refuses a draft that moved since it was read. Returns the new publish commit.
    @discardableResult
    public func publish(
        _ site: Site, draft: String, message: String, expectTip: String, author: (name: String, email: String)
    ) async throws -> String {
        try await publishPost(
            site, draft: draft, message: message, expectTip: expectTip, session: ("", ""), author: author
        ).commit
    }

    /// Publishes a draft that holds posts, with the Bluesky sign-in for their Standard.site records (ADR 0207).
    /// resolve gives the version chosen for each file that changed on both sides (ADR 0220).
    /// records is nil when the site writes none; its outcomes carry the account's tokens as they are now.
    public func publishPost(
        _ site: Site, draft: String, message: String, expectTip: String,
        session: (metadata: String, credentials: String), author: (name: String, email: String),
        resolve: [String: VersionChoice] = [:]
    ) async throws -> (commit: String, records: PublishRecords?) {
        let (user, token) = try await auth(for: site)
        let dir = folder(for: site).path
        let choices = resolve.isEmpty ? "" : try Self.json(resolve)
        // The reply is read inside the task: it does not cross back, only its strings.
        let (commit, detail) = try await Task.detached {
            let reply = try CoreReply.check(
                BridgePublish(
                    dir, site.branch, site.prefix, user, token, session.metadata, session.credentials, draft, message,
                    expectTip, choices, author.name, author.email))
            return (reply.value, reply.detailJSON)
        }.value
        Self.draftsChanged(site.id)
        let records = detail.isEmpty ? nil : try? JSONDecoder().decode(PublishRecords.self, from: Data(detail.utf8))
        return (commit, records)
    }

    /// Publishes several drafts in one push, one commit each, all or nothing (ADR 0212), with the Bluesky sign-in for
    /// their Standard.site records. Each draft is (name, the tip the caller read). A conflict's error names the draft
    /// that holds the batch back.
    public func publishBatch(
        _ site: Site, drafts: [(name: String, tip: String)], session: (metadata: String, credentials: String),
        author: (name: String, email: String)
    ) async throws -> (commit: String, records: PublishRecords?) {
        let (user, token) = try await auth(for: site)
        let dir = folder(for: site).path
        let json = String(
            decoding: try JSONEncoder().encode(
                drafts.map { PublishBatchDraft(draft: $0.name, expectTip: $0.tip, message: "") }), as: UTF8.self)
        let (commit, detail) = try await Task.detached {
            let reply = try CoreReply.check(
                BridgePublishBatch(
                    dir, site.branch, site.prefix, user, token, session.metadata, session.credentials, json,
                    author.name, author.email))
            return (reply.value, reply.detailJSON)
        }.value
        Self.draftsChanged(site.id)
        let records = detail.isEmpty ? nil : try? JSONDecoder().decode(PublishRecords.self, from: Data(detail.utf8))
        return (commit, records)
    }

    /// The draft that turns the build marker on or off (ADR 0088).
    public static let buildMarkerDraft = "site-files/build-marker"

    /// Whether the build marker is on, and whether the live site serves the published one (ADR 0088, 0195).
    public func buildMarkerStatus(_ site: Site) async throws -> BuildMarkerStatus {
        let (user, token) = try await auth(for: site)
        let dir = folder(for: site).path
        let live = site.liveURL ?? ""
        return try await Task.detached {
            try CoreReply.value(
                BuildMarkerStatus.self, from: BridgeBuildMarkerStatus(dir, site.branch, site.prefix, user, token, live))
        }.value
    }

    /// Saves the draft that turns the build marker on or off. Returns the draft's tip, or nil when it already was so.
    public func setBuildMarker(_ site: Site, enabled: Bool, author: (name: String, email: String)) async throws
        -> String?
    {
        let (user, token) = try await auth(for: site)
        let dir = folder(for: site).path
        return try await Task.detached {
            let reply = try CoreReply.check(
                BridgeBuildMarkerSet(dir, site.branch, site.prefix, user, token, enabled, author.name, author.email))
            return reply.draft.isEmpty ? nil : reply.value
        }.value
    }

    /// The drafts the feed and SEO saves write to (ADR 0083, 0089).
    public static let feedDraft = "site-files/feed"
    /// Where the app writes an Astro site's feed (ADR 0083).
    public static let appFeedFile = "src/pages/rss.xml.js"
    public static let seoDraft = "site-files/seo"

    /// Runs a call on the site's copy with its credentials, off the main actor.
    func onSite<T: Sendable>(
        _ site: Site, _ call: @escaping @Sendable (_ dir: String, _ user: String, _ token: String) throws -> T
    ) async throws -> T {
        let (user, token) = try await auth(for: site)
        let dir = folder(for: site).path
        return try await Task.detached { try call(dir, user, token) }.value
    }

    /// Runs a call on two sites' copies, each with its credentials, off the main actor.
    private func onSites<T: Sendable>(
        _ first: Site, _ second: Site,
        _ call: @escaping @Sendable (
            _ first: (dir: String, user: String, token: String), _ second: (dir: String, user: String, token: String)
        ) throws -> T
    ) async throws -> T {
        let (one, two) = (try await auth(for: first), try await auth(for: second))
        let (from, to) = (folder(for: first).path, folder(for: second).path)
        return try await Task.detached { try call((from, one.0, one.1), (to, two.0, two.1)) }.value
    }

    /// A save's draft tip, or nil when nothing changed.
    private static func draftTip(_ reply: BridgeReply?) throws -> String? {
        let checked = try CoreReply.check(reply)
        if checked.draft.isEmpty { return nil }
        draftsChanged(nil)
        return checked.value
    }

    /// Posted when a site's drafts may have changed: a save, a publish or a discard (ADR 0212). The object is the
    /// site's id, or nil when the call did not say which site.
    public static let draftsChangedNotification = Notification.Name("OmasivSiteDraftsChanged")

    nonisolated static func draftsChanged(_ site: UUID?) {
        NotificationCenter.default.post(name: draftsChangedNotification, object: site)
    }

    private static func json<T: Encodable>(_ value: T) throws -> String {
        String(decoding: try JSONEncoder().encode(value), as: UTF8.self)
    }

    /// The feed the app writes for an Astro or Eleventy site (ADR 0083, 0085).
    public func siteFeedStatus(_ site: Site) async throws -> SiteFeedStatus {
        try await onSite(site) { dir, user, token in
            try CoreReply.value(SiteFeedStatus.self, from: BridgeSiteFeedStatus(dir, site.branch, site.prefix, user, token))
        }
    }

    /// Saves the feed to its draft. Returns the draft's tip, or nil when nothing changed.
    public func saveSiteFeed(_ site: Site, _ settings: SiteFeedSettings, author: (name: String, email: String))
        async throws -> String?
    {
        let body = try Self.json(settings)
        return try await onSite(site) { dir, user, token in
            try Self.draftTip(
                BridgeSiteFeedSave(dir, site.branch, site.prefix, user, token, body, author.name, author.email))
        }
    }

    /// The feed, robots.txt and sitemap settings in a Hugo, Zola or Jekyll config (ADR 0084).
    public func configFeedStatus(_ site: Site) async throws -> ConfigFeedStatus {
        try await onSite(site) { dir, user, token in
            try CoreReply.value(
                ConfigFeedStatus.self, from: BridgeConfigFeedStatus(dir, site.branch, site.prefix, user, token))
        }
    }

    /// Saves the config's feed settings to the feed draft. Returns the draft's tip, or nil when nothing changed.
    public func saveConfigFeed(_ site: Site, _ desired: ConfigFeedDesired, author: (name: String, email: String))
        async throws -> String?
    {
        let body = try Self.json(desired)
        return try await onSite(site) { dir, user, token in
            try Self.draftTip(
                BridgeConfigFeedSave(dir, site.branch, site.prefix, user, token, body, author.name, author.email))
        }
    }

    /// What the deployed feed at the site's live address holds (ADR 0093).
    public func feedLiveCheck(_ site: Site) async throws -> FeedLiveCheck {
        let live = site.liveURL ?? ""
        return try await onSite(site) { dir, user, token in
            try CoreReply.value(
                FeedLiveCheck.self, from: BridgeFeedLiveCheck(dir, site.branch, site.prefix, user, token, live))
        }
    }

    // MARK: - Cross-post settings (ADR 0197). Each save or turn-off is one commit on the publish branch, pushed.

    /// What publishing an entry would send to each destination its collection posts to, read as its draft will publish
    /// it ("" for the published entry) (ADR 0199).
    public func crossPostPreviews(_ site: Site, draft: String, collection: String, path: String) async throws
        -> [CrossPostPreview]
    {
        try await onSite(site) { dir, user, token in
            try CoreReply.value(
                [CrossPostPreview].self,
                from: BridgeCrossPostPreviews(dir, site.branch, site.prefix, user, token, draft, collection, path))
        }
    }

    /// What CrossPostMark can change for one published entry and one destination (ADR 0204).
    public enum CrossPostChange: String, Sendable {
        /// Don't post the entry there: `crosspost: {dest: false}`.
        case skip
        /// Let it be posted there again.
        case unskip
        /// Forget the entry's post there, so it can be posted again. The post itself is not touched.
        case unlink
    }

    /// Changes one published entry for one destination, straight on the publish branch, and pushes it.
    public func crossPostMark(
        _ site: Site, collection: String, path: String, dest: String, change: CrossPostChange,
        author: (name: String, email: String)
    ) async throws {
        try await onSite(site) { dir, user, token in
            _ = try CoreReply.check(
                BridgeCrossPostMark(
                    dir, site.branch, site.prefix, user, token, collection, path, dest, change.rawValue, author.name,
                    author.email))
        }
    }

    /// Text edited for one entry, counted as the destination counts it.
    public func crossPostCount(dest: String, text: String) throws -> CrossPostCount {
        try CoreReply.value(CrossPostCount.self, from: BridgeCrossPostCount(dest, text))
    }

    /// Posts a published entry to Bluesky. The value carries the account's current tokens, to store again whatever
    /// the outcome.
    public func postBluesky(
        _ site: Site, session: (metadata: String, credentials: String), collection: String, path: String, text: String,
        linkCard: Bool, images: Bool, author: (name: String, email: String)
    ) async throws -> PostOutcome<BlueskyPosted> {
        try await onSite(site) { dir, user, token in
            CoreReply.outcome(
                BlueskyPosted.self,
                from: BridgeBlueskyPost(
                    dir, site.branch, site.prefix, user, token, session.metadata, session.credentials, collection, path,
                    text, linkCard, images, author.name, author.email))
        }
    }

    /// Posts a published entry to the Fediverse; visibility "" takes the collection's.
    public func postFediverse(
        _ site: Site, instance: String, accountToken: String, collection: String, path: String, text: String,
        visibility: String, author: (name: String, email: String)
    ) async throws -> PostOutcome<FediversePosted> {
        try await onSite(site) { dir, user, token in
            CoreReply.outcome(
                FediversePosted.self,
                from: BridgeFediversePost(
                    dir, site.branch, site.prefix, user, token, instance, accountToken, collection, path, text,
                    visibility, false, author.name, author.email))
        }
    }

    /// Posts a published entry to a Micropub server. remembered is a post an earlier try made but did not link.
    public func postMicropub(
        _ site: Site, endpoint: String, endpointToken: String, collection: String, path: String, text: String,
        remembered: String, author: (name: String, email: String)
    ) async throws -> PostOutcome<MicropubPosted> {
        try await onSite(site) { dir, user, token in
            CoreReply.outcome(
                MicropubPosted.self,
                from: BridgeMicropubPost(
                    dir, site.branch, site.prefix, user, token, endpoint, endpointToken, collection, path, text, false,
                    remembered, author.name, author.email))
        }
    }

    /// Sends a published entry to dev.to as an article. remembered and rememberedID are an article an earlier try made
    /// but did not link.
    public func postDevto(
        _ site: Site, key: String, collection: String, path: String, remembered: String, rememberedID: Int64,
        author: (name: String, email: String)
    ) async throws -> PostOutcome<DevtoPosted> {
        try await onSite(site) { dir, user, token in
            CoreReply.outcome(
                DevtoPosted.self,
                from: BridgeDevtoPost(
                    dir, site.branch, site.prefix, user, token, key, collection, path, remembered, rememberedID,
                    author.name, author.email))
        }
    }

    /// The post a template that is not saved yet makes, from the collection's newest published entry (ADR 0197).
    public func postTemplatePreview(
        _ site: Site, kind: String, collection: String, template: String, siteURL: String, urlPattern: String
    ) async throws -> PostTemplatePreview {
        try await onSite(site) { dir, user, token in
            try CoreReply.value(
                PostTemplatePreview.self,
                from: BridgePostTemplatePreview(
                    dir, site.branch, site.prefix, user, token, kind, collection, template, siteURL, urlPattern))
        }
    }

    public func blueskyStatus(_ site: Site) async throws -> BlueskyStatus {
        try await onSite(site) { dir, user, token in
            try CoreReply.value(BlueskyStatus.self, from: BridgeBlueskyStatus(dir, site.branch, site.prefix, user, token))
        }
    }

    /// Saves the site's Bluesky settings with the signed-in session (its metadata and credentials, from the keychain).
    public func saveBluesky(
        _ site: Site, session: (metadata: String, credentials: String), url: String, key: String,
        collections: [BlueskyCollection], author: (name: String, email: String)
    ) async throws {
        let cols = try Self.json(collections)
        try await onSite(site) { dir, user, token in
            _ = try CoreReply.check(
                BridgeBlueskySaveSettings(
                    dir, site.branch, site.prefix, user, token, session.metadata, session.credentials, url, key, cols,
                    author.name, author.email))
        }
    }

    // MARK: Standard.site (ADR 0206)

    /// The site's Standard.site publishing. session is the Bluesky sign-in, or an empty pair.
    public func standardSiteStatus(_ site: Site, session: (metadata: String, credentials: String)) async throws
        -> StandardSiteStatus
    {
        try await onSite(site) { dir, user, token in
            try CoreReply.value(
                StandardSiteStatus.self,
                from: BridgeStandardSiteStatus(
                    dir, site.branch, site.prefix, user, token, session.metadata, session.credentials))
        }
    }

    /// What a Standard.site save sends: the publication's name and description, the site's address, and each
    /// collection's choice.
    public struct StandardSiteInput: Encodable, Sendable {
        public var name: String
        public var description: String
        public var url: String
        public var collections: [StandardSiteCollection]

        public init(name: String, description: String, url: String, collections: [StandardSiteCollection]) {
            self.name = name
            self.description = description
            self.url = url
            self.collections = collections
        }
    }

    /// Turns Standard.site on, or changes it. The outcome's value carries the account's tokens even when it failed.
    public func saveStandardSite(
        _ site: Site, session: (metadata: String, credentials: String), input: StandardSiteInput,
        author: (name: String, email: String)
    ) async throws -> PostOutcome<StandardSiteSaved> {
        let json = try Self.json(input)
        return try await onSite(site) { dir, user, token in
            CoreReply.outcome(
                StandardSiteSaved.self,
                from: BridgeStandardSiteSave(
                    dir, site.branch, site.prefix, user, token, session.metadata, session.credentials, json,
                    author.name, author.email))
        }
    }

    /// Stops publishing the site to Standard.site. Documents already published stay.
    public func disableStandardSite(
        _ site: Site, session: (metadata: String, credentials: String), author: (name: String, email: String)
    ) async throws -> PostOutcome<StandardSiteSaved> {
        try await onSite(site) { dir, user, token in
            CoreReply.outcome(
                StandardSiteSaved.self,
                from: BridgeStandardSiteDisable(
                    dir, site.branch, site.prefix, user, token, session.metadata, session.credentials, author.name,
                    author.email))
        }
    }

    /// How one published post stands with the site's Standard.site publication (ADR 0207).
    public func standardSiteEntry(_ site: Site, collection: String, path: String) async throws -> StandardSiteEntry {
        try await onSite(site) { dir, user, token in
            try CoreReply.value(
                StandardSiteEntry.self,
                from: BridgeStandardSiteEntry(dir, site.branch, site.prefix, user, token, collection, path))
        }
    }

    /// What StandardSiteChoose can do for one published post.
    public enum StandardSiteChange: String, Sendable {
        case include, exclude, retry
    }

    /// Includes a published post in the publication, leaves it out, or writes its waiting record again. The outcome's
    /// value carries the account's tokens even when it failed.
    public func chooseStandardSite(
        _ site: Site, session: (metadata: String, credentials: String), collection: String, path: String,
        change: StandardSiteChange, author: (name: String, email: String)
    ) async throws -> PostOutcome<StandardSiteChosen> {
        try await onSite(site) { dir, user, token in
            CoreReply.outcome(
                StandardSiteChosen.self,
                from: BridgeStandardSiteChoose(
                    dir, site.branch, site.prefix, user, token, session.metadata, session.credentials, collection, path,
                    change.rawValue, author.name, author.email))
        }
    }

    /// Whether the deployed site serves the publication's well-known file.
    public func checkStandardSiteLive(_ site: Site) async throws -> StandardSiteLive {
        try await onSite(site) { dir, user, token in
            try CoreReply.value(
                StandardSiteLive.self, from: BridgeStandardSiteCheckLive(dir, site.branch, site.prefix, user, token))
        }
    }

    public func disableBluesky(
        _ site: Site, session: (metadata: String, credentials: String), author: (name: String, email: String)
    ) async throws {
        try await onSite(site) { dir, user, token in
            _ = try CoreReply.check(
                BridgeBlueskyDisable(
                    dir, site.branch, site.prefix, user, token, session.metadata, session.credentials, author.name,
                    author.email))
        }
    }

    public func fediverseStatus(_ site: Site) async throws -> FediverseStatus {
        try await onSite(site) { dir, user, token in
            try CoreReply.value(
                FediverseStatus.self, from: BridgeFediverseStatus(dir, site.branch, site.prefix, user, token))
        }
    }

    /// Saves the site's fediverse settings for the account at `instance`, checked with its token.
    public func saveFediverse(
        _ site: Site, instance: String, accountToken: String, acct: String, url: String, key: String,
        collections: [FediverseCollection], author: (name: String, email: String)
    ) async throws {
        let cols = try Self.json(collections)
        try await onSite(site) { dir, user, token in
            _ = try CoreReply.check(
                BridgeFediverseSaveSettings(
                    dir, site.branch, site.prefix, user, token, instance, accountToken, acct, url, key, cols,
                    author.name, author.email))
        }
    }

    public func disableFediverse(_ site: Site, author: (name: String, email: String)) async throws {
        try await onSite(site) { dir, user, token in
            _ = try CoreReply.check(
                BridgeFediverseDisable(dir, site.branch, site.prefix, user, token, author.name, author.email))
        }
    }

    public func micropubStatus(_ site: Site) async throws -> MicropubStatus {
        try await onSite(site) { dir, user, token in
            try CoreReply.value(
                MicropubStatus.self, from: BridgeMicropubStatus(dir, site.branch, site.prefix, user, token))
        }
    }

    public func saveMicropub(
        _ site: Site, endpoint: String, url: String, key: String, collections: [MicropubCollection],
        author: (name: String, email: String)
    ) async throws {
        let cols = try Self.json(collections)
        try await onSite(site) { dir, user, token in
            _ = try CoreReply.check(
                BridgeMicropubSaveSettings(
                    dir, site.branch, site.prefix, user, token, endpoint, url, key, cols, author.name, author.email))
        }
    }

    public func disableMicropub(_ site: Site, author: (name: String, email: String)) async throws {
        try await onSite(site) { dir, user, token in
            _ = try CoreReply.check(
                BridgeMicropubDisable(dir, site.branch, site.prefix, user, token, author.name, author.email))
        }
    }

    public func devtoStatus(_ site: Site) async throws -> DevtoStatus {
        try await onSite(site) { dir, user, token in
            try CoreReply.value(DevtoStatus.self, from: BridgeDevtoStatus(dir, site.branch, site.prefix, user, token))
        }
    }

    public func saveDevto(
        _ site: Site, account: String, url: String, key: String, collections: [DevtoCollection],
        author: (name: String, email: String)
    ) async throws {
        let cols = try Self.json(collections)
        try await onSite(site) { dir, user, token in
            _ = try CoreReply.check(
                BridgeDevtoSaveSettings(
                    dir, site.branch, site.prefix, user, token, account, url, key, cols, author.name, author.email))
        }
    }

    public func disableDevto(_ site: Site, author: (name: String, email: String)) async throws {
        try await onSite(site) { dir, user, token in
            _ = try CoreReply.check(
                BridgeDevtoDisable(dir, site.branch, site.prefix, user, token, author.name, author.email))
        }
    }

    /// The sharing tags, the Astro sitemap and the collections' SEO fields (ADR 0089).
    public func seoStatus(_ site: Site) async throws -> SEOStatus {
        try await onSite(site) { dir, user, token in
            try CoreReply.value(SEOStatus.self, from: BridgeSEOStatus(dir, site.branch, site.prefix, user, token))
        }
    }

    /// Writes what the app can for SEO to its draft. Returns the draft's tip, or nil when there was nothing to write.
    public func setUpSEO(_ site: Site, author: (name: String, email: String)) async throws -> String? {
        try await onSite(site) { dir, user, token in
            try Self.draftTip(BridgeSEOSetUp(dir, site.branch, site.prefix, user, token, author.name, author.email))
        }
    }

    /// Drops a draft, here and on the origin when it has it (ADR 0186).
    public func discardDraft(_ site: Site, draft: String) async throws {
        let (user, token) = try await auth(for: site)
        let dir = folder(for: site).path
        try await Task.detached {
            try CoreReply.empty(BridgeDiscardDraft(dir, site.branch, site.prefix, user, token, draft))
        }.value
        Self.draftsChanged(site.id)
    }

    /// Deletes an entry in a draft; publishing the draft takes it off the site (ADR 0186).
    public func deleteEntry(
        _ site: Site, collection: String, path: String, base: String, author: (name: String, email: String)
    ) async throws -> Saved {
        let (user, token) = try await auth(for: site)
        let dir = folder(for: site).path
        let saved = try await Task.detached {
            try CoreReply.value(
                Saved.self,
                from: BridgeDeleteEntry(
                    dir, site.branch, site.prefix, user, token, collection, path, base, author.name, author.email))
        }.value
        Self.draftsChanged(site.id)
        return saved
    }

    /// The published changes of an entry, newest first, as this device last synced them (ADR 0046, 0222).
    public func entryHistory(_ site: Site, collection: String, path: String, limit: Int = 100) async throws -> History {
        try await onSite(site) { dir, user, token in
            try CoreReply.value(
                History.self,
                from: BridgeEntryHistory(dir, site.branch, site.prefix, user, token, collection, path, limit))
        }
    }

    /// An entry as it was at one of its published changes, read-only.
    public func entry(_ site: Site, collection: String, path: String, at rev: String) async throws -> Entry {
        try await onSite(site) { dir, user, token in
            try CoreReply.value(
                Entry.self, from: BridgeEntryAt(dir, site.branch, site.prefix, user, token, collection, path, rev))
        }
    }

    /// Puts an entry back in its draft as it was at `rev`, keeping its links to its cross-posts (ADR 0222).
    public func restoreEntry(
        _ site: Site, collection: String, path: String, rev: String, base: String, author: (name: String, email: String)
    ) async throws -> Saved {
        let saved = try await onSite(site) { dir, user, token in
            try CoreReply.value(
                Saved.self,
                from: BridgeRestoreEntry(
                    dir, site.branch, site.prefix, user, token, collection, path, rev, base, author.name, author.email))
        }
        Self.draftsChanged(site.id)
        return saved
    }

    /// Renames an entry, or moves it into another collection, in a draft; the reply's `path` is its new file (ADR 0222).
    public func moveEntry(
        _ site: Site, collection: String, path: String, to target: String, name: String, base: String,
        author: (name: String, email: String)
    ) async throws -> Saved {
        let saved = try await onSite(site) { dir, user, token in
            try CoreReply.value(
                Saved.self,
                from: BridgeMoveEntryTo(
                    dir, site.branch, site.prefix, user, token, collection, target, path, name, base, author.name,
                    author.email))
        }
        Self.draftsChanged(site.id)
        return saved
    }

    /// Copies an entry, with its unpublished changes, into a new draft; the reply's `path` is the copy (ADR 0222).
    public func duplicateEntry(
        _ site: Site, collection: String, path: String, name: String, author: (name: String, email: String)
    ) async throws -> Saved {
        let saved = try await onSite(site) { dir, user, token in
            try CoreReply.value(
                Saved.self,
                from: BridgeDuplicateEntry(
                    dir, site.branch, site.prefix, user, token, collection, path, name, author.name, author.email))
        }
        Self.draftsChanged(site.id)
        return saved
    }

    /// What copying a post into a collection of another site would do (ADR 0230). It writes nothing.
    public func reviewCopy(
        of path: String, in collection: String, from site: Site, to other: Site, collection target: String
    ) async throws -> SiteCopyPlan {
        try await onSites(site, other) { from, to in
            try CoreReply.value(
                SiteCopyPlan.self,
                from: BridgeSiteCopyPrepare(
                    from.dir, site.branch, site.prefix, from.user, from.token, site.liveURL ?? "", to.dir, other.branch,
                    other.prefix, to.user, to.token, collection, path, target))
        }
    }

    /// Copies a post into a collection of another site, as a draft there with its pictures; the reply's `path` is the copy
    /// (ADR 0230). It is `stale` when either site changed since `plan`.
    public func copyEntry(
        _ path: String, in collection: String, from site: Site, to other: Site, collection target: String,
        plan: SiteCopyPlan, name: String, author: (name: String, email: String)
    ) async throws -> Saved {
        let saved = try await onSites(site, other) { from, to in
            try CoreReply.value(
                Saved.self,
                from: BridgeSiteCopyCreate(
                    from.dir, site.branch, site.prefix, from.user, from.token, site.liveURL ?? "", to.dir, other.branch,
                    other.prefix, to.user, to.token, collection, path, target, plan.sourceRev, plan.sourceBase,
                    plan.destinationRev, name, author.name, author.email))
        }
        Self.draftsChanged(other.id)
        return saved
    }

    /// Adds a picture to a post, in the post's draft with the post (ADR 0189). `name` is the file's own name; the core
    /// makes it free in the site's media folder. The reply's `rev` is the post's new base. The bytes go through a file in
    /// the app's upload folder, which the core reads only from inside, and which is removed afterwards.
    ///
    /// It goes to `folder` in the media target, or with no `target` to the site's first. A bucket gets the picture there at
    /// once, with the keys in `storage`; the post's draft is not touched, and `rev` is empty.
    public func addPicture(
        _ site: Site, storage: [MediaS3Identity], target: String = "", folder: String = "", collection: String,
        path: String, siteFile: String = "", base: String, data: Data, name: String, isAttachment: Bool = false,
        author: (name: String, email: String)
    ) async throws -> MediaAdded {
        let identities = try Self.json(storage)
        let (uploads, file) = try Self.uploadFile(data, name: name)
        defer { try? FileManager.default.removeItem(at: file.deletingLastPathComponent()) }
        return try await onSite(site) { dir, user, token in
            try CoreReply.value(
                MediaAdded.self,
                from: BridgeMediaAddToEntry(
                    dir, site.branch, site.prefix, user, token, identities, uploads.path, file.path, target, folder,
                    collection, path, siteFile,
                    base, isAttachment, author.name, author.email))
        }
    }

    /// Writes bytes to a file of their own in the app's upload folder. The caller removes the file's folder afterwards.
    private static func uploadFile(_ data: Data, name: String) throws -> (uploads: URL, file: URL) {
        let uploads = FileManager.default.temporaryDirectory.appendingPathComponent("PostPictures", isDirectory: true)
        let holder = uploads.appendingPathComponent(UUID().uuidString, isDirectory: true)
        try FileManager.default.createDirectory(at: holder, withIntermediateDirectories: true)
        let file = holder.appendingPathComponent(name.isEmpty ? "picture" : name)
        do {
            try data.write(to: file)
        } catch {
            try? FileManager.default.removeItem(at: holder)
            throw error
        }
        return (uploads, file)
    }

    // MARK: - The media library (ADR 0224)

    /// Every file in the site's media folders and buckets, with the posts that use each. `storage` has this device's keys
    /// for the buckets; one without them is reported in `statuses`.
    public func mediaLibrary(_ site: Site, storage: [MediaS3Identity]) async throws -> MediaLibraryPage {
        let identities = try Self.json(storage)
        return try await onSite(site) { dir, user, token in
            var assets: [MediaAsset] = []
            var cursor = ""
            while true {
                let page = try CoreReply.value(
                    MediaLibraryPage.self,
                    from: BridgeMediaLibrary(
                        dir, site.branch, site.prefix, user, token, identities, "", "", cursor, 5000))
                assets += page.assets
                guard !page.nextCursor.isEmpty else {
                    return MediaLibraryPage(
                        assets: assets, statuses: page.statuses, incomplete: page.incomplete, nextCursor: "")
                }
                cursor = page.nextCursor
            }
        }
    }

    /// A library file's bytes: a repository file by its path, or an object by its target and key.
    public func mediaFile(
        _ site: Site, storage: [MediaS3Identity], path: String, target: String, key: String
    ) async throws -> Data {
        let identities = try Self.json(storage)
        return try await onSite(site) { dir, user, token in
            let file = try CoreReply.value(
                MediaExport.self,
                from: BridgeMediaExport(dir, site.branch, site.prefix, user, token, identities, path, target, key))
            guard let data = Data(base64Encoded: file.dataBase64) else {
                throw OmasivError(code: "invalid", message: "The file could not be read.")
            }
            return data
        }
    }

    /// Adds a file to a media target, straight to the published site. The site is fetched first, because the core
    /// refuses a change to a publish branch that has moved.
    public func addMedia(
        _ site: Site, storage: [MediaS3Identity], data: Data, name: String, target: String, folder: String,
        isAttachment: Bool, author: (name: String, email: String)
    ) async throws -> MediaRef {
        let identities = try Self.json(storage)
        try await fetch(site)
        let (uploads, file) = try Self.uploadFile(data, name: name)
        defer { try? FileManager.default.removeItem(at: file.deletingLastPathComponent()) }
        let added = try await onSite(site) { dir, user, token in
            try CoreReply.value(
                MediaRef.self,
                from: BridgeMediaUploadFile(
                    dir, site.branch, site.prefix, user, token, identities, uploads.path, file.path, target, folder,
                    isAttachment, author.name, author.email))
        }
        Self.draftsChanged(site.id)
        return added
    }

    /// Puts a new picture in the place of the one at `path`, on the published site at once. It keeps the old one's name, and
    /// is converted to its format when it has another (ADR 0229).
    public func replaceMedia(
        _ site: Site, path: String, data: Data, author: (name: String, email: String)
    ) async throws {
        try await fetch(site)
        let (uploads, file) = try Self.uploadFile(data, name: (path as NSString).lastPathComponent)
        defer { try? FileManager.default.removeItem(at: file.deletingLastPathComponent()) }
        _ = try await onSite(site) { dir, user, token in
            try CoreReply.value(
                MediaRef.self,
                from: BridgeMediaReplaceFile(
                    dir, site.branch, site.prefix, user, token, uploads.path, file.path, path, author.name, author.email))
        }
        Self.draftsChanged(site.id)
    }

    /// Adds a copy of the picture at `path` in another format, such as ".webp", to the published site, and drafts the posts
    /// that use it so they use the copy. The posts that had a draft already are in the result's `skipped`.
    public func convertMedia(
        _ site: Site, path: String, to ending: String, author: (name: String, email: String)
    ) async throws -> MediaConvertResult {
        try await fetch(site)
        let result = try await onSite(site) { dir, user, token in
            try CoreReply.value(
                MediaConvertResult.self,
                from: BridgeMediaConvert(
                    dir, site.branch, site.prefix, user, token, path, ending, author.name, author.email))
        }
        Self.draftsChanged(site.id)
        return result
    }

    /// What saving an edited picture does to the original and to the posts (ADR 0235).
    public enum MediaEditSave: String, Sendable {
        /// A new file beside the original. No post changes.
        case copy
        /// A new file, and a draft for each post that uses the original so it uses the new one.
        case update
        /// The edit takes the original's place, in its format, on the published site at once.
        case replace
    }

    /// How large the edited picture would be, in pixels and bytes. Nothing is read from the site or saved.
    public nonisolated static func measureMediaEdit(_ data: Data, _ edit: MediaEdit) async throws -> MediaPreview {
        let json = try Self.json(edit)
        return try await Task.detached(priority: .userInitiated) {
            try CoreReply.value(MediaPreview.self, from: BridgeMediaMeasureEdit(data, json))
        }.value
    }

    /// The edited picture's bytes and its format's ending, such as ".jpg". Nothing is read from the site or saved.
    public nonisolated static func applyMediaEdit(_ data: Data, _ edit: MediaEdit) async throws -> (data: Data, ending: String) {
        let json = try Self.json(edit)
        return try await Task.detached(priority: .userInitiated) {
            let made = try CoreReply.value(MediaPreview.self, from: BridgeMediaApplyEdit(data, json))
            guard let bytes = Data(base64Encoded: made.dataBase64) else {
                throw OmasivError(code: "invalid", message: "The edited picture could not be read.")
            }
            return (bytes, made.ext)
        }.value
    }

    /// Edits a picture of the library and saves the result. A picture in a bucket is only saved as a copy.
    public func saveMediaEdit(
        _ site: Site, storage: [MediaS3Identity], asset: MediaAsset, edit: MediaEdit, as how: MediaEditSave,
        author: (name: String, email: String)
    ) async throws -> MediaConvertResult {
        let identities = try Self.json(storage)
        let json = try Self.json(edit)
        try await fetch(site)
        let result = try await onSite(site) { dir, user, token in
            try CoreReply.value(
                MediaConvertResult.self,
                from: BridgeMediaSaveEdit(
                    dir, site.branch, site.prefix, user, token, identities, asset.path, asset.target, asset.key, json,
                    how.rawValue, author.name, author.email))
        }
        Self.draftsChanged(site.id)
        return result
    }

    /// Deletes one library file from the published site. A file that posts use is refused with the code "inUse", whose
    /// `mediaInUse` names them, unless `force` is set.
    public func deleteMedia(
        _ site: Site, storage: [MediaS3Identity], path: String, target: String, key: String, force: Bool,
        author: (name: String, email: String)
    ) async throws {
        let identities = try Self.json(storage)
        let paths = try Self.json(path.isEmpty ? [] : [path])
        let keys = try Self.json(key.isEmpty ? [] : [key])
        try await fetch(site)
        try await onSite(site) { dir, user, token in
            try CoreReply.empty(
                BridgeMediaDelete(
                    dir, site.branch, site.prefix, user, token, identities, paths, target, keys, force, author.name,
                    author.email))
        }
        Self.draftsChanged(site.id)
    }

    /// Saves a file's alt text as a draft. The file's focal point is kept. An empty text removes it.
    public func saveMediaAlt(
        _ site: Site, _ asset: MediaAsset, alt: String, author: (name: String, email: String)
    ) async throws {
        let json = try Self.json(
            MediaMetadata(
                altSet: !alt.isEmpty, alt: alt, focalSet: asset.focalSet, focalX: asset.focalX, focalY: asset.focalY))
        let saved = try await onSite(site) { dir, user, token in
            try CoreReply.value(
                MediaMetadataSaved.self,
                from: BridgeMediaSaveMetadata(
                    dir, site.branch, site.prefix, user, token, asset.id, asset.metaBase, json, author.name,
                    author.email))
        }
        if saved.changed { Self.draftsChanged(site.id) }
    }

    /// The links in an entry and the links to it from other entries (ADR 0185).
    public func entryLinks(_ site: Site, path: String) async throws -> EntryLinks {
        let (user, token) = try await auth(for: site)
        let dir = folder(for: site).path
        return try await Task.detached {
            try CoreReply.value(EntryLinks.self, from: BridgeEntryLinks(dir, site.branch, site.prefix, user, token, path))
        }.value
    }

    /// The links on the published site that need a look, with what this device knows of the other sites (ADR 0231). It asks
    /// no other site.
    public func siteLinks(_ site: Site, results: [LinkResult], ignored: [String]) async throws -> SiteLinks {
        let (known, skipped) = (try Self.json(results), try Self.json(ignored))
        return try await onSite(site) { dir, user, token in
            try CoreReply.value(
                SiteLinks.self, from: BridgeSiteLinks(dir, site.branch, site.prefix, user, token, known, skipped))
        }
    }

    /// Asks each address whether it is alive (ADR 0231).
    public func checkLinks(_ addresses: [String]) async throws -> [LinkResult] {
        let json = try Self.json(addresses)
        return try await Task.detached { try CoreReply.value([LinkResult].self, from: BridgeCheckLinks(json)) }.value
    }

    /// Changes the address of one link in a post, in the post's draft (ADR 0231).
    public func fixLink(
        _ site: Site, _ link: LinkProblem, to address: String, author: (name: String, email: String)
    ) async throws {
        _ = try await onSite(site) { dir, user, token in
            try CoreReply.value(
                Saved.self,
                from: BridgeFixLink(
                    dir, site.branch, site.prefix, user, token, link.ref.collection, link.ref.path, Int(link.bodyLine),
                    Int(link.col), link.url, address, author.name, author.email))
        }
        Self.draftsChanged(site.id)
    }

    /// The address a link to a post has on its own site (ADR 0231).
    public func postAddress(_ site: Site, collection: String, path: String) async throws -> String {
        try await onSite(site) { dir, user, token in
            try CoreReply.value(
                String.self, from: BridgePostAddress(dir, site.branch, site.prefix, user, token, collection, path))
        }
    }

    /// The Internet Archive's latest copy of a page. The page's address is sent to the archive (ADR 0231).
    public func archivedCopy(of page: String) async throws -> String {
        try await Task.detached { try CoreReply.value(String.self, from: BridgeArchivedCopy(page)) }.value
    }

    /// The field rules an entry breaks with these values (ADR 0185).
    public func validateEntry(_ site: Site, collection: String, path: String, fieldsJSON: String) async throws
        -> [ValidationIssue]
    {
        let (user, token) = try await auth(for: site)
        let dir = folder(for: site).path
        return try await Task.detached {
            try CoreReply.value(
                [ValidationIssue].self,
                from: BridgeValidateEntry(dir, site.branch, site.prefix, user, token, collection, path, fieldsJSON))
        }.value
    }

    /// Does one action to many entries, each in its own draft, and says what happened to each (ADR 0183).
    public func bulkEntries(
        _ site: Site, action: BulkAction, refs: [EntryRef], author: (name: String, email: String)
    ) async throws -> [BulkOutcome] {
        let (user, token) = try await auth(for: site)
        let dir = folder(for: site).path
        let actionJSON = String(decoding: try JSONEncoder().encode(action), as: UTF8.self)
        let refsJSON = String(decoding: try JSONEncoder().encode(refs), as: UTF8.self)
        return try await Task.detached {
            try CoreReply.value(
                [BulkOutcome].self,
                from: BridgeBulkEntries(
                    dir, site.branch, site.prefix, user, token, actionJSON, refsJSON, author.name, author.email))
        }.value
    }

    /// The tags, categories or other values a field has over a collection, with drafts applied (ADR 0232).
    public func terms(_ site: Site, collection: String, field: String) async throws -> TermList {
        try await onSite(site) { dir, user, token in
            try CoreReply.value(
                TermList.self, from: BridgeTerms(dir, site.branch, site.prefix, user, token, collection, field))
        }
    }

    /// Puts one value in the place of others on every post that has them, each in its own draft (ADR 0232).
    public func changeTerms(
        _ site: Site, collection: String, field: String, from: [String], to: String, author: (name: String, email: String)
    ) async throws -> [BulkOutcome] {
        let json = try Self.json(from)
        let outcomes = try await onSite(site) { dir, user, token in
            try CoreReply.value(
                [BulkOutcome].self,
                from: BridgeChangeTerms(
                    dir, site.branch, site.prefix, user, token, collection, field, json, to, author.name, author.email))
        }
        Self.draftsChanged(site.id)
        return outcomes
    }

    /// Finds every post of a collection whose title, text or tags have the words, with drafts applied (ADR 0178, 0233).
    public func search(_ site: Site, collection: String, text: String) async throws -> SearchPage {
        let (user, token) = try await auth(for: site)
        let dir = folder(for: site).path
        return try await Task.detached {
            try CoreReply.value(
                SearchPage.self,
                from: BridgeSearch(dir, site.branch, site.prefix, user, token, text, collection, 0))
        }.value
    }

    /// Finds posts over several sites, best first (ADR 0233). It reads only what is on this device.
    public func search(_ sites: [Site], text: String, limit: Int) async throws -> SitesSearchPage {
        let json = try Self.json(
            sites.map {
                SearchSite(id: $0.id.uuidString, dir: folder(for: $0).path, branch: $0.branch, prefix: $0.prefix)
            })
        return try await Task.detached {
            try CoreReply.value(SitesSearchPage.self, from: BridgeSearchSites(json, text, limit))
        }.value
    }

    /// Keeps an account's sign-in. Use this and not the store, so that a refresh in progress does not undo it.
    public func saveCredential(_ credential: GitCredential, for account: UUID) async throws {
        try await tokens.save(credential, for: account)
    }

    /// Removes an account's sign-in, as `saveCredential` keeps one.
    public func removeCredential(for account: UUID) async throws {
        try await tokens.remove(for: account)
    }

    /// The account's sign-in with a fresh token, or nil when this device has none for it.
    public func credential(for account: UUID) async throws -> GitCredential? {
        try await tokens.credential(for: account)
    }

    /// Asks the host whether it still accepts an account's sign-in (ADR 0125). Only GitHub and GitLab can be asked.
    public func check(_ account: UUID, provider: String) async -> AccountCheck {
        guard let host = SignInHost(rawValue: provider) else { return .unknown }
        do {
            guard let token = try await tokens.credential(for: account)?.token else { return .unknown }
            let found = try await Task.detached {
                switch host {
                case .github: try CoreReply.value(GitAccount.self, from: BridgeGitHubAccount(token))
                case .gitlab: try CoreReply.value(GitAccount.self, from: BridgeGitLabAccount(token))
                }
            }.value
            return .working(avatar: URL(string: found.avatar))
        } catch let error as OmasivError where error.code == "auth" {
            return .refused
        } catch {
            return .unknown
        }
    }

    /// The username and token to pass for a site. A site with no sign-in gets empty strings (public repositories).
    func auth(for site: Site) async throws -> (String, String) {
        guard let account = site.accountID, let credential = try await tokens.credential(for: account) else {
            return ("", "")
        }
        return (credential.username, credential.token)
    }
}

/// Forwards the core's progress events to a Swift closure. The core calls it from its own goroutine.
final class ProgressForwarder: NSObject, BridgeEventCallbackProtocol, Sendable {
    private let handler: @Sendable (SyncProgress) -> Void

    init(_ handler: @escaping @Sendable (SyncProgress) -> Void) {
        self.handler = handler
    }

    func onEvent(_ operation: String?, phase: String?, done: Int64, total: Int64) {
        handler(SyncProgress(phase: phase ?? operation ?? "", done: done, total: total))
    }
}
