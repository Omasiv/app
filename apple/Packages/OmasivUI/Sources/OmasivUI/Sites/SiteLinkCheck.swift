import Foundation
import OmasivKit
import Observation

/// A site's links, and what this device found when it asked the other sites (ADR 0231). The results and the ignored links are
/// kept on this device. The other sites are asked only when the person starts a check.
@MainActor
@Observable
final class SiteLinkCheck {
    typealias Read = @Sendable (_ results: [LinkResult], _ ignored: [String]) async throws -> SiteLinks
    typealias Ask = @Sendable (_ addresses: [String]) async throws -> [LinkResult]

    struct Progress: Equatable {
        var done: Int
        let total: Int
    }

    private struct Kept: Codable {
        var results: [LinkResult] = []
        var ignored: [String] = []
    }

    /// How many addresses are asked at a time. A check can stop between parts, and what a part found is kept.
    static let part = 16

    private(set) var found: SiteLinks?
    private(set) var progress: Progress?
    private(set) var isStopping = false
    /// Why the check stopped.
    private(set) var problem: String?
    /// Why the site's links could not be read.
    private(set) var loadProblem: String?
    /// Goes up when what is known has changed, so that the page reads the links again.
    private(set) var changes = 0

    @ObservationIgnored private var results: [String: LinkResult] = [:]
    @ObservationIgnored private var ignored: Set<String> = []
    @ObservationIgnored private var isForgotten = false
    @ObservationIgnored private var isStarting = false
    private let file: URL
    private let read: Read
    private let ask: Ask
    private let isOnline: @Sendable () async -> Bool

    init(file: URL, read: @escaping Read, ask: @escaping Ask, isOnline: @escaping @Sendable () async -> Bool) {
        self.file = file
        self.read = read
        self.ask = ask
        self.isOnline = isOnline
        if let data = try? Data(contentsOf: file), let kept = try? JSONDecoder().decode(Kept.self, from: data) {
            results = Dictionary(kept.results.map { ($0.url, $0) }, uniquingKeysWith: { _, last in last })
            ignored = Set(kept.ignored)
        }
    }

    /// Reads the site's links from this device's copy.
    func load() async {
        do {
            found = try await read(Array(results.values), ignored.sorted())
            loadProblem = nil
        } catch {
            found = nil
            loadProblem = AppModel.describe(error)
        }
    }

    func start(again: Bool = false) {
        Task { await check(again: again) }
    }

    /// Asks the sites with no recent result, a part at a time. `again` asks all of them; a site keeps its last result until
    /// it has answered.
    func check(again: Bool = false) async {
        guard progress == nil, !isStarting else { return }
        isStarting = true
        defer { isStarting = false }
        problem = nil
        var all = found?.toCheck ?? []
        if again {
            do {
                // With no results, every link is one to check.
                all = try await read([], ignored.sorted()).toCheck
            } catch {
                problem = AppModel.describe(error)
                return
            }
        }
        guard !all.isEmpty else { return }
        isStopping = false
        progress = Progress(done: 0, total: all.count)
        defer {
            progress = nil
            isStopping = false
            changes += 1
        }
        for start in stride(from: 0, to: all.count, by: Self.part) {
            guard !isStopping, !isForgotten else { return }
            guard await askNow(Array(all[start..<min(start + Self.part, all.count)])) else { return }
            progress?.done = min(start + Self.part, all.count)
        }
    }

    func stop() { isStopping = progress != nil }

    /// Asks one site again.
    func recheck(_ address: String) async {
        problem = nil
        if await askNow([address]) { changes += 1 }
    }

    /// With no connection every link would look dead, so nothing is asked, and nothing that was found as it went is kept.
    private func askNow(_ addresses: [String]) async -> Bool {
        do {
            guard await isOnline() else { throw OmasivError(code: "offline", message: Self.offline) }
            let new = try await ask(addresses)
            guard await isOnline() else { throw OmasivError(code: "offline", message: Self.offline) }
            for result in new { results[result.url] = result }
            save()
            return true
        } catch {
            problem = AppModel.describe(error)
            return false
        }
    }

    static let offline = "Checking links needs a connection."

    func result(for address: String) -> LinkResult? { results[address] }

    func setIgnored(_ address: String, _ isIgnored: Bool) {
        if isIgnored { ignored.insert(address) } else { ignored.remove(address) }
        save()
        changes += 1
    }

    /// The site was removed from this device.
    func forget() {
        isForgotten = true
        try? FileManager.default.removeItem(at: file)
    }

    private func save() {
        guard !isForgotten else { return }
        // A link taken off the site is not asked again, so its result goes in time.
        let oldest = Date().addingTimeInterval(-30 * 24 * 3600)
        results = results.filter { (try? Date($0.value.checked, strategy: .iso8601)).map { $0 > oldest } ?? false }
        do {
            try FileManager.default.createDirectory(at: file.deletingLastPathComponent(), withIntermediateDirectories: true)
            let kept = Kept(results: results.values.sorted { $0.url < $1.url }, ignored: ignored.sorted())
            try JSONEncoder().encode(kept).write(to: file, options: .atomic)
        } catch {
            problem = AppModel.describe(error)
        }
    }
}
