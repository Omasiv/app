import Foundation

/// The settings of this device. They are kept in the data folder and never synced (ADR 0110).
public struct DeviceSettings: Codable, Equatable, Sendable {
    /// Whether this device syncs its sites and accounts through iCloud. Nil until the device has decided: an existing
    /// device is set to on when this setting is first read, and a new device stays unset, which means off.
    public var iCloudSync: Bool?

    public init(iCloudSync: Bool? = nil) {
        self.iCloudSync = iCloudSync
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

    /// Writes the settings, replacing the file atomically.
    public func save(_ settings: DeviceSettings) throws {
        try FileManager.default.createDirectory(at: file.deletingLastPathComponent(), withIntermediateDirectories: true)
        try JSONEncoder().encode(settings).write(to: file, options: .atomic)
    }
}
