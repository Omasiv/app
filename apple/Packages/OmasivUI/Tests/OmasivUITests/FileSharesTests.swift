import Foundation
import OmasivKit
import Testing

@testable import OmasivInbox
@testable import OmasivUI

@MainActor
private final class FakeFileHost: FileShareHost {
    var sitesForFiles: [Site] = []
    var isOnline = true
    var refused: [String: String] = [:]
    var whileAdding: () throws -> Void = {}
    private(set) var added: [String] = []

    func hasNetworkNow() async -> Bool { isOnline }
    func addShared(_ data: Data, name: String, to site: Site) async throws {
        if let reason = refused[name] { throw OmasivError(code: "x", message: reason) }
        added.append("\(site.name)/\(name)=\(String(decoding: data, as: UTF8.self))")
        let change = whileAdding
        whileAdding = {}
        try change()
    }
}

@MainActor
@Suite("Files that other apps share to a site")
struct FileSharesTests {
    private let blog = Site(name: "blog", url: "https://github.com/a/blog.git")
    private let host = FakeFileHost()
    private let inbox = FileInbox(
        folder: FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true))
    private let shares: FileShares

    init() {
        shares = FileShares(inbox: inbox)
        shares.host = host
        host.sitesForFiles = [blog]
    }

    @discardableResult
    private func share(_ names: String..., at seconds: TimeInterval = 0) throws -> UUID {
        let staged = StagedFiles(id: UUID(), files: names)
        let folder = FileInbox.files(in: inbox.staging(staged.id))
        try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
        for name in names { try Data(name.utf8).write(to: folder.appendingPathComponent(name)) }
        try inbox.add(
            staged, to: SharedSite(id: blog.id, name: "blog"), now: Date(timeIntervalSince1970: seconds))
        return staged.id
    }

    @Test func theyAreAddedInTheirOrderAndLeaveTheInbox() async throws {
        try share("c.jpg", at: 2)
        try share("a.jpg", "b.pdf", at: 1)
        await shares.send()
        #expect(host.added == ["blog/a.jpg=a.jpg", "blog/b.pdf=b.pdf", "blog/c.jpg=c.jpg"])
        #expect(inbox.all().isEmpty && shares.waiting.isEmpty && shares.sending == nil)
    }

    @Test func theyWaitForANetworkWithoutAProblem() async throws {
        try share("a.jpg")
        host.isOnline = false
        await shares.send()
        #expect(host.added.isEmpty && shares.waiting.map(\.files) == [["a.jpg"]] && shares.waiting[0].problem == nil)
    }

    @Test func oneThatFailsStaysWithItsReasonAndTheRestGoes() async throws {
        try share("a.jpg", "b.jpg", "c.jpg")
        host.refused["b.jpg"] = "no media folder"
        await shares.send()
        #expect(host.added.count == 2 && shares.waiting.map(\.files) == [["b.jpg"]])
        #expect(shares.waiting[0].problem == "b.jpg: no media folder")
        host.refused = [:]
        await shares.send()
        #expect(host.added.count == 3 && shares.waiting.isEmpty)
    }

    @Test func aSiteThatIsGoneSaysSo() async throws {
        let id = try share("a.jpg")
        host.sitesForFiles = []
        await shares.send()
        #expect(shares.waiting[0].problem == "This site is not on this device any more.")
        shares.remove(id)
        #expect(shares.waiting.isEmpty && inbox.all().isEmpty)
    }

    @Test func whatComesInMeanwhileIsAddedToo() async throws {
        try share("a.jpg")
        host.whileAdding = { try share("b.jpg", at: 5) }
        await shares.send()
        #expect(host.added.count == 2 && inbox.all().isEmpty)
    }

    @Test func aShareRemovedMeanwhileStops() async throws {
        let id = try share("a.jpg", "b.jpg")
        host.whileAdding = { shares.remove(id) }
        await shares.send()
        #expect(host.added == ["blog/a.jpg=a.jpg"] && shares.waiting.isEmpty)
    }

    @Test func theExtensionIsToldOfTheSites() {
        shares.offerSites()
        #expect(inbox.sites() == [SharedSite(id: blog.id, name: "blog")])
        host.sitesForFiles = []
        shares.offerSites()
        #expect(inbox.sites().isEmpty)
    }

    @Test func activityShowsOneSiteOrAll() async throws {
        try share("a.jpg", "b.jpg")
        host.isOnline = false
        await shares.send()
        #expect(shares.waiting(for: nil).count == 1 && shares.waiting(for: blog.id).count == 1)
        #expect(shares.waiting(for: UUID()).isEmpty)
        #expect(SharedFilesRow.title(shares.waiting[0]) == "2 files")
    }
}
