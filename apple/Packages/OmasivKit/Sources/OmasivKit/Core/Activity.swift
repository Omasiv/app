import Foundation

/// What a logged operation was. A clone and a fetch are both sync (ADR 0104).
public enum ActivityKind: String, Codable, CaseIterable, Sendable {
    case save
    case publish
    case sync
}

/// What a logged sync did to its site (ADR 0123).
public enum ActivityAction: String, Codable, CaseIterable, Sendable {
    case add
    case remove
    case fetch
    /// A site fetched, and its drafts sent (ADR 0220).
    case sync
}

/// One save, publish or sync the shell made on this device, successful or not (ADR 0104).
public struct ActivityEvent: Codable, Identifiable, Equatable, Sendable {
    public let id: UUID
    public var at: Date
    public var kind: ActivityKind
    public var siteID: UUID
    public var siteName: String
    public var ok: Bool
    /// What happened, in words the list shows: "Added blog", or the error's text when ok is false.
    public var message: String
    /// What the sync did. Nil for an event logged before actions were, or with an action this version does not know.
    public var action: ActivityAction?

    public init(
        id: UUID = UUID(), at: Date = Date(), kind: ActivityKind, siteID: UUID, siteName: String, ok: Bool,
        message: String, action: ActivityAction? = nil
    ) {
        self.id = id
        self.at = at
        self.kind = kind
        self.siteID = siteID
        self.siteName = siteName
        self.ok = ok
        self.message = message
        self.action = action
    }

    /// An unknown action loads as none, so one event from a newer version does not lose the whole log.
    public init(from decoder: any Decoder) throws {
        let values = try decoder.container(keyedBy: CodingKeys.self)
        id = try values.decode(UUID.self, forKey: .id)
        at = try values.decode(Date.self, forKey: .at)
        kind = try values.decode(ActivityKind.self, forKey: .kind)
        siteID = try values.decode(UUID.self, forKey: .siteID)
        siteName = try values.decode(String.self, forKey: .siteName)
        ok = try values.decode(Bool.self, forKey: .ok)
        message = try values.decode(String.self, forKey: .message)
        action = try values.decodeIfPresent(String.self, forKey: .action).flatMap(ActivityAction.init(rawValue:))
    }
}

/// The device's activity log in one JSON file. It keeps the newest `limit` events, oldest first (ADR 0104).
public struct ActivityLog: Sendable {
    public static let limit = 1000

    public let file: URL

    public init(file: URL) {
        self.file = file
    }

    /// The events in the file, or none when there is no file yet.
    public func load() throws -> [ActivityEvent] {
        guard FileManager.default.fileExists(atPath: file.path) else { return [] }
        return try JSONDecoder().decode([ActivityEvent].self, from: Data(contentsOf: file))
    }

    /// Adds an event, drops the oldest events past the limit, and writes the file. It returns the events kept.
    @discardableResult
    public func append(_ event: ActivityEvent) throws -> [ActivityEvent] {
        var events = try load()
        events.append(event)
        if events.count > Self.limit {
            events.removeFirst(events.count - Self.limit)
        }
        try FileManager.default.createDirectory(at: file.deletingLastPathComponent(), withIntermediateDirectories: true)
        try JSONEncoder().encode(events).write(to: file, options: .atomic)
        return events
    }
}
