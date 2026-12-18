import Foundation
import Security

/// A failure from the keychain. The status is the Security framework's code.
public struct SecretStoreError: Error, Equatable, Sendable {
    public let status: OSStatus

    public init(status: OSStatus) {
        self.status = status
    }
}

/// Keeps secrets in the keychain as synchronizable items, so iCloud Keychain carries them to the user's other devices.
/// Apple encrypts them end to end. Values are opaque bytes; the caller encodes them.
public struct SynchronizableSecrets: Sendable {
    public let service: String

    /// - Parameter service: the keychain service name. Use a different one for a debug build (ADR 0099).
    public init(service: String) {
        self.service = service
    }

    public func load(account: String) throws -> Data? {
        var query = itemQuery(account: account)
        query[kSecReturnData as String] = true
        query[kSecMatchLimit as String] = kSecMatchLimitOne
        var out: AnyObject?
        let status = SecItemCopyMatching(query as CFDictionary, &out)
        if status == errSecItemNotFound { return nil }
        guard status == errSecSuccess, let data = out as? Data else { throw SecretStoreError(status: status) }
        return data
    }

    public func save(_ data: Data, account: String) throws {
        let update = SecItemUpdate(itemQuery(account: account) as CFDictionary, [kSecValueData as String: data] as CFDictionary)
        if update == errSecSuccess { return }
        guard update == errSecItemNotFound else { throw SecretStoreError(status: update) }
        var add = itemQuery(account: account)
        add[kSecAttrSynchronizable as String] = true
        add[kSecValueData as String] = data
        add[kSecAttrAccessible as String] = kSecAttrAccessibleAfterFirstUnlock
        let status = SecItemAdd(add as CFDictionary, nil)
        guard status == errSecSuccess else { throw SecretStoreError(status: status) }
    }

    public func remove(account: String) throws {
        let status = SecItemDelete(itemQuery(account: account) as CFDictionary)
        guard status == errSecSuccess || status == errSecItemNotFound else { throw SecretStoreError(status: status) }
    }

    /// Matches the item whether or not it is synchronized, so an item saved on another device is found.
    private func itemQuery(account: String) -> [String: Any] {
        [kSecClass as String: kSecClassGenericPassword,
         kSecAttrService as String: service,
         kSecAttrAccount as String: account,
         kSecAttrSynchronizable as String: kSecAttrSynchronizableAny]
    }
}
