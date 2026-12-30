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
            $0.palette = "contrast"
        }
        let appearance = Appearance()
        _ = makeModel(appearance)
        #expect(appearance.theme == .dark)
        #expect(appearance.palette == .contrast)
    }

    @Test func aChoiceIsShownAndSaved() throws {
        let appearance = Appearance()
        let model = makeModel(appearance)
        try model.setTheme(.light)
        try model.setPalette(.contrast)
        #expect(appearance.theme == .light)
        #expect(appearance.palette == .contrast)
        let again = Appearance()
        _ = makeModel(again)
        #expect(again.theme == .light)
        #expect(again.palette == .contrast)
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

    @Test func theReadingOptionsAreKeptAndResetAlone() throws {
        let appearance = Appearance()
        let model = makeModel(appearance)
        try model.setPalette(.contrast)
        var style = ReadingStyle()
        style.resize(by: 2)
        style.typeface = .serif
        style.spacing = .relaxed
        style.width = .wide
        try model.setReading(style)
        let again = Appearance()
        _ = makeModel(again)
        #expect(again.reading == style && again.palette == .contrast)
        try model.resetReading()
        #expect(appearance.reading == ReadingStyle() && appearance.palette == .contrast)
        #expect(try settings.load() == DeviceSettings(palette: "contrast"))
    }

    @Test func anUnknownReadingOptionStaysInTheFile() throws {
        try settings.change {
            $0.readingFont = "slab"
            $0.readingSize = 99
        }
        let appearance = Appearance()
        let model = makeModel(appearance)
        #expect(appearance.reading.typeface == .system)
        #expect(appearance.reading.size == ReadingStyle.sizes.upperBound && !appearance.reading.canGrow)
        var style = appearance.reading
        style.spacing = .compact
        try model.setReading(style)
        #expect(try settings.load().readingFont == "slab")
    }

    @Test func theSizeStaysInItsRange() {
        var style = ReadingStyle()
        style.resize(by: 100)
        #expect(style.percent == "140%")
        #expect(style.scale == 1.4 && !style.canGrow && style.canShrink)
        style.resize(by: -100)
        #expect(style.scale == 0.8 && style.canGrow && !style.canShrink)
    }

    @Test func anUnknownPaletteShowsAsDefaultAndStaysInTheFile() throws {
        try settings.change { $0.palette = "sepia" }
        let appearance = Appearance()
        let model = makeModel(appearance)
        #expect(appearance.palette == .standard)
        try model.setTheme(.dark)
        #expect(try settings.load().palette == "sepia")
    }

    /// Paper and Slate were palettes until ADR 0274.
    @Test func aPaletteThatIsGoneShowsAsDefault() throws {
        try settings.change { $0.palette = "paper" }
        let appearance = Appearance()
        _ = makeModel(appearance)
        #expect(appearance.palette == .standard)
    }

    @Test func thePickedAccentIsShownSavedAndRemembered() throws {
        let appearance = Appearance()
        let model = makeModel(appearance)
        #expect(appearance.accent == .standard && appearance.swatches == .standard)
        try model.setAccentColour("#0a5c26")
        #expect(appearance.accent == .custom)
        #expect(appearance.swatches.accent.light == 0x0a5c26)
        try model.setPalette(.contrast)
        #expect(appearance.swatches.accent != SwatchSet.contrast.accent)
        try model.setAccent(.standard)
        #expect(appearance.swatches == .contrast)
        try model.setAccent(.custom)
        let again = Appearance()
        _ = makeModel(again)
        #expect(again.accent == .custom && again.accentColour == "#0a5c26")
        #expect(again.swatches == appearance.swatches)
    }

    @Test func theSystemsAccentIsFollowedAsItChanges() throws {
        var system: ThemeSwatch? = ThemeSwatch(light: 0x0a5c26, dark: 0x5fd38a)
        let appearance = Appearance(systemAccent: { system })
        let model = makeModel(appearance)
        try model.setAccent(.system)
        #expect(appearance.swatches.accent == system)
        system = ThemeSwatch(light: 0x9c1f5e, dark: 0xff9ccb)
        appearance.systemAccentChanged()
        #expect(appearance.swatches.accent == system)
        // An iPhone has none.
        system = nil
        appearance.systemAccentChanged()
        #expect(appearance.swatches == .standard)
    }

    @Test func anAccentThatIsNotAColourShowsThePalettesAndStaysInTheFile() throws {
        try settings.change {
            $0.accent = "custom"
            $0.accentColour = "teal"
        }
        let appearance = Appearance()
        let model = makeModel(appearance)
        #expect(appearance.swatches == .standard)
        try model.setTheme(.dark)
        #expect(try settings.load().accentColour == "teal")
    }

    @Test func aFailedSaveDoesNotChangeTheLook() throws {
        let appearance = Appearance()
        let model = makeModel(appearance)
        // A file where the settings folder should be, so that nothing can be written.
        try FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
        try Data().write(to: dir.appendingPathComponent("shell"))
        #expect(throws: (any Error).self) { try model.setPalette(.contrast) }
        #expect(throws: (any Error).self) { try model.setTheme(.dark) }
        #expect(appearance.palette == .standard)
        #expect(appearance.theme == .system)
    }
}
