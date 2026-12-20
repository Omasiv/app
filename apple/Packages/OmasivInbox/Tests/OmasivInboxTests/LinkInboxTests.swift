import Foundation
import Testing

@testable import OmasivInbox

@Suite("The link inbox")
struct LinkInboxTests {
    private let inbox = LinkInbox(
        folder: FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true))

    private func link(_ path: String, at seconds: TimeInterval = 0) throws -> SharedLink {
        let url = try #require(URL(string: "https://example.com/\(path)"))
        return try #require(
            SharedLink(url: url, title: " T\n", note: " why ", shared: Date(timeIntervalSince1970: seconds)))
    }

    @Test func linksWaitInTheOrderTheyCame() throws {
        #expect(inbox.all().isEmpty, "there is no folder before the first one")
        let (late, early) = (try link("b", at: 2), try link("a", at: 1))
        try inbox.add(late)
        try inbox.add(early)
        #expect(inbox.all() == [early, late])
        #expect(early.title == "T" && early.note == "why" && early.url == "https://example.com/a")
        try inbox.remove(early.id)
        try inbox.remove(early.id)
        #expect(inbox.all() == [late])
    }

    @Test func aFileThatCannotBeReadIsLeftAlone() throws {
        let good = try link("a")
        try inbox.add(good)
        let broken = inbox.folder.appendingPathComponent("broken.json")
        try Data("{".utf8).write(to: broken)
        #expect(inbox.all() == [good])
        #expect(FileManager.default.fileExists(atPath: broken.path))
    }

    @Test(arguments: ["file:///etc/passwd", "javascript:alert(1)", "mailto:a@b.c", "https://", "about:blank"])
    func onlyWebPagesAreTaken(address: String) {
        #expect(URL(string: address).flatMap { SharedLink(url: $0) } == nil)
    }

    @Test func aBuildWithoutAGroupHasNoInbox() { #expect(LinkInbox.shared() == nil) }
}
