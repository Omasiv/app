import Foundation

/// Reads and writes the device state through a `StateBacking`. Each device merges what it has with what is stored, so two
/// devices that change different records both keep their changes (ADR 0099). A save that loses a race is merged again
/// and retried (ADR 0122).
public actor DeviceStateStore {
    private let backing: StateBacking
    private let key: String

    /// - Parameter namespace: "" for the release app, "dev" for a debug build. The two never share state (ADR 0097).
    public init(backing: StateBacking, namespace: String) {
        self.backing = backing
        self.key = Self.key(namespace: namespace)
    }

    /// The key the state is stored under for a namespace. The key-value store used the same key before CloudKit.
    public static func key(namespace: String) -> String {
        namespace.isEmpty ? "omasiv.device-state.v1" : "omasiv.device-state.\(namespace).v1"
    }

    /// The state stored by any device, or an empty state.
    public func stored() async throws -> DeviceState {
        try await backing.fetch(key: key).state ?? DeviceState()
    }

    /// Merges the local state with the stored one and saves the result, retrying when another device saved first. Returns
    /// the merged state. Call it after a local change, and to fetch what other devices have changed.
    @discardableResult
    public func sync(local: DeviceState) async throws -> DeviceState {
        for _ in 0..<Self.maxAttempts {
            let stored = try await backing.fetch(key: key)
            let merged = DeviceState.merged(local, stored.state ?? DeviceState())
            if try await backing.replace(merged, key: key, ifVersion: stored.version) {
                return merged
            }
        }
        throw DeviceStateError.conflict
    }

    /// The state the key-value store held for a namespace before CloudKit, if any. Read once, on the first run after the
    /// change (ADR 0122).
    public static func legacyKeyValueState(in keyValues: KeyValueBacking, namespace: String) throws -> DeviceState? {
        try keyValues.data(forKey: key(namespace: namespace)).map {
            try JSONDecoder().decode(DeviceState.self, from: $0)
        }
    }

    static let maxAttempts = 5
}

public enum DeviceStateError: Error, Equatable {
    /// Other devices kept saving while this one tried; the state did not reach the store.
    case conflict
}
