import CryptoKit
import Foundation
import OSLog
import Observation
import OmasivInbox
import OmasivSync

/// The system's widgets.
@MainActor
public protocol WidgetCentre: AnyObject {
    /// The lists that the placed Reader widgets show, by their ids. Nil when the system can't tell.
    func placedLists() async -> Set<String>?
    /// Draws every widget again.
    func reload()
}

/// Keeps what the widgets read in step with the app, and the feeds they show up to date (ADR 0285).
@MainActor
@Observable
final class WidgetDesk {
    private(set) var isOn: Bool
    private(set) var problem: String?
    /// Reads what there is now, with more of the lists that widgets show. A post's picture is its web address here. Nil when
    /// that can't be told.
    @ObservationIgnored var read: (_ placed: Set<String>, _ old: WidgetSummary?) async -> WidgetSummary? = { _, _ in nil }
    @ObservationIgnored var colours: () -> WidgetSummary.Look = { .standard }
    /// Asks the feeds of some lists for new posts, and those that need an account only with `signsIn`. False without a network.
    @ObservationIgnored var refresh: (_ placed: Set<String>, _ signsIn: Bool) async -> Bool = { _, _ in false }
    /// A small picture from the web, as a file's data.
    @ObservationIgnored var picture: @Sendable (URL) async -> Data? = { _ in nil }
    @ObservationIgnored private let centre: (any WidgetCentre)?
    @ObservationIgnored private let store: WidgetStore?
    @ObservationIgnored private let settings: DeviceSettingsStore
    @ObservationIgnored private var placed: Set<String> = []
    /// When the feeds were asked last.
    @ObservationIgnored private var asked: Date?
    /// The pictures that were asked for since then, so that one that is gone is not asked for at every change.
    @ObservationIgnored private var tried: Set<String> = []
    @ObservationIgnored private var timer: Task<Void, Never>?
    @ObservationIgnored private var running: Task<Void, Never>?
    @ObservationIgnored private var isDue = false
    #if os(macOS)
        @ObservationIgnored private var looking: Task<Void, Never>?
    #endif
    private static let log = Logger(subsystem: "app.omasiv", category: "widgets")
    /// How often the feeds of the widgets are asked.
    static let feedsEvery: TimeInterval = 30 * 60
    /// The system can start the app a little early.
    private static let early: TimeInterval = 60
    /// What the pictures of one update may take.
    private static let picturesTake = Duration.seconds(8)

    init(centre: (any WidgetCentre)?, store: WidgetStore?, settings file: URL) {
        self.centre = centre
        self.store = store
        settings = DeviceSettingsStore(file: file)
        isOn = (try? settings.load())?.hidesFromWidgets != true
    }

    func set(_ on: Bool) {
        do {
            try settings.change { $0.hidesFromWidgets = on ? nil : true }
        } catch {
            problem = "This could not be changed: \(AppModel.describe(error))"
            return
        }
        isOn = on
        problem = nil
        changed(after: .zero)
    }

    /// Something may have changed. Written once nothing has for a moment, as a post is saved while it is typed.
    func changed(after pause: Duration = .seconds(5)) {
        guard centre != nil, store != nil else { return }
        isDue = true
        timer?.cancel()
        timer = Task { [weak self] in
            try? await Task.sleep(for: pause)
            if !Task.isCancelled { await self?.finish() }
        }
    }

    /// Writes now what waits to be written.
    func finish() async {
        if let running { return await running.value }
        guard isDue else { return }
        let run = Task {
            while isDue {
                isDue = false
                await update()
            }
        }
        running = run
        await run.value
        running = nil
    }

    private func update() async {
        guard let centre, let store else { return }
        let old = store.read()
        guard isOn else { return write(WidgetSummary(isOn: false, look: colours()), over: old) }
        placed = await centre.placedLists() ?? placed
        // What can't be read now stays as it is. Turned off meanwhile, the next round empties it.
        guard let found = await read(placed, old), isOn else { return }
        let new = await withPictures(found, in: store)
        if isOn { write(new, over: old) }
    }

    private func write(_ new: WidgetSummary, over old: WidgetSummary?) {
        guard let centre, let store else { return }
        do {
            if new != old {
                try store.write(new)
                centre.reload()
            }
            store.removePictures(except: Set(new.lists.flatMap(\.posts).compactMap(\.picture)))
            problem = nil
        } catch {
            Self.log.error("the widgets were not updated: \(error.localizedDescription, privacy: .public)")
            if !isOn { problem = "Widgets may still show your writing: \(AppModel.describe(error)) Turn this on and off to try again." }
        }
    }

    // MARK: Pictures

    /// The summary with the names of the pictures' files. One that is not there and doesn't come is left out.
    private func withPictures(_ summary: WidgetSummary, in store: WidgetStore) async -> WidgetSummary {
        let wanted = Set(summary.lists.flatMap(\.posts).compactMap(\.picture))
        let missing = wanted.filter { !store.has(picture: Self.name($0)) && !tried.contains($0) }
        tried.formUnion(missing)
        let limit = Self.picturesTake
        await withTaskGroup(of: (String, Data?)?.self) { [picture] group in
            guard !missing.isEmpty else { return }
            for address in missing {
                group.addTask { (address, await URL(string: address).asyncFlatMap(picture)) }
            }
            group.addTask {
                try? await Task.sleep(for: limit)
                return nil
            }
            var waiting = missing.count
            while waiting > 0, let next = await group.next(), let (address, data) = next {
                waiting -= 1
                if let data { try? store.write(data, picture: Self.name(address)) }
            }
            group.cancelAll()
        }
        var summary = summary
        for list in summary.lists.indices {
            for post in summary.lists[list].posts.indices {
                let name = summary.lists[list].posts[post].picture.map(Self.name)
                summary.lists[list].posts[post].picture = name.flatMap { store.has(picture: $0) ? $0 : nil }
            }
        }
        return summary
    }

    nonisolated static func name(_ address: String) -> String {
        SHA256.hash(data: Data(address.utf8)).map { String(format: "%02x", $0) }.joined() + ".jpg"
    }

    // MARK: Feeds

    /// Asks the feeds of the placed widgets for new posts, when it is time, and writes what came.
    /// - Parameter limit: how long to wait for them. What takes longer shows the next time.
    func look(signsIn: Bool, upTo limit: Duration = .seconds(60), now: Date = Date()) async {
        guard isOn, let centre, store != nil else { return }
        placed = await centre.placedLists() ?? placed
        guard !placed.isEmpty else { return }
        if let asked, now.timeIntervalSince(asked) < Self.feedsEvery - Self.early { return }
        let before = asked
        // Set before the wait, so that two looks don't ask for the same.
        asked = now
        tried = []
        let (ends, end) = AsyncStream<Void>.makeStream()
        Task { [refresh, placed] in
            if await !refresh(placed, signsIn), asked == now { asked = before }
            end.finish()
        }
        let stop = Task {
            try? await Task.sleep(for: limit)
            end.finish()
        }
        for await _ in ends {}
        stop.cancel()
        changed(after: .zero)
        await finish()
    }

    /// When the phone should next be started for the feeds. Nil when no widget shows any.
    func nextTurn(now: Date = Date()) -> Date? {
        guard isOn, !placed.isEmpty else { return nil }
        return max((asked ?? now).addingTimeInterval(Self.feedsEvery), now)
    }

    #if os(macOS)
        /// Looks while the app is open, also with its window closed.
        func startLooking() {
            guard centre != nil, looking == nil else { return }
            looking = Task { [weak self] in
                while !Task.isCancelled, self != nil {
                    await self?.look(signsIn: false)
                    try? await Task.sleep(for: .seconds(Self.feedsEvery))
                }
            }
        }
    #endif
}

extension Optional where Wrapped: Sendable {
    fileprivate func asyncFlatMap<T: Sendable>(_ change: @Sendable (Wrapped) async -> T?) async -> T? {
        guard let self else { return nil }
        return await change(self)
    }
}
