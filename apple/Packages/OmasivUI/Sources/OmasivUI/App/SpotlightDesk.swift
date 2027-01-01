import CoreSpotlight
import Foundation
import Observation
import OSLog
import OmasivKit
import OmasivSync
import SwiftUI

/// The system's search.
@MainActor
public protocol SpotlightIndex: AnyObject {
    /// The system lost what it had, and asks for all of it.
    var onLoss: () -> Void { get set }
    /// Adds the items, each in place of the one with its id.
    func add(_ items: [SystemItem]) async throws
    func remove(_ ids: [String]) async throws
    func removeAll() async throws
}

/// Keeps the system's search in step with what the user wrote, while they want that (ADR 0284).
@MainActor
@Observable
final class SpotlightDesk {
    private(set) var isOn: Bool
    /// Why the search may still show what it should not.
    private(set) var problem: String?
    /// Reads what there is now. Nil when that can't be told.
    @ObservationIgnored var read: () async -> SystemItems? = { nil }
    @ObservationIgnored private let index: (any SpotlightIndex)?
    @ObservationIgnored private let settings: DeviceSettingsStore
    /// A digest of each item the index has, by its id. There is none when the index is empty or not known.
    @ObservationIgnored private let file: URL
    @ObservationIgnored private var timer: Task<Void, Never>?
    @ObservationIgnored private var running: Task<Void, Never>?
    @ObservationIgnored private var isDue = false
    private static let log = Logger(subsystem: "app.omasiv", category: "spotlight")
    private static let batch = 200

    init(index: (any SpotlightIndex)?, folder: URL) {
        self.index = index
        settings = DeviceSettingsStore(file: folder.appendingPathComponent("device-settings.json"))
        file = folder.appendingPathComponent("spotlight.json")
        isOn = (try? settings.load())?.hidesFromSpotlight != true
        index?.onLoss = { [weak self] in
            self?.forget()
            self?.changed(after: .zero)
        }
    }

    func set(_ on: Bool) {
        do {
            try settings.change { $0.hidesFromSpotlight = on ? nil : true }
        } catch {
            problem = "This could not be changed: \(AppModel.describe(error))"
            return
        }
        isOn = on
        problem = nil
        changed(after: .zero)
    }

    /// Something may have changed. Sent once nothing has for a moment, as a post is saved while it is typed.
    func changed(after pause: Duration = .seconds(5)) {
        guard index != nil else { return }
        isDue = true
        timer?.cancel()
        timer = Task { [weak self] in
            try? await Task.sleep(for: pause)
            if !Task.isCancelled { await self?.finish() }
        }
    }

    /// Sends now what waits to be sent.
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
        guard let index else { return }
        do {
            guard isOn else {
                // Also without a record: the last try may have failed half way.
                try await index.removeAll()
                forget()
                problem = nil
                return
            }
            guard let found = await read(), isOn else { return }
            var sent: [String: String]
            if let kept = record() {
                sent = kept
            } else {
                try await index.removeAll()
                sent = [:]
            }
            let now = Dictionary(found.items.map { ($0.id, $0.digest) }) { first, _ in first }
            let gone = sent.keys.filter { id in now[id] == nil && !found.unread.contains { id.hasPrefix($0) } }
            if !gone.isEmpty {
                try await index.remove(gone)
                for id in gone { sent[id] = nil }
                try keep(sent)
            }
            let new = found.items.filter { sent[$0.id] != now[$0.id] }
            for start in stride(from: 0, to: new.count, by: Self.batch) {
                // Turned off meanwhile: the next round removes what was sent.
                guard isOn else { return }
                let some = new[start..<min(start + Self.batch, new.count)]
                try await index.add(Array(some))
                for item in some { sent[item.id] = now[item.id] }
                try keep(sent)
            }
            if new.isEmpty, gone.isEmpty { try keep(sent) }
        } catch {
            Self.log.error("the index was not updated: \(error.localizedDescription, privacy: .public)")
            if !isOn {
                problem = "Spotlight may still show your writing: \(AppModel.describe(error)) Turn this on and off to try again."
            }
        }
    }

    // MARK: The record

    private func record() -> [String: String]? {
        try? JSONDecoder().decode([String: String].self, from: Data(contentsOf: file))
    }

    private func keep(_ sent: [String: String]) throws {
        try FileManager.default.createDirectory(at: file.deletingLastPathComponent(), withIntermediateDirectories: true)
        try JSONEncoder().encode(sent).write(to: file, options: .atomic)
    }

    private func forget() { try? FileManager.default.removeItem(at: file) }
}

extension View {
    /// Tells the desks of Spotlight and of the widgets of every change that the app knows of.
    func keepsSystemInStep(_ model: AppModel) -> some View { modifier(KeepsSystemInStep(model: model)) }
}

private struct KeepsSystemInStep: ViewModifier {
    let model: AppModel

    /// What changes with the Library and the sites.
    private struct Seen: Equatable {
        let isLoaded: Bool
        let saved: Int
        let maps: [MapSummary]?
        let sites: [Site]
        let contents: [UUID: Int]
    }

    func body(content: Content) -> some View {
        content
            .onChange(
                of: Seen(
                    isLoaded: model.loaded, saved: model.savedRevision, maps: model.maps, sites: model.sites,
                    contents: model.siteContents), initial: true
            ) { _, now in
                if now.isLoaded { changed() }
            }
            // Only the widgets show these.
            .onChange(of: model.reader.feeds) { model.widgets.changed() }
            .onChange(of: model.appearance.theme) { model.widgets.changed() }
            .onChange(of: model.appearance.swatches) { model.widgets.changed() }
            .onReceive(
                NotificationCenter.default.publisher(for: SiteClient.draftsChangedNotification).receive(on: RunLoop.main)
            ) { _ in
                changed()
            }
    }

    private func changed() {
        model.spotlight.changed()
        model.widgets.changed()
    }
}

/// Spotlight itself.
@MainActor
public final class SystemSpotlight: NSObject, SpotlightIndex {
    private let index = CSSearchableIndex.default()
    public var onLoss: () -> Void = {}

    /// Nil where the device has no such search.
    public static func make() -> SystemSpotlight? { CSSearchableIndex.isIndexingAvailable() ? SystemSpotlight() : nil }

    private override init() {
        super.init()
        index.indexDelegate = self
    }

    public func add(_ items: [SystemItem]) async throws { try await index.indexSearchableItems(items.map(Self.item)) }
    public func remove(_ ids: [String]) async throws { try await index.deleteSearchableItems(withIdentifiers: ids) }
    public func removeAll() async throws { try await index.deleteAllSearchableItems() }

    static func item(_ one: SystemItem) -> CSSearchableItem {
        let about = CSSearchableItemAttributeSet(contentType: .text)
        about.title = one.title
        // Without it an item is taken and never shown, since iOS 17.
        about.displayName = one.title
        about.contentDescription = one.detail
        about.keywords = one.keywords
        about.textContent = one.text.isEmpty ? nil : one.text
        about.contentModificationDate = one.changed
        let item = CSSearchableItem(uniqueIdentifier: one.id, domainIdentifier: nil, attributeSet: about)
        // The app takes away what is gone. The system would after a month.
        item.expirationDate = .distantFuture
        return item
    }

    /// The item that a tap in Spotlight is for.
    public static func item(of activity: NSUserActivity) -> String? {
        activity.userInfo?[CSSearchableItemActivityIdentifier] as? String
    }
}

extension SystemSpotlight: CSSearchableIndexDelegate {
    public nonisolated func searchableIndex(
        _ searchableIndex: CSSearchableIndex, reindexAllSearchableItemsWithAcknowledgementHandler done: @escaping () -> Void
    ) {
        Task { @MainActor in onLoss() }
        done()
    }

    public nonisolated func searchableIndex(
        _ searchableIndex: CSSearchableIndex, reindexSearchableItemsWithIdentifiers identifiers: [String],
        acknowledgementHandler done: @escaping () -> Void
    ) {
        Task { @MainActor in onLoss() }
        done()
    }
}
