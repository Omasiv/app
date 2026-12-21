import Foundation
import OmasivCore

/// A repository that belongs to the user and not to a site (ADR 0131). The raw value is what a synced record keeps.
public enum AccountRepository: String, CaseIterable, Identifiable, Sendable {
    case library
    case reader

    public var id: String { rawValue }
    public var title: String { self == .library ? "Library" : "Reader" }

    /// The core keeps both on this branch.
    public static let branch = "main"

    /// What to tell the user when the core refuses a change.
    /// - Parameter attaching: the repository was to receive what is on this device.
    func explained(_ error: OmasivError, attaching: Bool = false) -> OmasivError {
        let text: String? =
            switch error.code {
            case "auth": "The host refused the sign-in for this repository."
            case "stale" where attaching, "alreadyExists" where attaching:
                "That repository already has a \(Self.branch) branch. Choose an empty one, or use it in place of this copy."
            case "notFound" where !attaching:
                "That repository has no \(Self.branch) branch, or it is not there any more."
            case "network": "Could not reach the repository: \(error.message)"
            default: nil
            }
        guard let text else { return error }
        return OmasivError(code: error.code, message: text)
    }
}

/// Where the Library or the Reader is kept on this device.
public struct RepositoryStatus: Equatable, Sendable {
    /// False until the user has started one or chosen one here.
    public var isSet: Bool
    /// "" when it is on this device only.
    public var url: String
    public var branch: String
    public var accountID: UUID?
    public var lastSync: Date?
    /// The files changed here since the last sync.
    public var pending: Int

    public init(
        isSet: Bool = false, url: String = "", branch: String = AccountRepository.branch, accountID: UUID? = nil,
        lastSync: Date? = nil, pending: Int = 0
    ) {
        self.isSet = isSet
        self.url = url
        self.branch = branch
        self.accountID = accountID
        self.lastSync = lastSync
        self.pending = pending
    }

    public var isLinked: Bool { isSet && !url.isEmpty }
}

/// Keeps the Library and the Reader on this device. Tests use one of their own.
public protocol RepositoryKeeper: Sendable {
    /// Uses no network.
    func status(_ kind: AccountRepository) async throws -> RepositoryStatus
    func create(_ kind: AccountRepository) async throws
    /// Sends what is on this device to an empty repository, and links it.
    func attach(_ kind: AccountRepository, url: String, account: UUID?) async throws
    /// Downloads a repository that holds one already. With `replacing` it takes the place of the linked one.
    func use(_ kind: AccountRepository, url: String, account: UUID?, replacing: Bool) async throws
    func unlink(_ kind: AccountRepository) async throws
    /// - Parameter onlyCopy: the user agreed to lose a copy that is nowhere else.
    func remove(_ kind: AccountRepository, onlyCopy: Bool) async throws
    /// Asks the remote whether another device sent changes since the last sync. It fetches nothing (ADR 0169).
    func incoming(_ kind: AccountRepository, account: UUID?) async throws -> Bool
    /// Sends and receives changes. With conflicts in the answer nothing was sent.
    func sync(_ kind: AccountRepository, account: UUID?) async throws -> SyncState
    /// - Parameter keepingLocal: for each file in conflict, whether to keep this device's version.
    func resolve(
        _ kind: AccountRepository, account: UUID?, revision: String, keepingLocal: [String: Bool]
    ) async throws -> SyncState
}

extension SiteClient: RepositoryKeeper {
    /// The app's own folder. Pressroom keeps a library and a reader in the folder above it (ADR 0131).
    nonisolated var repositoriesDir: String {
        dataDir.appendingPathComponent(SiteClient.shellFolder, isDirectory: true).path
    }

    public nonisolated func status(_ kind: AccountRepository) async throws -> RepositoryStatus {
        let dir = repositoriesDir
        return try await Task.detached {
            var status: RepositoryStatus
            switch kind {
            case .library:
                let found = try CoreReply.value(LibraryStatus.self, from: BridgeLibraryStatus(dir))
                status = Self.status(found.set, found.repoURL, found.branch, found.accountID, found.lastSync)
            case .reader:
                let found = try CoreReply.value(ReaderRepo.self, from: BridgeReaderRepoStatus(dir))
                status = Self.status(found.set, found.repoURL, found.branch, found.accountID, found.lastSync)
            }
            if status.isLinked {
                let reply = kind == .library ? BridgeLibrarySyncStatus(dir) : BridgeReaderSyncStatus(dir)
                status.pending = Int(try CoreReply.value(SyncState.self, from: reply).pending)
            }
            return status
        }.value
    }

    private nonisolated static func status(
        _ isSet: Bool, _ url: String, _ branch: String, _ account: String, _ lastSync: String
    ) -> RepositoryStatus {
        RepositoryStatus(
            isSet: isSet, url: url, branch: branch, accountID: UUID(uuidString: account),
            lastSync: try? Date(lastSync, strategy: .iso8601))
    }

    public nonisolated func create(_ kind: AccountRepository) async throws {
        let dir = repositoriesDir
        try await Self.asking(kind) {
            try CoreReply.empty(kind == .library ? BridgeLibraryCreate(dir) : BridgeReaderRepoCreate(dir))
        }
    }

    public nonisolated func attach(_ kind: AccountRepository, url: String, account: UUID?) async throws {
        let dir = repositoriesDir
        let id = account?.uuidString ?? ""
        let (user, token) = try await signIn(account)
        try await Self.asking(kind, attaching: true) {
            try CoreReply.empty(
                kind == .library
                    ? BridgeLibraryAttach(dir, url, id, user, token, nil)
                    : BridgeReaderRepoAttach(dir, url, id, user, token, nil))
        }
    }

    public nonisolated func use(
        _ kind: AccountRepository, url: String, account: UUID?, replacing: Bool
    ) async throws {
        let dir = repositoriesDir
        let branch = AccountRepository.branch
        let id = account?.uuidString ?? ""
        let (user, token) = try await signIn(account)
        try await Self.asking(kind) {
            let reply =
                switch (kind, replacing) {
                case (.library, false): BridgeLibrarySet(dir, url, branch, id, user, token, nil)
                case (.library, true): BridgeLibraryReplace(dir, url, branch, id, user, token, nil)
                case (.reader, false): BridgeReaderRepoSet(dir, url, branch, id, user, token, nil)
                case (.reader, true): BridgeReaderRepoReplace(dir, url, branch, id, user, token, nil)
                }
            try CoreReply.empty(reply)
        }
    }

    public nonisolated func unlink(_ kind: AccountRepository) async throws {
        let dir = repositoriesDir
        try await Self.asking(kind) {
            try CoreReply.empty(kind == .library ? BridgeLibraryUnlink(dir) : BridgeReaderRepoUnlink(dir))
        }
    }

    public nonisolated func remove(_ kind: AccountRepository, onlyCopy: Bool) async throws {
        let dir = repositoriesDir
        try await Self.asking(kind) {
            try CoreReply.empty(
                kind == .library ? BridgeLibraryRemove(dir, onlyCopy) : BridgeReaderRepoRemove(dir, onlyCopy))
        }
    }

    public nonisolated func incoming(_ kind: AccountRepository, account: UUID?) async throws -> Bool {
        let dir = repositoriesDir
        let (user, token) = try await signIn(account)
        return try await Self.asking(kind) {
            try CoreReply.value(
                SyncIncoming.self,
                from: kind == .library
                    ? BridgeLibrarySyncIncoming(dir, user, token) : BridgeReaderSyncIncoming(dir, user, token))
        }.incoming
    }

    public nonisolated func sync(_ kind: AccountRepository, account: UUID?) async throws -> SyncState {
        let dir = repositoriesDir
        let (user, token) = try await signIn(account)
        return try await Self.asking(kind) {
            try CoreReply.value(
                SyncState.self,
                from: kind == .library
                    ? BridgeLibrarySync(dir, user, token, nil) : BridgeReaderSync(dir, user, token, nil))
        }
    }

    public nonisolated func resolve(
        _ kind: AccountRepository, account: UUID?, revision: String, keepingLocal: [String: Bool]
    ) async throws -> SyncState {
        struct Choice: Encodable {
            let path: String
            let side: String
        }
        let dir = repositoriesDir
        let choices = keepingLocal.map { Choice(path: $0.key, side: $0.value ? "local" : "remote") }
        let json = String(decoding: try JSONEncoder().encode(choices), as: UTF8.self)
        let (user, token) = try await signIn(account)
        return try await Self.asking(kind) {
            try CoreReply.value(
                SyncState.self,
                from: kind == .library
                    ? BridgeLibrarySyncResolve(dir, revision, json, user, token, nil)
                    : BridgeReaderSyncResolve(dir, revision, json, user, token, nil))
        }
    }

    /// The username and token of an account. One that was named but has no sign-in here is an error, so that a private
    /// repository does not look as if it were missing.
    private func signIn(_ account: UUID?) async throws -> (String, String) {
        guard let account else { return ("", "") }
        guard let found = try await credential(for: account) else {
            throw OmasivError(code: "auth", message: "Sign in to this repository's git account on this device first.")
        }
        return (found.username, found.token)
    }

    private nonisolated static func asking<T: Sendable>(
        _ kind: AccountRepository, attaching: Bool = false, _ call: @escaping @Sendable () throws -> T
    ) async throws -> T {
        do {
            return try await Task.detached { try call() }.value
        } catch let e as OmasivError {
            throw kind.explained(e, attaching: attaching)
        }
    }
}
