import Foundation
import OmasivKit
import OmasivSync
import Testing

#if os(macOS)
    import AppKit
#endif

@testable import OmasivUI

private final class FakeReleases: ReleaseReader, @unchecked Sendable {
    var answer = ReleaseUpdate(version: "", download: "", page: "")
    var fails = false
    var asked: [String] = []

    func releaseUpdate(current: String) async throws -> ReleaseUpdate {
        asked.append(current)
        if fails { throw OmasivError(code: "offline", message: "") }
        return answer
    }
}

private let beta4 = ReleaseUpdate(
    version: "0.1.0-beta.4", download: "https://github.com/Omasiv/app/releases/download/v0.1.0-beta.4/a.dmg",
    page: "https://github.com/Omasiv/app/releases/tag/v0.1.0-beta.4")

private let entries = [
    WhatsNew.Entry(version: "0.1.0-beta.5", features: [.init(symbol: "map", title: "Maps", detail: "Draw one.")]),
    WhatsNew.Entry(version: "0.1.0-beta.3", features: [.init(symbol: "pin", title: "Pins", detail: "Keep one near.")]),
]

@Suite("What's New")
@MainActor
struct WhatsNewTests {
    private let file = FileManager.default.temporaryDirectory
        .appendingPathComponent(UUID().uuidString, isDirectory: true).appendingPathComponent("device-settings.json")

    private func desk(_ version: String) -> ReleaseDesk {
        ReleaseDesk(reader: FakeReleases(), version: version, isDirectDownload: true, file: file, entries: entries)
    }

    @Test func aFirstInstallShowsNothingThenOrLater() {
        let first = desk("0.1.0-beta.3")
        first.started(hasSites: false, isWriting: false)
        #expect(first.whatsNew == nil)
        let next = desk("0.1.0-beta.3")
        next.started(hasSites: true, isWriting: false)
        #expect(next.whatsNew == nil)
    }

    @Test func anUpdateIsShownOnceWhenTheSheetWasThere() {
        desk("0.1.0-beta.3").started(hasSites: false, isWriting: false)
        for _ in 0..<2 {
            let updated = desk("0.1.0-beta.5")
            updated.started(hasSites: true, isWriting: false)
            #expect(updated.whatsNew?.version == "0.1.0-beta.5")
        }
        desk("0.1.0-beta.5").didShowWhatsNew()
        let later = desk("0.1.0-beta.5")
        later.started(hasSites: true, isWriting: false)
        #expect(later.whatsNew == nil)
    }

    @Test func aDeviceWithSitesAndNothingSeenIsAnUpdate() {
        let desk = desk("0.1.0-beta.3")
        desk.started(hasSites: true, isWriting: false)
        #expect(desk.whatsNew?.features.map(\.title) == ["Pins"])
    }

    /// The version before stays the last one seen by the sheet, and its features are not brought up again.
    @Test func aVersionWithNothingToShowShowsNothing() {
        let desk = desk("0.1.0-beta.4")
        desk.started(hasSites: true, isWriting: false)
        #expect(desk.whatsNew == nil)
    }

    @Test func goingBackToAnOlderVersionShowsNothing() {
        desk("0.1.0-beta.5").didShowWhatsNew()
        let older = desk("0.1.0-beta.3")
        older.started(hasSites: true, isWriting: false)
        #expect(older.whatsNew == nil)
    }

    @Test func anOpenPostIsNotCovered() {
        let desk = desk("0.1.0-beta.3")
        desk.started(hasSites: true, isWriting: true)
        #expect(desk.whatsNew == nil)
        desk.started(hasSites: true, isWriting: false)
        #expect(desk.whatsNew != nil)
    }

    @Test func aDevelopmentBuildShowsNothingAndKeepsNothing() {
        let desk = desk("")
        desk.started(hasSites: true, isWriting: false)
        #expect(desk.whatsNew == nil)
        #expect(!FileManager.default.fileExists(atPath: file.path))
    }

    /// What is written for the app is short, plain and complete.
    @Test func everyFeatureFitsItsRow() {
        #expect(!WhatsNew.entries.isEmpty)
        #expect(Set(WhatsNew.entries.map(\.version)).count == WhatsNew.entries.count)
        for entry in WhatsNew.entries {
            #expect((1...3).contains(entry.features.count), "\(entry.version)")
            for feature in entry.features {
                #expect(feature.title.split(separator: " ").count <= 4, "\(feature.title)")
                #expect(feature.detail.count <= 120 && feature.detail.hasSuffix("."), "\(feature.title)")
                #expect(!(feature.title + feature.detail).contains { "*`#[]!".contains($0) }, "\(feature.title)")
                #if os(macOS)
                    #expect(
                        NSImage(systemSymbolName: feature.symbol, accessibilityDescription: nil) != nil, "\(feature.symbol)")
                #endif
            }
        }
    }
}

@Suite("The note of an update")
@MainActor
struct UpdateTests {
    private let file = FileManager.default.temporaryDirectory
        .appendingPathComponent(UUID().uuidString, isDirectory: true).appendingPathComponent("device-settings.json")
    private let start = Date(timeIntervalSince1970: 1_800_000_000)
    private let reader = FakeReleases()

    private func desk(_ version: String = "0.1.0-beta.3", direct: Bool = true, online: Bool = true) -> ReleaseDesk {
        ReleaseDesk(reader: reader, version: version, isDirectDownload: direct, file: file, isOnline: { online })
    }

    @Test func itAsksOnceIn24HoursAlsoAfterAStart() async {
        reader.answer = beta4
        let first = desk()
        await first.look(now: start)
        await first.look(now: start.addingTimeInterval(23 * 3600))
        #expect(reader.asked == ["0.1.0-beta.3"])
        #expect(first.update == beta4)
        let next = desk()
        #expect(next.update == beta4)
        await next.look(now: start.addingTimeInterval(23 * 3600))
        #expect(reader.asked.count == 1)
        await next.look(now: start.addingTimeInterval(25 * 3600))
        #expect(reader.asked.count == 2)
    }

    @Test func aClockThatWentBackDoesNotStopIt() async {
        let desk = desk()
        await desk.look(now: start)
        await desk.look(now: start.addingTimeInterval(-90 * 24 * 3600))
        #expect(reader.asked.count == 2)
    }

    @Test func aFailedCheckIsQuietAndKeepsWhatWasFound() async {
        reader.answer = beta4
        let desk = desk()
        await desk.look(now: start)
        reader.fails = true
        await desk.look(now: start.addingTimeInterval(25 * 3600))
        #expect(desk.update == beta4)
        await desk.look(now: start.addingTimeInterval(26 * 3600))
        #expect(reader.asked.count == 2)
    }

    @Test func withoutANetworkItAsksLater() async {
        await desk(online: false).look(now: start)
        #expect(reader.asked.isEmpty)
        await desk().look(now: start.addingTimeInterval(60))
        #expect(reader.asked.count == 1)
    }

    @Test func aDismissedVersionStaysAwayAndANewerOneComes() async {
        reader.answer = beta4
        let first = desk()
        await first.look(now: start)
        first.dismissUpdate()
        #expect(first.update == nil)
        #expect(desk().update == nil)
        let next = desk()
        reader.answer = ReleaseUpdate(version: "0.1.0", download: beta4.download, page: beta4.page)
        await next.look(now: start.addingTimeInterval(25 * 3600))
        #expect(next.update?.version == "0.1.0")
    }

    @Test func anotherVersionOfTheAppForgetsItAndAsksAgain() async {
        reader.answer = beta4
        await desk().look(now: start)
        reader.answer = ReleaseUpdate(version: "", download: "", page: "")
        let updated = desk("0.1.0-beta.4")
        #expect(updated.update == nil)
        await updated.look(now: start.addingTimeInterval(60))
        #expect(reader.asked == ["0.1.0-beta.3", "0.1.0-beta.4"])
    }

    @Test func turnedOffItAsksNothingAndShowsNothing() async {
        reader.answer = beta4
        let first = desk()
        await first.look(now: start)
        first.checksForUpdates = false
        #expect(first.update == nil)
        let next = desk()
        #expect(!next.checksForUpdates && next.update == nil)
        await next.look(now: start.addingTimeInterval(48 * 3600))
        #expect(reader.asked.count == 1)
        next.checksForUpdates = true
        #expect(next.update == beta4)
    }

    @Test func aStoreBuildAndADevelopmentBuildNeverAsk() async {
        for desk in [desk(direct: false), desk("")] {
            #expect(!desk.canCheck)
            await desk.look(now: start)
        }
        #expect(reader.asked.isEmpty)
    }
}

@Suite("Feedback")
struct FeedbackTests {
    private let details = FeedbackDetails(
        version: "0.1.0-beta.3 (57)", system: "macOS 27.3", device: "Mac", source: "Direct download")

    @Test func theTextIsTheMessageAndTheDetailsShown() {
        #expect(
            details.text(with: "  It is broken & slow\n")
                == "It is broken & slow\n\n---\nVersion: 0.1.0-beta.3 (57)\nSystem: macOS 27.3\nDevice: Mac\nApp from: Direct download"
        )
        #expect(details.rows.map(\.name) == ["Version", "System", "Device", "App from"])
    }

    @Test func theEmailIsFilledIn() throws {
        let url = details.email("1 + 1 = 3 & more?")
        #expect(url.absoluteString.hasPrefix("mailto:me@webxsid.com?subject=Omasiv%20feedback&body=1%20%2B%201%20%3D%203%20%26%20more%3F%0A"))
    }

    @Test func theIssueIsFilledInAndHasTheFirstLineAsItsTitle() throws {
        let url = try #require(details.issue("Fetch Icon does nothing\nOn my phone"))
        let parts = try #require(URLComponents(url: url, resolvingAgainstBaseURL: false))
        #expect(parts.host == "github.com" && parts.path == "/Omasiv/app/issues/new")
        #expect(parts.queryItems?.map(\.name) == ["title", "body"])
        #expect(parts.queryItems?.first?.value == "Fetch Icon does nothing")
        #expect(parts.queryItems?.last?.value == details.text(with: "Fetch Icon does nothing\nOn my phone"))
    }

    @Test func aLongFirstLineIsShortenedForTheTitle() throws {
        let url = try #require(details.issue(String(repeating: "word ", count: 60)))
        let title = try #require(URLComponents(url: url, resolvingAgainstBaseURL: false)?.queryItems?.first?.value)
        #expect(title.count <= 80 && title.hasSuffix("…"))
    }

    /// GitHub refuses an address this long.
    @Test func aVeryLongMessageHasNoIssueAddress() {
        #expect(details.issue(String(repeating: "å", count: 3000)) == nil)
    }
}
