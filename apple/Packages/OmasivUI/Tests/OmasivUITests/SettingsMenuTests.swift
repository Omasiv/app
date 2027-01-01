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
                ["Bluesky & Standard.site", "Fediverse", "Object storage", "Micropub", "dev.to", "Deploy hosts"],
                ["Appearance", "Notifications", "Spotlight", "Widgets", "Capture", "Sync & offline", "About"],
            ])
        #expect(
            SettingsMenu.groups.flatMap { $0.items.map(\.route) } == [
                .accounts, .repositories, .service(.bluesky), .service(.fediverse), .service(.storage),
                .service(.micropub),
                .service(.devto),
                .deployHosts, .appearance, .notifications, .spotlight, .widgets, .capture, .sync, .about,
            ])
    }

    /// Every build shows Bluesky, as its servers can read the app's file on omasiv.com (ADR 0129).
    @Test func blueskyIsShownInEveryBuild() {
        #expect(Service.blueskyIsReady)
        #expect(Service.shown == Service.allCases)
    }

    @Test func theVersionNamesTheBuild() {
        #expect(AppVersion.text(version: "1.0", build: "1") == "1.0 (1)")
        #expect(AppVersion.text(version: "1.0", build: nil) == "1.0")
        #expect(AppVersion.text(version: nil, build: "1") == "Unknown")
        #expect(AppVersion.text(version: "0.1.0", build: "57", full: "0.1.0-beta.3") == "0.1.0-beta.3 (57)")
        #expect(AppVersion.text(version: "1.0", build: "1", full: "") == "1.0 (1)")
    }
}

@Suite("Acknowledgements")
struct AcknowledgementsTests {
    @Test func theNoticesShipWithTheApp() {
        let names = Acknowledgement.bundled.map(\.name)
        #expect(names.contains("github.com/go-git/go-git/v5"))
        #expect(names.contains("Go runtime and standard library"))
        #expect(Set(names).count == names.count)
        #expect(Acknowledgement.bundled.allSatisfy { !$0.text.isEmpty })
    }
}
