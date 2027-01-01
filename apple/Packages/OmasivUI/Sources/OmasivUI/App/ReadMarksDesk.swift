import Foundation
import OSLog
import OmasivKit
import OmasivSync

/// Shares the Reader's read marks with the user's other devices (ADR 0286). Every mark is on this device first, and the core
/// merges them, so a sync that fails loses nothing: the next one sends what is missing.
@MainActor
final class ReadMarksDesk {
    /// Whether the user has iCloud sync on.
    var isOn: () -> Bool = { false }
    /// Marks of another device came.
    var onArrival: () async -> Void = {}
    private let keeper: any ReaderKeeper
    private let records: (any SharedRecords)?
    /// What iCloud holds, by feed, as this device last read or saved it.
    private var known: [String: ReaderMarks] = [:]
    private var timer: Task<Void, Never>?
    private var running: Task<Void, Never>?
    private var isDue = false
    private static let log = Logger(subsystem: "app.omasiv", category: "read-marks")
    /// How often a save is tried while other devices save the same feeds.
    private static let tries = 4

    init(keeper: any ReaderKeeper, records: (any SharedRecords)?) {
        self.keeper = keeper
        self.records = records
    }

    /// Syncs once nothing has changed for a moment, as several posts are often read in a row.
    func changed(after pause: Duration = .seconds(3)) {
        guard records != nil else { return }
        isDue = true
        timer?.cancel()
        timer = Task { [weak self] in
            try? await Task.sleep(for: pause)
            if !Task.isCancelled { await self?.finish() }
        }
    }

    func sync() async {
        guard records != nil else { return }
        isDue = true
        await finish()
    }

    /// Syncs now if something waits for it.
    func finish() async {
        if let running { return await running.value }
        guard isDue else { return }
        let run = Task {
            while isDue {
                isDue = false
                await exchange()
            }
        }
        running = run
        await run.value
        running = nil
    }

    private func exchange() async {
        guard let records, isOn() else { return }
        var hasArrived = false
        do {
            for _ in 0..<Self.tries {
                try take(await records.changes())
                let merged = try await keeper.mergeMarks(Array(known.values))
                if merged.changed { hasArrived = true }
                // The user can have turned sync off meanwhile.
                guard !merged.send.isEmpty, isOn() else { break }
                var payloads: [String: String] = [:]
                for marks in merged.send {
                    payloads[marks.sourceId] = String(decoding: try JSONEncoder().encode(marks), as: UTF8.self)
                }
                let refused = try await records.save(payloads)
                for marks in merged.send where refused[marks.sourceId] == nil { known[marks.sourceId] = marks }
                // Another device saved these first. They are merged and sent again.
                try take(Array(refused.values))
                if refused.isEmpty { break }
            }
        } catch is NoCloudAccount {
            // The marks stay on this device.
        } catch {
            await records.startOver()
            Self.log.error("read marks were not synced: \(error.localizedDescription, privacy: .public)")
        }
        if hasArrived { await onArrival() }
    }

    private func take(_ payloads: [String]) throws {
        for payload in payloads {
            let marks = try JSONDecoder().decode(ReaderMarks.self, from: Data(payload.utf8))
            known[marks.sourceId] = marks
        }
    }
}
