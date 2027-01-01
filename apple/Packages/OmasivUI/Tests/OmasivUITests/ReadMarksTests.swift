import Foundation
import OmasivKit
import OmasivSync
import Testing

@testable import OmasivUI

@MainActor
@Suite("Read marks on several devices")
struct ReadMarksTests {
    private let store = MemoryRecords.Store()

    /// A device with one post in one feed.
    private func device(_ records: (any SharedRecords)? = nil) async -> (desk: ReadMarksDesk, reader: FakeReader) {
        let reader = FakeReader()
        await reader.set {
            $0.sources = [feed("a")]
            $0.kept = [post("1")]
        }
        let desk = ReadMarksDesk(keeper: reader, records: records ?? MemoryRecords(store))
        desk.isOn = { true }
        return (desk, reader)
    }

    private nonisolated func marks(_ read: Bool, at time: Int64) -> ReaderMarks {
        ReaderMarks(sourceId: "a", upTo: "", upToAt: 0, marks: [ReaderMark(id: "1", read: read, at: time)])
    }

    private func mark(_ reader: FakeReader, _ read: Bool, at time: Int64) async {
        let new = marks(read, at: time)
        await reader.set {
            $0.marks["a"] = new
            $0.kept = $0.kept.map { $0.marked(read) }
        }
    }

    private func isRead(_ reader: FakeReader) async -> Bool { await reader.kept.allSatisfy(\.read) }

    @Test func aPostReadOnOneIsReadOnTheOther() async {
        let (mac, phone) = (await device(), await device())
        var arrivals = 0
        phone.desk.onArrival = { arrivals += 1 }
        await mark(mac.reader, true, at: 1)
        await mac.desk.sync()
        await phone.desk.sync()
        #expect(await isRead(phone.reader))
        #expect(arrivals == 1)
        await phone.desk.sync()
        #expect(arrivals == 1, "nothing new came")
        await mark(phone.reader, false, at: 2)
        await phone.desk.sync()
        await mac.desk.sync()
        #expect(await !isRead(mac.reader), "the later change wins")
    }

    @Test func twoThatSaveAtTheSameTimeEndTheSame() async {
        let (mac, phone) = (await device(), await device())
        await mac.desk.sync()
        await phone.desk.sync()
        await mark(mac.reader, true, at: 1)
        await mark(phone.reader, false, at: 2)
        await mac.desk.sync()
        await phone.desk.sync()
        await mac.desk.sync()
        #expect(await !isRead(mac.reader))
        #expect(await !isRead(phone.reader))
    }

    @Test func whatFailedIsSentTheNextTime() async {
        let (mac, phone) = (await device(), await device())
        await mark(mac.reader, true, at: 1)
        await store.setAway(true)
        await mac.desk.sync()
        await store.setAway(false)
        await phone.desk.sync()
        #expect(await !isRead(phone.reader))
        await mac.desk.sync()
        await phone.desk.sync()
        #expect(await isRead(phone.reader))
    }

    @Test func nothingLeavesADeviceWithSyncOff() async throws {
        let mac = await device()
        mac.desk.isOn = { false }
        await mark(mac.reader, true, at: 1)
        await mac.desk.sync()
        #expect(try await MemoryRecords(store).changes().isEmpty)
    }

    @Test func aMarkInTheReaderIsSent() async throws {
        let mac = await device()
        let model = ReaderModel(keeper: mac.reader)
        model.onMarks = { mac.desk.changed(after: .seconds(60)) }
        await model.show(.everything)
        await mac.desk.finish()
        #expect(try await MemoryRecords(store).changes().isEmpty)
        let sent = marks(true, at: 1)
        await mac.reader.set { $0.marks["a"] = sent }
        await model.setRead(PostID(id: "1", feed: "a"), true)
        await mac.desk.finish()
        #expect(try await MemoryRecords(store).changes().count == 1)
    }

    @Test func theListFollowsAnotherDevice() async throws {
        let phone = await device()
        let payload = String(decoding: try JSONEncoder().encode(marks(true, at: 1)), as: UTF8.self)
        _ = try await MemoryRecords(store).save(["a": payload])
        let keeper = FakeKeeper()
        await keeper.set { $0.kept[.reader] = RepositoryStatus(isSet: true) }
        let device = Device(repositories: keeper, reader: phone.reader, readMarks: MemoryRecords(store))
        try device.seed(DeviceState())
        let model = await device.launch()
        await model.readMarks.sync()
        await model.reader.show(.everything)
        #expect(model.reader.posts?.isEmpty == true && model.reader.unread(.everything) == 0)
    }
}
