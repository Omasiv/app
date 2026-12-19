import Foundation
import OmasivSync

/// The token a host gave the user. The core never sees where it is kept (ADR 0011); the shell passes it on each call.
public struct GitCredential: Codable, Equatable, Sendable {
    /// "github", "gitlab" or "token" (a token the user pasted, which cannot be refreshed).
    public var provider: String
    public var username: String
    public var token: String
    /// "" when the host gave no refresh token.
    public var refresh: String
    /// nil when the token does not expire.
    public var expiresAt: Date?

    public init(provider: String, username: String, token: String, refresh: String = "", expiresAt: Date? = nil) {
        self.provider = provider
        self.username = username
        self.token = token
        self.refresh = refresh
        self.expiresAt = expiresAt
    }

    /// Where a git account's sign-in is kept (ADR 0125).
    public static func key(account: UUID) -> String { "git:\(account.uuidString.lowercased())" }

    /// Where a deploy token is kept (ADR 0126). The provider of such an item is "deploy".
    public static func key(deployToken: UUID) -> String { "deploy:\(deployToken.uuidString.lowercased())" }

    /// Where a service account's secret is kept (ADR 0128), for every service but Bluesky.
    public static func key(service: UUID) -> String { "service:\(service.uuidString.lowercased())" }

    /// Where a Bluesky session is kept. Its refresh tokens work once, so two devices sharing one would sign each other
    /// out: it stays on this device, whatever the sync setting (ADR 0128).
    public static func key(session: UUID) -> String { "session:\(session.uuidString.lowercased())" }

    static func isDeviceOnly(key: String) -> Bool { key.hasPrefix("session:") }
}

/// Keeps each sign-in under a key: `GitCredential.key(account:)` for a git account, `key(deployToken:)` for a
/// deploy token, `key(service:)` or `key(session:)` for a service account.
public protocol CredentialStore: Sendable {
    func load(key: String) async throws -> GitCredential?
    func save(_ credential: GitCredential, key: String) async throws
    func remove(key: String) async throws
    /// Whether new sign-ins are saved to iCloud Keychain. Turning it on moves this device's local sign-ins there (ADR 0110).
    func setSynchronizable(_ on: Bool) async throws
    /// Whether the sign-in is in iCloud Keychain, so that removing it removes it from the user's other devices. Turning
    /// the sync setting off does not take it out.
    func isShared(key: String) async throws -> Bool
}

/// Keeps credentials in the keychain as synchronizable items, so iCloud Keychain carries them to the user's other devices
/// (ADR 0099). Each key is one item. The service name keeps a debug build's credentials apart from the release app's.
public actor KeychainCredentialStore: CredentialStore {
    private let secrets: SynchronizableSecrets
    /// Whether new sign-ins go to iCloud Keychain. Set from the device's sync setting (ADR 0110).
    private var synchronizable = false

    public init(service: String) {
        self.secrets = SynchronizableSecrets(service: service)
    }

    public func setSynchronizable(_ on: Bool) async throws {
        synchronizable = on
        guard on else { return }
        do {
            try secrets.synchronizeLocalItems(except: GitCredential.isDeviceOnly(key:))
        } catch let e as SecretStoreError {
            throw OmasivError(code: "keychain", message: "the keychain could not sync the sign-ins (\(e.status))")
        }
    }

    public func load(key: String) async throws -> GitCredential? {
        guard let data = try read(key: key) else { return nil }
        return try JSONDecoder().decode(GitCredential.self, from: data)
    }

    public func save(_ credential: GitCredential, key: String) async throws {
        do {
            try secrets.save(
                try JSONEncoder().encode(credential), account: key,
                synchronizable: synchronizable && !GitCredential.isDeviceOnly(key: key))
        } catch let e as SecretStoreError {
            throw OmasivError(code: "keychain", message: "the keychain could not save the sign-in (\(e.status))")
        }
    }

    public func remove(key: String) async throws {
        do {
            try secrets.remove(account: key)
        } catch let e as SecretStoreError {
            throw OmasivError(code: "keychain", message: "the keychain could not remove the sign-in (\(e.status))")
        }
    }

    public func isShared(key: String) async throws -> Bool {
        do {
            return try secrets.isSynchronized(account: key)
        } catch let e as SecretStoreError {
            throw OmasivError(code: "keychain", message: "the keychain could not read the sign-in (\(e.status))")
        }
    }

    private func read(key: String) throws -> Data? {
        do {
            return try secrets.load(account: key)
        } catch let e as SecretStoreError {
            throw OmasivError(code: "keychain", message: "the keychain could not read the sign-in (\(e.status))")
        }
    }
}

/// Keeps credentials in memory. For tests and previews.
public actor MemoryCredentialStore: CredentialStore {
    private var items: [String: GitCredential] = [:]
    /// The keys a keychain would share. Memory is never shared, so this only records it for the tests.
    private var shared: Set<String> = []
    /// The flag the sync setting last gave.
    public private(set) var synchronizable = false

    public init() {}

    public func setSynchronizable(_ on: Bool) async throws {
        synchronizable = on
        if on { shared = Set(items.keys.filter { !GitCredential.isDeviceOnly(key: $0) }) }
    }
    public func isShared(key: String) async throws -> Bool { shared.contains(key) }

    public func load(key: String) async throws -> GitCredential? { items[key] }
    public func save(_ credential: GitCredential, key: String) async throws {
        // As in the keychain, an item that exists keeps its own flag.
        if items[key] == nil, synchronizable, !GitCredential.isDeviceOnly(key: key) { shared.insert(key) }
        items[key] = credential
    }
    public func remove(key: String) async throws {
        items[key] = nil
        shared.remove(key)
    }
}
