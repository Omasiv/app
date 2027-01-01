import Foundation

/// The settings of this device. They are kept in the data folder and never synced (ADR 0110).
public struct DeviceSettings: Codable, Equatable, Sendable {
    /// Whether this device syncs its sites and accounts through iCloud. Nil until the device has decided: an existing
    /// device is set to on when this setting is first read, and a new device stays unset, which means off.
    public var iCloudSync: Bool?
    /// Light, dark or the system's, and the palette (ADR 0127). Nil until the user chooses. They are kept as text, so that
    /// a choice this build does not know stays in the file.
    public var theme: String?
    public var palette: String?
    /// How the text the user reads is set (ADR 0134), kept in the same way. The size is in steps from the system's.
    public var readingSize: Int?
    public var readingFont: String?
    public var readingSpacing: String?
    public var readingWidth: String?
    /// The pins an earlier build kept here (ADR 0244). They move to the synced list and this is cleared (ADR 0245).
    public var collectionPins: [CollectionPin]?
    /// What each map leaves out on this device, by the map's id (ADR 0252).
    public var mapFilters: [String: MapFilter]?
    /// The small map in a map's corner is turned off. Nil shows it.
    public var hidesMinimap: Bool?
    /// The Bluesky account that answers posts in the Reader, when there are several (ADR 0254).
    public var answersAs: String?
    /// What My Posts is narrowed to (ADR 0255). Nil shows every post.
    public var myPosts: MyPostsFilter?
    /// The kinds of notification the user turned off (ADR 0259). Nil has them all on.
    public var notificationsOff: Set<String>?
    /// The key that opens the capture window on this Mac (ADR 0261). Nil until the user records one.
    public var captureKey: CaptureKey?
    /// The last version whose What's New this device showed, or that it was first installed with (ADR 0272).
    public var versionSeen: String?
    /// The user turned the check for updates off. Nil has it on.
    public var skipsUpdateCheck: Bool?
    /// The last check, and what it found.
    public var updateCheck: UpdateCheck?
    /// The version whose note the user dismissed.
    public var updateDismissed: String?
    /// Where the accent comes from, and the colour the user picked, as "#rrggbb" (ADR 0274). The colour stays while
    /// another accent is chosen.
    public var accent: String?
    public var accentColour: String?
    /// The user keeps their writing out of the system's search (ADR 0284). Nil shows it there.
    public var hidesFromSpotlight: Bool?
    /// The user keeps their writing and feeds out of the widgets (ADR 0285). Nil shows them there.
    public var hidesFromWidgets: Bool?

    public init(
        iCloudSync: Bool? = nil, theme: String? = nil, palette: String? = nil, readingSize: Int? = nil,
        readingFont: String? = nil, readingSpacing: String? = nil, readingWidth: String? = nil,
        collectionPins: [CollectionPin]? = nil, mapFilters: [String: MapFilter]? = nil, hidesMinimap: Bool? = nil,
        answersAs: String? = nil, myPosts: MyPostsFilter? = nil, notificationsOff: Set<String>? = nil,
        captureKey: CaptureKey? = nil
    ) {
        self.iCloudSync = iCloudSync
        self.theme = theme
        self.palette = palette
        self.readingSize = readingSize
        self.readingFont = readingFont
        self.readingSpacing = readingSpacing
        self.readingWidth = readingWidth
        self.collectionPins = collectionPins
        self.mapFilters = mapFilters
        self.hidesMinimap = hidesMinimap
        self.answersAs = answersAs
        self.myPosts = myPosts
        self.notificationsOff = notificationsOff
        self.captureKey = captureKey
    }
}

/// A check for a newer direct download, and what it found, so that the note is there at the next start too (ADR 0272).
public struct UpdateCheck: Codable, Equatable, Sendable {
    /// The app's version when it asked. Another version asks again.
    public var by: String
    public var at: Date
    /// Empty when there was nothing newer, as the two addresses are.
    public var version: String
    public var download: String
    public var page: String

    public init(by: String, at: Date, version: String = "", download: String = "", page: String = "") {
        self.by = by
        self.at = at
        self.version = version
        self.download = download
        self.page = page
    }
}

/// A key that works in every app (ADR 0261).
public struct CaptureKey: Codable, Hashable, Sendable {
    /// The key's place on the keyboard, as the system numbers it.
    public var code: UInt32
    /// The keys held with it, as the system's hotkey call takes them.
    public var modifiers: UInt32
    /// What was on the key when it was recorded, as a keyboard's layout decides it.
    public var label: String

    public init(code: UInt32, modifiers: UInt32, label: String) {
        self.code = code
        self.modifiers = modifiers
        self.label = label
    }
}

/// What a map leaves out when it is shown. Kinds are kept as text, so that one this build does not know stays.
public struct MapFilter: Codable, Equatable, Sendable {
    public var hiddenItems: Set<String>
    public var hiddenLines: Set<String>
    /// Items without a line are left out.
    public var hidesAlone: Bool

    public init(hiddenItems: Set<String> = [], hiddenLines: Set<String> = [], hidesAlone: Bool = false) {
        self.hiddenItems = hiddenItems
        self.hiddenLines = hiddenLines
        self.hidesAlone = hidesAlone
    }

    public var isEmpty: Bool { hiddenItems.isEmpty && hiddenLines.isEmpty && !hidesAlone }
}

/// A collection that is pinned. The label and the icon are as last read, so that it shows without reading its site.
public struct CollectionPin: Codable, Hashable, Sendable {
    public var siteID: UUID
    public var collection: String
    public var label: String
    public var icon: String

    public init(siteID: UUID, collection: String, label: String, icon: String) {
        self.siteID = siteID
        self.collection = collection
        self.label = label
        self.icon = icon
    }
}

/// What My Posts is narrowed to (ADR 0255).
public struct MyPostsFilter: Codable, Equatable, Sendable {
    /// The service accounts by their ids. None is all of them.
    public var accounts: [UUID]
    /// "omasiv", "elsewhere", or "" for both.
    public var from: String
    /// Only the posts of this site's entries.
    public var site: UUID?

    public init(accounts: [UUID] = [], from: String = "", site: UUID? = nil) {
        self.accounts = accounts
        self.from = from
        self.site = site
    }
}

/// Reads and writes the device settings file.
public struct DeviceSettingsStore: Sendable {
    public let file: URL

    public init(file: URL) {
        self.file = file
    }

    /// The saved settings, or none set when there is no file yet.
    public func load() throws -> DeviceSettings {
        guard FileManager.default.fileExists(atPath: file.path) else { return DeviceSettings() }
        return try JSONDecoder().decode(DeviceSettings.self, from: Data(contentsOf: file))
    }

    /// Changes some settings and keeps the rest. A file that cannot be read is replaced.
    public func change(_ edit: (inout DeviceSettings) -> Void) throws {
        var settings = (try? load()) ?? DeviceSettings()
        edit(&settings)
        try save(settings)
    }

    /// Writes the settings, replacing the file atomically.
    public func save(_ settings: DeviceSettings) throws {
        try FileManager.default.createDirectory(at: file.deletingLastPathComponent(), withIntermediateDirectories: true)
        try JSONEncoder().encode(settings).write(to: file, options: .atomic)
    }
}
