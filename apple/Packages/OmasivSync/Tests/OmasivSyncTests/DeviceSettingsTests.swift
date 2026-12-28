import Foundation
import Testing

@testable import OmasivSync

@Suite("Device settings")
struct DeviceSettingsTests {
    private let file = FileManager.default.temporaryDirectory
        .appendingPathComponent(UUID().uuidString, isDirectory: true).appendingPathComponent("device-settings.json")
    private var store: DeviceSettingsStore { DeviceSettingsStore(file: file) }

    @Test func aMissingFileReadsAsUnset() throws {
        #expect(try store.load() == DeviceSettings())
    }

    @Test func theSyncChoiceRoundTrips() throws {
        try store.save(DeviceSettings(iCloudSync: true))
        #expect(try store.load().iCloudSync == true)
        try store.save(DeviceSettings(iCloudSync: false))
        #expect(try store.load().iCloudSync == false)
    }

    @Test func changingOneSettingKeepsTheOthers() throws {
        try store.change { $0.theme = "dark" }
        try store.change { $0.palette = "slate" }
        try store.change { $0.iCloudSync = true }
        #expect(try store.load() == DeviceSettings(iCloudSync: true, theme: "dark", palette: "slate"))
    }

    @Test func anOldSettingsFileDecodes() throws {
        try FileManager.default.createDirectory(
            at: file.deletingLastPathComponent(), withIntermediateDirectories: true)
        try Data(#"{"iCloudSync":true}"#.utf8).write(to: file)
        #expect(try store.load() == DeviceSettings(iCloudSync: true))
    }

    @Test func theCaptureKeyRoundTrips() throws {
        let key = CaptureKey(code: 45, modifiers: 4096, label: "N")
        try store.change { $0.captureKey = key }
        #expect(try store.load().captureKey == key)
    }
}
