import Foundation
import OmasivKit
import OmasivSync
import Testing

@testable import OmasivUI

@Suite("Theme and palette")
@MainActor
struct AppearanceTests {
    private let dir = FileManager.default.temporaryDirectory
        .appendingPathComponent(UUID().uuidString, isDirectory: true)
    private var file: URL { dir.appendingPathComponent("shell/device-settings.json") }
    private var settings: DeviceSettingsStore { DeviceSettingsStore(file: file) }

    private func makeModel(_ appearance: Appearance) -> AppModel {
        AppModel(
            dataDir: dir, credentials: MemoryCredentialStore(),
            signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""), cloud: MemoryStateBacking(),
            namespace: "test", appearance: appearance)
    }

    @Test func aNewDeviceFollowsTheSystemWithTheDefaultPalette() {
        let appearance = Appearance()
        _ = makeModel(appearance)
        #expect(appearance.theme == .system)
        #expect(appearance.palette == .standard)
    }

    @Test func theSavedChoiceIsReadWhenTheModelIsMade() throws {
        try settings.change {
            $0.theme = "dark"
            $0.palette = "slate"
        }
        let appearance = Appearance()
        _ = makeModel(appearance)
        #expect(appearance.theme == .dark)
        #expect(appearance.palette == .slate)
    }

    @Test func aChoiceIsShownAndSaved() throws {
        let appearance = Appearance()
        let model = makeModel(appearance)
        try model.setTheme(.light)
        try model.setPalette(.paper)
        #expect(appearance.theme == .light)
        #expect(appearance.palette == .paper)
        let again = Appearance()
        _ = makeModel(again)
        #expect(again.theme == .light)
        #expect(again.palette == .paper)
    }

    @Test func syncAndAppearanceDoNotChangeEachOther() async throws {
        let model = makeModel(Appearance())
        await model.load()
        try model.setTheme(.dark)
        try model.setPalette(.contrast)
        try await model.setICloudSync(true)
        #expect(try settings.load() == DeviceSettings(iCloudSync: true, theme: "dark", palette: "contrast"))
        try await model.setICloudSync(false)
        try model.setTheme(.system)
        #expect(try settings.load() == DeviceSettings(iCloudSync: false, theme: "system", palette: "contrast"))
    }

    @Test func anUnknownPaletteShowsAsDefaultAndStaysInTheFile() throws {
        try settings.change { $0.palette = "sepia" }
        let appearance = Appearance()
        let model = makeModel(appearance)
        #expect(appearance.palette == .standard)
        try model.setTheme(.dark)
        #expect(try settings.load().palette == "sepia")
    }

    @Test func aFailedSaveDoesNotChangeTheLook() throws {
        let appearance = Appearance()
        let model = makeModel(appearance)
        // A file where the settings folder should be, so that nothing can be written.
        try FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
        try Data().write(to: dir.appendingPathComponent("shell"))
        #expect(throws: (any Error).self) { try model.setPalette(.paper) }
        #expect(throws: (any Error).self) { try model.setTheme(.dark) }
        #expect(appearance.palette == .standard)
        #expect(appearance.theme == .system)
    }
}
