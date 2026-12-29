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
///
/// Every query is made from `serviceQuery`, so that the Mac uses the keychain iOS has and never its login keychain (ADR 0270).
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

    /// Saves a secret. An item that already exists keeps its own flag and is updated in place, so a copy shared with
    /// the other devices is never duplicated. A new item takes `synchronizable` (ADR 0110).
    public func save(_ data: Data, account: String, synchronizable: Bool = true) throws {
        let update = SecItemUpdate(
            itemQuery(account: account) as CFDictionary, [kSecValueData as String: data] as CFDictionary)
        if update == errSecSuccess { return }
        guard update == errSecItemNotFound else { throw SecretStoreError(status: update) }
        var add = itemQuery(account: account)
        add[kSecAttrSynchronizable as String] = synchronizable
        add[kSecValueData as String] = data
        add[kSecAttrAccessible as String] = kSecAttrAccessibleAfterFirstUnlock
        let status = SecItemAdd(add as CFDictionary, nil)
        guard status == errSecSuccess else { throw SecretStoreError(status: status) }
    }

    /// Whether the item is in iCloud Keychain, where removing it removes it from the user's other devices.
    public func isSynchronized(account: String) throws -> Bool {
        var query = itemQuery(account: account)
        query[kSecAttrSynchronizable as String] = true
        let status = SecItemCopyMatching(query as CFDictionary, nil)
        if status == errSecItemNotFound { return false }
        guard status == errSecSuccess else { throw SecretStoreError(status: status) }
        return true
    }

    public func remove(account: String) throws {
        let status = SecItemDelete(itemQuery(account: account) as CFDictionary)
        guard status == errSecSuccess || status == errSecItemNotFound else { throw SecretStoreError(status: status) }
    }

    /// Moves this device's local items into iCloud Keychain (ADR 0110). When a shared copy with the same account already
    /// exists, that copy is kept and the local item is removed: the shared copy is the one the other devices use.
    /// - Parameter isDeviceOnly: says which items, by account, stay on this device (ADR 0128).
    public func synchronizeLocalItems(except isDeviceOnly: (String) -> Bool = { _ in false }) throws {
        var out: AnyObject?
        let status = SecItemCopyMatching(localItemsQuery() as CFDictionary, &out)
        if status == errSecItemNotFound { return }
        guard status == errSecSuccess, let items = out as? [[String: Any]] else {
            throw SecretStoreError(status: status)
        }
        for item in items {
            guard let account = item[kSecAttrAccount as String] as? String,
                !isDeviceOnly(account), let data = item[kSecValueData as String] as? Data
            else { continue }
            var add = itemQuery(account: account)
            add[kSecAttrSynchronizable as String] = true
            add[kSecValueData as String] = data
            add[kSecAttrAccessible as String] = kSecAttrAccessibleAfterFirstUnlock
            let added = SecItemAdd(add as CFDictionary, nil)
            guard added == errSecSuccess || added == errSecDuplicateItem else { throw SecretStoreError(status: added) }
            // The local copy only: the delete matches the unsynchronized item by service and account. The lookup query's
            // return and match-all options are refused by SecItemDelete (-50), so they are not used here.
            let removed = SecItemDelete(localItemQuery(account: account) as CFDictionary)
            guard removed == errSecSuccess || removed == errSecItemNotFound else {
                throw SecretStoreError(status: removed)
            }
        }
    }

    /// Matches the item whether or not it is synchronized, so an item saved on another device is found.
    func itemQuery(account: String) -> [String: Any] {
        serviceQuery([
            kSecAttrAccount as String: account,
            kSecAttrSynchronizable as String: kSecAttrSynchronizableAny,
        ])
    }

    /// This device's own copy of an item.
    func localItemQuery(account: String) -> [String: Any] {
        serviceQuery([kSecAttrAccount as String: account, kSecAttrSynchronizable as String: false])
    }

    /// Every item that is only on this device, with its secret.
    func localItemsQuery() -> [String: Any] {
        serviceQuery([
            kSecAttrSynchronizable as String: false,
            kSecReturnAttributes as String: true,
            kSecReturnData as String: true,
            kSecMatchLimit as String: kSecMatchLimitAll,
        ])
    }

    private func serviceQuery(_ more: [String: Any]) -> [String: Any] {
        let query: [String: Any] = [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecUseDataProtectionKeychain as String: true,
        ]
        return query.merging(more) { $1 }
    }
}
