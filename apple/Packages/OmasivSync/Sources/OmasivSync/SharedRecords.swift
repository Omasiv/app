import CloudKit
import Foundation

/// Records of one kind that the user's devices share, by id: the Outbox's jobs (ADR 0253) and the feeds' read marks (ADR 0286).
/// A save is refused when another device changed the record since this one last read it, so a job's record is its lock.
public protocol SharedRecords: Sendable {
    /// The payloads that changed since the last call; every one at the first call.
    func changes() async throws -> [String]
    /// Saves payloads by id. It returns those that were refused, with the payload another device saved first.
    func save(_ payloads: [String: String]) async throws -> [String: String]
    /// Reads every record again at the next `changes()`: the last ones were not used.
    func startOver() async
}

/// This device has no iCloud account, so there is nobody to share with.
public struct NoCloudAccount: Error {
    public init() {}
}

/// Keeps the records in memory, for tests. Each device has its own `MemoryRecords` on one `Store`.
public actor MemoryRecords: SharedRecords {
    public actor Store {
        fileprivate var records: [String: (payload: String, version: Int)] = [:]
        /// While set, every call fails as with no connection.
        fileprivate var isAway = false
        public init() {}

        public func setAway(_ away: Bool) { isAway = away }

        fileprivate func all() throws -> [String: (payload: String, version: Int)] {
            if isAway { throw URLError(.notConnectedToInternet) }
            return records
        }

        fileprivate func save(_ id: String, _ payload: String, over version: Int?) throws -> (payload: String, version: Int)? {
            if isAway { throw URLError(.notConnectedToInternet) }
            if let held = records[id], held.version != version { return held }
            records[id] = (payload, (version ?? 0) + 1)
            return nil
        }
    }

    private let store: Store
    private var seen: [String: Int] = [:]

    public init(_ store: Store) { self.store = store }

    public func changes() async throws -> [String] {
        let found = try await store.all().filter { seen[$0.key] != $0.value.version }
        for (id, record) in found { seen[id] = record.version }
        return found.values.map(\.payload)
    }

    public func save(_ payloads: [String: String]) async throws -> [String: String] {
        var refused: [String: String] = [:]
        for (id, payload) in payloads {
            if let held = try await store.save(id, payload, over: seen[id]) {
                seen[id] = held.version
                refused[id] = held.payload
            } else {
                seen[id] = (seen[id] ?? 0) + 1
            }
        }
        return refused
    }

    public func startOver() { seen = [:] }
}

/// The records in the user's private CloudKit database, in the zone the device state has (ADR 0122), so the push for the
/// state also tells of these. The record type must be deployed to production before a release.
public actor CloudKitRecords: SharedRecords {
    public struct Kind: Sendable {
        let recordType: String
        let prefix: String
        /// A record nothing has changed for this long is deleted. Nil keeps them.
        let keepFor: TimeInterval?

        /// The Outbox's jobs. The core drops a settled job's mark after 30 days.
        public static let crossPosts = Kind(recordType: "CrossPost", prefix: "crosspost.", keepFor: 90 * 24 * 60 * 60)
        /// The Reader's read marks, a record for each feed.
        public static let readMarks = Kind(recordType: "ReadMarks", prefix: "readmarks.", keepFor: nil)
    }

    private static let payloadField = "payload"
    /// CloudKit takes 400 in one request.
    private static let batch = 200

    private let database: CKDatabase
    private let zoneID = CKRecordZone.ID(
        zoneName: CloudKitStateBacking.zoneName, ownerName: CKCurrentUserDefaultName)
    private let kind: Kind
    private let prefix: String
    /// Each record as last read or saved. Its change tag is the version a save must match.
    private var records: [CKRecord.ID: CKRecord] = [:]
    private var token: CKServerChangeToken?

    /// - Parameter namespace: "" for the release app, "dev" for a debug build, as for the state.
    public init(_ kind: Kind, namespace: String, containerIdentifier: String = CloudKitStateBacking.containerIdentifier) {
        database = CKContainer(identifier: containerIdentifier).privateCloudDatabase
        self.kind = kind
        prefix = kind.prefix + (namespace.isEmpty ? "" : namespace + ".")
    }

    private func id(_ job: String) -> CKRecord.ID { CKRecord.ID(recordName: prefix + job, zoneID: zoneID) }

    public func changes() async throws -> [String] {
        var out: [String] = []
        var old: [CKRecord.ID] = []
        var more = true
        while more {
            let page: (modificationResultsByID: [CKRecord.ID: Result<CKDatabase.RecordZoneChange.Modification, any Error>],
                deletions: [CKDatabase.RecordZoneChange.Deletion], changeToken: CKServerChangeToken, moreComing: Bool)
            do {
                page = try await database.recordZoneChanges(inZoneWith: zoneID, since: token)
            } catch let error as CKError where error.code == .changeTokenExpired {
                token = nil
                continue
            } catch let error as CKError where error.code == .zoneNotFound || error.code == .userDeletedZone {
                // The first use of the zone, by this or by the state.
                _ = try await reach { try await self.database.save(CKRecordZone(zoneID: self.zoneID)) }
                (token, records) = (nil, [:])
                continue
            } catch {
                throw Self.reason(error)
            }
            for (id, result) in page.modificationResultsByID where id.recordName.hasPrefix(prefix) {
                let record = try result.get().record
                if let keepFor = kind.keepFor, let changed = record.modificationDate, changed.timeIntervalSinceNow < -keepFor {
                    old.append(id)
                    continue
                }
                records[id] = record
                if let payload = record[Self.payloadField] as? String { out.append(payload) }
            }
            for gone in page.deletions { records[gone.recordID] = nil }
            token = page.changeToken
            more = page.moreComing
        }
        if !old.isEmpty { _ = try? await database.modifyRecords(saving: [], deleting: old) }
        return out
    }

    public func save(_ payloads: [String: String]) async throws -> [String: String] {
        var refused: [String: String] = [:]
        var problem: (any Error)?
        let jobs = Array(payloads.keys)
        for start in stride(from: 0, to: jobs.count, by: Self.batch) {
            var ids: [CKRecord.ID: String] = [:]
            var saving: [CKRecord] = []
            for job in jobs[start..<min(start + Self.batch, jobs.count)] {
                let id = self.id(job)
                // A copy, so that a save that fails leaves the record as the server has it.
                let record = (records[id]?.copy() as? CKRecord) ?? CKRecord(recordType: kind.recordType, recordID: id)
                record[Self.payloadField] = payloads[job].map { $0 as CKRecordValue }
                ids[id] = job
                saving.append(record)
            }
            // Not atomic: one job another device changed does not hold the others back.
            let results = try await reach {
                try await self.database.modifyRecords(
                    saving: saving, deleting: [], savePolicy: .ifServerRecordUnchanged, atomically: false
                ).saveResults
            }
            for (id, job) in ids {
                do {
                    guard let result = results[id] else { throw CKError(.internalError) }
                    records[id] = try result.get()
                } catch let error as CKError where error.code == .serverRecordChanged {
                    guard let theirs = error.serverRecord, let held = theirs[Self.payloadField] as? String else {
                        problem = error
                        continue
                    }
                    records[id] = theirs
                    refused[job] = held
                } catch {
                    // One deleted since it was read is made again at the next try.
                    if (error as? CKError)?.code == .unknownItem { records[id] = nil }
                    problem = Self.reason(error)
                }
            }
        }
        if let problem { throw problem }
        return refused
    }

    public func startOver() { token = nil }

    private func reach<T>(_ call: () async throws -> T) async throws -> T {
        do { return try await call() } catch { throw Self.reason(error) }
    }

    private static func reason(_ error: any Error) -> any Error {
        (error as? CKError)?.code == .notAuthenticated ? NoCloudAccount() : error
    }
}
