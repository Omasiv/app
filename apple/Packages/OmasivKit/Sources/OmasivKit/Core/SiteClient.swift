import Foundation
import OmasivCore
import os

private let cloneLog = Logger(subsystem: "com.omasiv", category: "clone")

/// A progress step of a long operation (clone, fetch). done and total count objects; total is 0 when unknown.
public struct SyncProgress: Equatable, Sendable {
    public let phase: String
    public let done: Int64
    public let total: Int64
}

/// Runs the site calls against the core: clone, fetch, the overview, collections and entries. Each site is cloned into
/// its own folder under the shell folder of the data directory. It keeps the credentials refreshed before a call, and saves each new pair
/// before it is used (ADR 0082, ADR 0096).
public actor SiteClient {
    /// A token is refreshed when it has less than this left.
    static let refreshWithin: TimeInterval = 120

    /// The folder under the data directory that this app owns. The earlier app's files sit beside it and are not read.
    public static let shellFolder = "shell"

    private let dataDir: URL
    private let credentials: CredentialStore
    private let signIn: SignInClient

    public init(dataDir: URL, credentials: CredentialStore, signIn: SignInClient) {
        self.dataDir = dataDir
        self.credentials = credentials
        self.signIn = signIn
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
        let (user, token) = try await auth(for: site.host)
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
        let (user, token) = try await auth(for: site.host)
        let dir = folder(for: site).path
        let events = ProgressForwarder(progress)
        try await Task.detached {
            try CoreReply.empty(BridgeFetch(dir, user, token, events))
        }.value
    }

    /// The site's status as this device sees it. Makes no network calls.
    public func overview(_ site: Site) async throws -> SiteOverview {
        let (user, token) = try await auth(for: site.host)
        let dir = folder(for: site).path
        return try await Task.detached {
            try CoreReply.value(SiteOverview.self, from: BridgeSiteOverview(dir, site.branch, site.prefix, user, token))
        }.value
    }

    /// The newest build of the site's publish branch on its deploy host (ADR 0103). Throws when the site has no host
    /// or no token for it is saved.
    public func deployStatus(_ site: Site) async throws -> DeployStatus {
        guard let host = site.deployHost.flatMap(DeployHost.init(rawValue:)),
            let project = site.deployProject, !project.isEmpty
        else {
            throw OmasivError(code: "invalid", message: "This site has no deploy host.")
        }
        guard let credential = try await credentials.load(host: host.credentialKey) else {
            throw OmasivError(code: "invalid", message: "Add a \(host.title) token to check deploys.")
        }
        let token = credential.token
        let branch = site.branch
        return try await Task.detached {
            try CoreReply.value(DeployStatus.self, from: BridgeDeployStatus(host.rawValue, token, project, branch))
        }.value
    }

    /// The collections the site's schema declares.
    public func collections(_ site: Site) async throws -> [Collection] {
        let (user, token) = try await auth(for: site.host)
        let dir = folder(for: site).path
        return try await Task.detached {
            try CoreReply.value([Collection].self, from: BridgeCollections(dir, site.branch, site.prefix, user, token))
        }.value
    }

    /// The entries of one collection. limit 0 means the default cap.
    public func entries(_ site: Site, collection: String, limit: Int = 0) async throws -> EntryList {
        let (user, token) = try await auth(for: site.host)
        let dir = folder(for: site).path
        return try await Task.detached {
            try CoreReply.value(
                EntryList.self, from: BridgeEntries(dir, site.branch, site.prefix, user, token, collection, limit))
        }.value
    }

    /// The username and token to pass for a host. A host with no sign-in gets empty strings (public repositories).
    private func auth(for host: String) async throws -> (String, String) {
        guard var credential = try await credentials.load(host: host) else { return ("", "") }
        let expiring = credential.expiresAt.map { $0.timeIntervalSinceNow < Self.refreshWithin } ?? false
        if expiring, !credential.refresh.isEmpty {
            credential = try await signIn.refresh(credential)
            try await credentials.save(credential, host: host)
        }
        return (credential.username, credential.token)
    }
}

/// Forwards the core's progress events to a Swift closure. The core calls it from its own goroutine.
final class ProgressForwarder: NSObject, BridgeEventCallbackProtocol, @unchecked Sendable {
    private let handler: @Sendable (SyncProgress) -> Void

    init(_ handler: @escaping @Sendable (SyncProgress) -> Void) {
        self.handler = handler
    }

    func onEvent(_ operation: String?, phase: String?, done: Int64, total: Int64) {
        handler(SyncProgress(phase: phase ?? operation ?? "", done: done, total: total))
    }
}
