import Foundation

/// Reads and writes the device state in a key-value store. Each device merges what it has with what is stored, so two
/// devices that change different records both keep their changes (ADR 0099).
public actor DeviceStateStore {
    private let backing: KeyValueBacking
    private let key: String

    /// - Parameter namespace: "" for the release app, "dev" for a debug build. The two never share state (ADR 0097).
    public init(backing: KeyValueBacking, namespace: String) {
        self.backing = backing
        self.key = namespace.isEmpty ? "omasiv.device-state.v1" : "omasiv.device-state.\(namespace).v1"
    }

    /// The state stored by any device, or an empty state.
    public func stored() -> DeviceState {
        guard let data = backing.data(forKey: key),
              let state = try? JSONDecoder().decode(DeviceState.self, from: data) else { return DeviceState() }
        return state
    }

    /// Merges the local state with the stored one, writes the result back, and returns it. Call it after a local change,
    /// and when another device has changed the store.
    @discardableResult
    public func sync(local: DeviceState) throws -> DeviceState {
        let merged = DeviceState.merged(local, stored())
        backing.set(try JSONEncoder().encode(merged), forKey: key)
        backing.synchronize()
        return merged
    }
}
