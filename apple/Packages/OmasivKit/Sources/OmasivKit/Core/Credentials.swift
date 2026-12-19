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
}

/// Keeps one credential per git host.
public protocol CredentialStore: Sendable {
    func load(host: String) async throws -> GitCredential?
    func save(_ credential: GitCredential, host: String) async throws
    func remove(host: String) async throws
    /// Whether new sign-ins are saved to iCloud Keychain. Turning it on moves this device's local sign-ins there (ADR 0110).
    func setSynchronizable(_ on: Bool) async throws
}

/// Keeps credentials in the keychain as synchronizable items, so iCloud Keychain carries them to the user's other devices
/// (ADR 0099). Each host is one item. The service name keeps a debug build's credentials apart from the release app's.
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
            try secrets.synchronizeLocalItems()
        } catch let e as SecretStoreError {
            throw OmasivError(code: "keychain", message: "the keychain could not sync the sign-ins (\(e.status))")
        }
    }

    public func load(host: String) async throws -> GitCredential? {
        guard let data = try read(host: host) else { return nil }
        return try JSONDecoder().decode(GitCredential.self, from: data)
    }

    public func save(_ credential: GitCredential, host: String) async throws {
        do {
            try secrets.save(try JSONEncoder().encode(credential), account: host, synchronizable: synchronizable)
        } catch let e as SecretStoreError {
            throw OmasivError(code: "keychain", message: "the keychain could not save the sign-in (\(e.status))")
        }
    }

    public func remove(host: String) async throws {
        do {
            try secrets.remove(account: host)
        } catch let e as SecretStoreError {
            throw OmasivError(code: "keychain", message: "the keychain could not remove the sign-in (\(e.status))")
        }
    }

    private func read(host: String) throws -> Data? {
        do {
            return try secrets.load(account: host)
        } catch let e as SecretStoreError {
            throw OmasivError(code: "keychain", message: "the keychain could not read the sign-in (\(e.status))")
        }
    }
}

/// Keeps credentials in memory. For tests and previews.
public actor MemoryCredentialStore: CredentialStore {
    private var items: [String: GitCredential] = [:]
    /// The flag the sync setting last gave. Memory is never shared, so it only records the setting for the tests.
    public private(set) var synchronizable = false

    public init() {}

    public func setSynchronizable(_ on: Bool) async throws { synchronizable = on }

    public func load(host: String) async throws -> GitCredential? { items[host] }
    public func save(_ credential: GitCredential, host: String) async throws { items[host] = credential }
    public func remove(host: String) async throws { items[host] = nil }
}
