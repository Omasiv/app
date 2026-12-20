import OmasivKit
import Testing

@testable import OmasivUI

@Suite("The settings list")
struct SettingsMenuTests {
    @Test func theSidebarAndThePhoneHaveTheSameGroups() {
        #expect(SettingsMenu.groups.map(\.title) == ["Accounts", "Services", "App"])
        #expect(
            SettingsMenu.groups.map { $0.items.map(\.title) } == [
                ["Git accounts", "Library & Reader"],
                ["Fediverse", "Object storage", "Micropub", "dev.to", "Deploy hosts"],
                ["Appearance", "Sync & offline", "About"],
            ])
        #expect(
            SettingsMenu.groups.flatMap { $0.items.map(\.route) } == [
                .accounts, .repositories, .service(.fediverse), .service(.storage), .service(.micropub),
                .service(.devto),
                .deployHosts, .appearance, .sync, .about,
            ])
    }

    /// Bluesky's servers read the app's file from omasiv.com. Until it is there, no sign-in can work (ADR 0129).
    @Test func blueskyIsHiddenUntilItsFileIsLive() {
        #expect(!Service.blueskyIsReady)
        #expect(!Service.shown.contains(.bluesky))
    }

    @Test func theVersionNamesTheBuild() {
        #expect(AppVersion.text(version: "1.0", build: "1") == "1.0 (1)")
        #expect(AppVersion.text(version: "1.0", build: nil) == "1.0")
        #expect(AppVersion.text(version: nil, build: "1") == "Unknown")
    }
}
