import Foundation
import OmasivCore

/// Reader Explore (ADR 0091): curated lists and the Standard.site directory. Calls run off the caller's thread, since a
/// list may be fetched from the network.
public enum Explore {
    /// The curated lists. Nothing is fetched.
    public static func sources() async throws -> [ExploreSource] {
        try await Task.detached { try CoreReply.value([ExploreSource].self, from: BridgeExploreSources()) }.value
    }

    /// One list's feeds. refresh forces a fetch; otherwise a copy from the last 24 hours is used.
    public static func list(dataDir: URL, sourceID: String, refresh: Bool) async throws -> ExploreList {
        let path = dataDir.path
        return try await Task.detached {
            try CoreReply.value(ExploreList.self, from: BridgeExploreList(path, sourceID, refresh))
        }.value
    }
}
