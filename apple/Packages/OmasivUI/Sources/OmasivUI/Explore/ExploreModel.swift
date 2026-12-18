import Foundation
import Observation
import OmasivKit

/// The state of the Explore screen: the curated lists, and the feeds of the one opened.
@MainActor
@Observable
public final class ExploreModel {
    public private(set) var sources: [ExploreSource] = []
    public private(set) var opened: ExploreList?
    public private(set) var problem: String?
    public private(set) var loading = false

    private let dataDir: URL

    public init(dataDir: URL) {
        self.dataDir = dataDir
    }

    /// Loads the curated lists. Nothing is fetched.
    public func load() async {
        do {
            sources = try await Explore.sources()
            problem = nil
        } catch {
            problem = Self.describe(error)
        }
    }

    /// Opens a list. refresh forces a fetch; otherwise a copy from the last 24 hours is used.
    public func open(_ source: ExploreSource, refresh: Bool = false) async {
        loading = true
        defer { loading = false }
        do {
            opened = try await Explore.list(dataDir: dataDir, sourceID: source.id, refresh: refresh)
            problem = nil
        } catch {
            opened = nil
            problem = Self.describe(error)
        }
    }

    /// The lists grouped as the source gives them, in the order they first appear.
    public var groups: [(name: String, sources: [ExploreSource])] {
        var order: [String] = []
        var byGroup: [String: [ExploreSource]] = [:]
        for s in sources {
            if byGroup[s.group] == nil { order.append(s.group) }
            byGroup[s.group, default: []].append(s)
        }
        return order.map { (name: $0, sources: byGroup[$0] ?? []) }
    }

    static func describe(_ error: Error) -> String {
        if let e = error as? OmasivError {
            return e.message.isEmpty ? "Something went wrong (\(e.code))." : e.message
        }
        return error.localizedDescription
    }
}
