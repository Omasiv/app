import CloudKit
import Foundation

/// The device state as it is stored, with the version the store had when it was read (ADR 0122). A save only goes
/// through when the version is still the same, so two devices saving at once cannot overwrite each other.
public struct StoredState: Sendable, Equatable {
    public let state: DeviceState?
    /// Nil when nothing is stored yet, or when the store has no versions.
    public let version: String?

    public init(state: DeviceState?, version: String?) {
        self.state = state
        self.version = version
    }
}

/// Where the device state is stored and sent from (ADR 0122).
public protocol StateBacking: Sendable {
    /// The stored state and its version. Nothing stored gives a nil state.
    func fetch(key: String) async throws -> StoredState
    /// Saves the state if the stored version is still `ifVersion`. Returns false when another save came first, so the
    /// caller must merge again and retry.
    func replace(_ state: DeviceState, key: String, ifVersion: String?) async throws -> Bool
}

/// Keeps the state in memory, with versions, for tests. `simulateConflicts` makes saves fail as if another device had
/// saved first.
public actor MemoryStateBacking: StateBacking {
    private var values: [String: (data: Data, version: Int)] = [:]
    private var conflictsRemaining = 0
    /// The state an empty store holds: encoding a value with no optionals cannot fail.
    private static let emptyState: Data = (try? JSONEncoder().encode(DeviceState())) ?? Data()

    public init() {}

    /// The next `count` saves fail, and the stored version moves on as if another device had saved.
    public func simulateConflicts(_ count: Int) {
        conflictsRemaining = count
    }

    public func fetch(key: String) async throws -> StoredState {
        guard let entry = values[key] else { return StoredState(state: nil, version: nil) }
        return StoredState(
            state: try JSONDecoder().decode(DeviceState.self, from: entry.data), version: String(entry.version))
    }

    public func replace(_ state: DeviceState, key: String, ifVersion: String?) async throws -> Bool {
        let current = values[key]?.version
        if conflictsRemaining > 0 {
            // Another device saved first: the stored version moves on, and this save is refused.
            conflictsRemaining -= 1
            values[key] = (values[key]?.data ?? Self.emptyState, (current ?? 0) + 1)
            return false
        }
        guard current.map(String.init) == ifVersion else { return false }
        values[key] = (try JSONEncoder().encode(state), (current ?? 0) + 1)
        return true
    }
}

/// Reads and writes the state through a key-value backing. It has no versions, so it cannot detect a conflict. Kept
/// for tests and for reading the state the key-value store held before CloudKit (ADR 0122).
public struct KeyValueStateBacking: StateBacking {
    private let keyValues: KeyValueBacking

    public init(_ keyValues: KeyValueBacking) {
        self.keyValues = keyValues
    }

    public func fetch(key: String) async throws -> StoredState {
        let state = try keyValues.data(forKey: key).map { try JSONDecoder().decode(DeviceState.self, from: $0) }
        return StoredState(state: state, version: nil)
    }

    public func replace(_ state: DeviceState, key: String, ifVersion: String?) async throws -> Bool {
        keyValues.set(try JSONEncoder().encode(state), forKey: key)
        keyValues.synchronize()
        return true
    }
}

/// Stores the state as one record in the user's private CloudKit database (ADR 0122). The record's change tag is the
/// version: a save sends the tag it read, and the server refuses it when another device has saved since.
public actor CloudKitStateBacking: StateBacking {
    /// The container for the app. It must exist in the developer account before the app can sync.
    public static let containerIdentifier = "iCloud.com.omasiv.app"
    static let zoneName = "OmasivState"
    static let recordType = "DeviceState"
    static let payloadField = "payload"

    private let database: CKDatabase
    private let zoneID = CKRecordZone.ID(zoneName: zoneName, ownerName: CKCurrentUserDefaultName)
    /// The record last read or saved for each key. Its change tag is the version a save must match.
    private var records: [String: CKRecord] = [:]
    private var zoneReady = false

    public init(containerIdentifier: String = containerIdentifier) {
        database = CKContainer(identifier: containerIdentifier).privateCloudDatabase
    }

    public func fetch(key: String) async throws -> StoredState {
        try await ensureZone()
        let id = CKRecord.ID(recordName: key, zoneID: zoneID)
        do {
            let record = try await database.record(for: id)
            records[key] = record
            return StoredState(state: try Self.state(in: record), version: record.recordChangeTag)
        } catch let error as CKError where error.code == .unknownItem {
            records[key] = nil
            return StoredState(state: nil, version: nil)
        }
    }

    public func replace(_ state: DeviceState, key: String, ifVersion: String?) async throws -> Bool {
        try await ensureZone()
        let record: CKRecord
        if let ifVersion {
            // Only the record read at this version can be saved over; anything else is a conflict to merge first.
            guard let cached = records[key], cached.recordChangeTag == ifVersion else { return false }
            record = cached
        } else {
            record = CKRecord(recordType: Self.recordType, recordID: CKRecord.ID(recordName: key, zoneID: zoneID))
        }
        record[Self.payloadField] = try JSONEncoder().encode(state) as CKRecordValue
        do {
            records[key] = try await database.save(record)
            return true
        } catch let error as CKError where error.code == .serverRecordChanged {
            return false
        }
    }

    /// Creates the zone, and a subscription to it that sends a silent push when the state changes (ADR 0122). Saving a
    /// subscription that already exists replaces it, so this is safe to run on every launch.
    private func ensureZone() async throws {
        guard !zoneReady else { return }
        _ = try await database.save(CKRecordZone(zoneID: zoneID))
        let subscription = CKRecordZoneSubscription(zoneID: zoneID, subscriptionID: Self.subscriptionID)
        let notice = CKSubscription.NotificationInfo()
        notice.shouldSendContentAvailable = true
        subscription.notificationInfo = notice
        _ = try await database.save(subscription)
        zoneReady = true
    }

    static let subscriptionID = "omasiv.state.changes"

    private static func state(in record: CKRecord) throws -> DeviceState {
        guard let data = record[payloadField] as? Data else { return DeviceState() }
        return try JSONDecoder().decode(DeviceState.self, from: data)
    }
}
