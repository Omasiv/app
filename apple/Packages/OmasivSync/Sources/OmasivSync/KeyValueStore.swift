import Foundation

/// Where the device state is kept. The app uses iCloud; tests use memory.
public protocol KeyValueBacking: Sendable {
    func data(forKey key: String) -> Data?
    func set(_ data: Data, forKey key: String)
    /// Asks the store to send and receive changes. Returns false when it cannot.
    @discardableResult func synchronize() -> Bool
}

/// Keeps values in memory. For tests and previews; nothing is sent anywhere.
// Every read and write of `values` holds `lock`, which is why the unchecked Sendable is sound.
public final class MemoryKeyValueBacking: KeyValueBacking, @unchecked Sendable {
    private let lock = NSLock()
    private var values: [String: Data] = [:]

    public init() {}

    public func data(forKey key: String) -> Data? {
        lock.withLock { values[key] }
    }

    public func set(_ data: Data, forKey key: String) {
        lock.withLock { values[key] = data }
    }

    @discardableResult public func synchronize() -> Bool { true }

    /// Replaces a value as if another device had written it. Used to test a change arriving from elsewhere.
    public func simulateRemoteWrite(_ data: Data, forKey key: String) {
        set(data, forKey: key)
    }
}

/// The iCloud key-value store. It syncs across the devices signed in to the same iCloud account once the app has the
/// key-value entitlement; without it, values stay on this device.
public final class UbiquitousKeyValueBacking: KeyValueBacking, @unchecked Sendable {
    private let store: NSUbiquitousKeyValueStore

    public init(store: NSUbiquitousKeyValueStore = .default) {
        self.store = store
    }

    public func data(forKey key: String) -> Data? {
        store.data(forKey: key)
    }

    public func set(_ data: Data, forKey key: String) {
        store.set(data, forKey: key)
    }

    @discardableResult public func synchronize() -> Bool {
        store.synchronize()
    }

    /// Calls handler when another device changes the store. Keep the returned token while observing.
    public func observeChanges(_ handler: @escaping @Sendable () -> Void) -> NSObjectProtocol {
        NotificationCenter.default.addObserver(
            forName: NSUbiquitousKeyValueStore.didChangeExternallyNotification,
            object: store, queue: nil
        ) { _ in handler() }
    }
}
