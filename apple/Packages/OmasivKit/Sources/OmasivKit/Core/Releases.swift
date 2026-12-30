import Foundation
import OmasivCore

/// Looks for a newer release of the app (ADR 0272). Tests use one of their own.
public protocol ReleaseReader: Sendable {
    /// Asks GitHub for a newer direct download. Its version is empty when there is none.
    func releaseUpdate(current: String) async throws -> ReleaseUpdate
}

extension SiteClient: ReleaseReader {
    public nonisolated func releaseUpdate(current: String) async throws -> ReleaseUpdate {
        try await Task.detached {
            try CoreReply.value(ReleaseUpdate.self, from: BridgeReleaseUpdate(current))
        }.value
    }
}
