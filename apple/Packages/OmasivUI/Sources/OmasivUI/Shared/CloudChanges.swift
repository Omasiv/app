import Foundation

/// Carries the silent pushes CloudKit sends when the device state changes (ADR 0122). The app delegate calls `received()`
/// and the app sets `handler` to refresh its model. A push that arrives before the handler is set is dropped: the model
/// merges with CloudKit when it loads anyway.
@MainActor
public enum CloudChanges {
    public static var handler: (@MainActor () async -> Void)?

    public static func received() {
        Task { await handler?() }
    }
}
