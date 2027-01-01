import Foundation

/// What the widgets show, as the app last left it (ADR 0285). It has titles, dates and counts, and never a note's text.
/// A field added later must be optional, as a file from an older version does not have it.
public struct WidgetSummary: Codable, Equatable, Sendable {
    /// A colour in light and in dark, as 0xrrggbb.
    public struct Shade: Codable, Equatable, Sendable {
        public var light: UInt32
        public var dark: UInt32

        public init(light: UInt32, dark: UInt32) { (self.light, self.dark) = (light, dark) }
    }

    /// The app's colours.
    public struct Look: Codable, Equatable, Sendable {
        public var page: Shade
        public var text: Shade
        public var muted: Shade
        public var accent: Shade

        public init(page: Shade, text: Shade, muted: Shade, accent: Shade) {
            (self.page, self.text, self.muted, self.accent) = (page, text, muted, accent)
        }

        /// The app's default palette, until the app has left the user's.
        public static let standard = Look(
            page: Shade(light: 0xfaf7f0, dark: 0x000000), text: Shade(light: 0x1e1b26, dark: 0xf2f2f4),
            muted: Shade(light: 0x58546a, dark: 0xa8a8b0), accent: Shade(light: 0x5b54c8, dark: 0xa39cff))
    }

    /// A draft or a note, by the id that Spotlight and the Open shortcut use too.
    public struct Item: Codable, Equatable, Identifiable, Sendable {
        public var id: String
        public var title: String
        public var detail: String
        public var changed: Date?

        public init(id: String, title: String, detail: String, changed: Date?) {
            (self.id, self.title, self.detail, self.changed) = (id, title, detail, changed)
        }
    }

    /// A post of the Reader.
    public struct Post: Codable, Equatable, Identifiable, Sendable {
        public var id: String
        public var feed: String
        public var title: String
        /// The feed's name, or the writer's in a list of people.
        public var source: String
        public var published: Date?
        /// The name of its picture's file in `WidgetStore`.
        public var picture: String?

        public init(id: String, feed: String, title: String, source: String, published: Date?, picture: String? = nil) {
            (self.id, self.feed, self.title) = (id, feed, title)
            (self.source, self.published, self.picture) = (source, published, picture)
        }
    }

    /// Everything in the Reader, a folder or a feed.
    public struct List: Codable, Equatable, Identifiable, Sendable {
        /// The list with every feed's posts.
        public static let everything = "everything"

        public var id: String
        public var title: String
        /// Nil for people the user follows, whose posts are not counted.
        public var unread: Int?
        /// The newest ones.
        public var posts: [Post]

        public init(id: String, title: String, unread: Int?, posts: [Post]) {
            (self.id, self.title, self.unread, self.posts) = (id, title, unread, posts)
        }
    }

    /// False when the user turned the widgets off in Settings. There is nothing else in it then.
    public var isOn: Bool
    public var look: Look
    public var writing: [Item]
    public var lists: [List]

    public init(isOn: Bool = true, look: Look = .standard, writing: [Item] = [], lists: [List] = []) {
        (self.isOn, self.look, self.writing, self.lists) = (isOn, look, writing, lists)
    }
}

/// The folder where the app leaves the summary and its pictures.
public struct WidgetStore: Sendable {
    let folder: URL

    public init(folder: URL) { self.folder = folder }

    /// The one in the folder that the app and its extensions share. Nil when this build has no such folder.
    public static func shared(_ bundle: Bundle = .main) -> WidgetStore? {
        ShareInbox.group(bundle).map { WidgetStore(folder: $0.appendingPathComponent("widgets", isDirectory: true)) }
    }

    private var file: URL { folder.appendingPathComponent("summary.json") }
    private var pictures: URL { folder.appendingPathComponent("pictures", isDirectory: true) }

    /// Nil before the app has left one, and for one that this version can't read.
    public func read() -> WidgetSummary? {
        try? JSONDecoder().decode(WidgetSummary.self, from: Data(contentsOf: file))
    }

    public func write(_ summary: WidgetSummary) throws {
        try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
        // In one step, so that a widget never reads half a file.
        try JSONEncoder().encode(summary).write(to: file, options: .atomic)
    }

    public func picture(_ name: String) -> URL { pictures.appendingPathComponent(name) }

    public func has(picture name: String) -> Bool { FileManager.default.fileExists(atPath: picture(name).path) }

    public func write(_ data: Data, picture name: String) throws {
        try FileManager.default.createDirectory(at: pictures, withIntermediateDirectories: true)
        try data.write(to: picture(name), options: .atomic)
    }

    public func removePictures(except kept: Set<String>) {
        let names = (try? FileManager.default.contentsOfDirectory(atPath: pictures.path)) ?? []
        for name in names where !kept.contains(name) { try? FileManager.default.removeItem(at: picture(name)) }
    }
}
