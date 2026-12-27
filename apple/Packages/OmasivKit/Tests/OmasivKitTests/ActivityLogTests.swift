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

    @Test func anActionSurvivesAReload() throws {
        let log = ActivityLog(file: tempFile())
        for action in ActivityAction.allCases {
            try log.append(
                ActivityEvent(kind: .sync, siteID: UUID(), siteName: "blog", ok: true, message: "", action: action))
        }
        #expect(try log.load().map(\.action) == [.add, .remove, .fetch, .sync, .crossPost])
    }

    @Test func aCrossPostKeepsWhereItWent() throws {
        let log = ActivityLog(file: tempFile())
        let event = ActivityEvent(
            kind: .publish, siteID: UUID(), siteName: "blog", ok: true, message: "Hi", action: .crossPost, dest: "devto",
            address: "https://dev.to/a/hi")
        try log.append(event)
        #expect(try log.load() == [event])
    }

    /// Writes one event per action string, as another version of the app would. Nil leaves the key out.
    private func log(withRawActions actions: [String?]) throws -> ActivityLog {
        let file = tempFile()
        let events = try actions.map { raw in
            let event = ActivityEvent(kind: .sync, siteID: UUID(), siteName: "blog", ok: true, message: "Added blog")
            var json = try #require(
                JSONSerialization.jsonObject(with: JSONEncoder().encode(event)) as? [String: Any])
            json["action"] = raw
            return json
        }
        try FileManager.default.createDirectory(at: file.deletingLastPathComponent(), withIntermediateDirectories: true)
        try JSONSerialization.data(withJSONObject: events).write(to: file)
        return ActivityLog(file: file)
    }

    @Test func aLogWithoutActionsLoads() throws {
        #expect(try log(withRawActions: [nil]).load().map(\.action) == [nil])
    }

    @Test func anUnknownActionLoadsAsNone() throws {
        #expect(try log(withRawActions: ["rename", "fetch"]).load().map(\.action) == [nil, .fetch])
    }
}
