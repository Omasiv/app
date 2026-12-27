import OmasivKit

/// The words of an activity row (ADR 0123): what happened, to which site, and the whole error when it failed.
struct ActivityRowText: Equatable {
    let title: String
    let siteName: String
    let error: String?

    init(_ row: ActivityGroups.Row) {
        switch row {
        case .run(let name, let count, let newest):
            title =
                newest.action == .crossPost
                ? "Posted \(count) posts to \(OutboxText.service(newest.dest ?? ""))"
                : "\(newest.action == .sync ? "Synced" : "Fetched") \(count) times"
            siteName = name
            error = nil
        case .event(let event):
            title = event.ok ? Self.success(event) : Self.failure(event.action)
            siteName = event.siteName
            error = event.ok ? nil : event.message
        }
    }

    private static func success(_ event: ActivityEvent) -> String {
        switch event.action {
        case .add: "Added"
        case .remove: "Removed from this device"
        case .fetch: "Fetched"
        case .sync: "Synced"
        case .crossPost: "Posted “\(event.message)” to \(OutboxText.service(event.dest ?? ""))"
        case nil: event.message
        }
    }

    private static func failure(_ action: ActivityAction?) -> String {
        switch action {
        case .add: "Could not add"
        case .remove: "Could not remove"
        case .fetch: "Fetch failed"
        case .crossPost: "Could not post"
        case .sync, nil: "Sync failed"
        }
    }
}
