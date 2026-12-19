import Foundation
import Testing

@testable import OmasivKit

@Suite("Activity log")
struct ActivityLogTests {
    private func tempFile() -> URL {
        FileManager.default.temporaryDirectory
            .appendingPathComponent(UUID().uuidString, isDirectory: true)
            .appendingPathComponent("activity.json")
    }

    @Test func aMissingFileLoadsAsEmpty() throws {
        #expect(try ActivityLog(file: tempFile()).load().isEmpty)
    }

    @Test func eventsStayInOrderAndSurviveAReload() throws {
        let log = ActivityLog(file: tempFile())
        let site = UUID()
        try log.append(ActivityEvent(kind: .sync, siteID: site, siteName: "blog", ok: true, message: "Added blog"))
        let kept = try log.append(
            ActivityEvent(kind: .sync, siteID: site, siteName: "blog", ok: false, message: "offline"))
        #expect(kept.map(\.message) == ["Added blog", "offline"])
        #expect(try log.load() == kept)
    }

    @Test func onlyTheNewestThousandAreKept() throws {
        let log = ActivityLog(file: tempFile())
        let site = UUID()
        for i in 0..<(ActivityLog.limit + 5) {
            try log.append(ActivityEvent(kind: .sync, siteID: site, siteName: "blog", ok: true, message: "\(i)"))
        }
        let events = try log.load()
        #expect(events.count == ActivityLog.limit)
        #expect(events.first?.message == "5")
        #expect(events.last?.message == "\(ActivityLog.limit + 4)")
    }
}
