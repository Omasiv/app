import Foundation
import Testing

@testable import OmasivSync

@Suite("Device settings")
struct DeviceSettingsTests {
    private func tempFile() -> URL {
        FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true)
            .appendingPathComponent("device-settings.json")
    }

    @Test func aMissingFileReadsAsUnset() throws {
        let store = DeviceSettingsStore(file: tempFile())
        #expect(try store.load().iCloudSync == nil)
    }

    @Test func theSyncChoiceRoundTrips() throws {
        let store = DeviceSettingsStore(file: tempFile())
        try store.save(DeviceSettings(iCloudSync: true))
        #expect(try store.load().iCloudSync == true)
        try store.save(DeviceSettings(iCloudSync: false))
        #expect(try store.load().iCloudSync == false)
    }
}
