import Foundation
import OmasivSync

/// The one place a sign-in is refreshed (ADR 0125). A host may accept a refresh token only once, so calls for the same
/// account that arrive during a refresh wait for it and share its result.
public actor TokenKeeper {
    /// A token is refreshed when it has less than this left.
    static let refreshWithin: TimeInterval = 120

    private let credentials: CredentialStore
    private let refresh: @Sendable (GitCredential) async throws -> GitCredential
    /// The reads in progress, by account.
    private var reading: [UUID: Task<GitCredential?, Error>] = [:]
    /// The refreshed sign-ins being saved, by account.
    private var saving: [UUID: Task<Void, Error>] = [:]
    /// How often each account's sign-in was changed by the user. A read that started before a change is out of date.
    private var changes: [UUID: Int] = [:]

    public init(
        credentials: CredentialStore, refresh: @escaping @Sendable (GitCredential) async throws -> GitCredential
    ) {
        self.credentials = credentials
        self.refresh = refresh
    }

    /// The account's sign-in with a token that works now, or nil when this device has none for it. A refreshed sign-in is
    /// saved before it is returned (ADR 0082, ADR 0096).
    public func credential(for account: UUID) async throws -> GitCredential? {
        if let reading = reading[account] { return try await reading.value }
        // The read is part of the shared work: a token read before another call's refresh would be out of date after it.
        let started = changes[account, default: 0]
        let task = Task { try await read(account, startedAt: started) }
        reading[account] = task
        // A change drops the read in progress, so what is here then belongs to a later one.
        defer { if changes[account, default: 0] == started { reading[account] = nil } }
        return try await task.value
    }

    /// Keeps a new sign-in. A refresh of the old one that is still running does not replace it.
    public func save(_ credential: GitCredential, for account: UUID) async throws {
        try await change(account) { try await $0.save(credential, key: $1) }
    }

    /// Removes a sign-in. A refresh that is still running does not bring it back.
    public func remove(for account: UUID) async throws {
        try await change(account) { try await $0.remove(key: $1) }
    }

    private func read(_ account: UUID, startedAt started: Int) async throws -> GitCredential? {
        let key = GitCredential.key(account: account)
        guard let saved = try await credentials.load(key: key) else { return nil }
        let expiring = saved.expiresAt.map { $0.timeIntervalSinceNow < Self.refreshWithin } ?? false
        guard expiring, !saved.refresh.isEmpty else { return saved }
        let renewed = try await refresh(saved)
        // Signing in or out while the host was answering wins, here or on another device.
        let stored = try await credentials.load(key: key)
        guard stored == saved, changes[account, default: 0] == started else { return stored }
        let save = Task { [credentials] in try await credentials.save(renewed, key: key) }
        saving[account] = save
        defer { saving[account] = nil }
        try await save.value
        return renewed
    }

    /// Makes a change that a read in progress must not undo. It is counted before and after, so that a read which started
    /// during it is out of date too, and it waits for a refreshed token that is already being saved.
    private func change(
        _ account: UUID, _ work: @Sendable (CredentialStore, String) async throws -> Void
    ) async throws {
        dropReads(of: account)
        defer { dropReads(of: account) }
        if let saving = saving[account] { _ = await saving.result }
        try await work(credentials, GitCredential.key(account: account))
    }

    private func dropReads(of account: UUID) {
        changes[account, default: 0] += 1
        reading[account] = nil
    }
}

/// What a host says about a sign-in.
public enum AccountCheck: Equatable, Sendable {
    /// It works. The picture is the one the host has for the user, when it has one.
    case working(avatar: URL?)
    /// The host no longer accepts it.
    case refused
    /// It was not checked, or the host could not answer.
    case unknown
}
