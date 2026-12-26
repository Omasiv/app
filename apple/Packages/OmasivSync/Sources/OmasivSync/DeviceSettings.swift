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

    public init(
        iCloudSync: Bool? = nil, theme: String? = nil, palette: String? = nil, readingSize: Int? = nil,
        readingFont: String? = nil, readingSpacing: String? = nil, readingWidth: String? = nil,
        collectionPins: [CollectionPin]? = nil
    ) {
        self.iCloudSync = iCloudSync
        self.theme = theme
        self.palette = palette
        self.readingSize = readingSize
        self.readingFont = readingFont
        self.readingSpacing = readingSpacing
        self.readingWidth = readingWidth
        self.collectionPins = collectionPins
    }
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
