import Foundation
import Testing

@testable import OmasivInbox

@Suite("The share inbox")
struct ShareInboxTests {
    private let inbox = ShareInbox(
        folder: FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true))

    private func link(_ path: String, at seconds: TimeInterval = 0) throws -> SharedItem {
        let url = try #require(URL(string: "https://example.com/\(path)"))
        return try #require(
            SharedItem(
                .link, of: SharedContent(url: url, title: " T\n"), note: " why ",
                shared: Date(timeIntervalSince1970: seconds)))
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
        #expect(SharedContent(url: URL(string: address)).choices.isEmpty)
    }

    @Test func whatIsSharedDecidesTheChoices() throws {
        let url = try #require(URL(string: "https://example.com/a"))
        let both = SharedContent(url: url, text: " words\n")
        #expect(both.choices == [.quote, .note, .scratchpad, .link] && both.start == .quote && both.text == "words")
        let page = SharedContent(url: url, text: url.absoluteString)
        #expect(page.choices == [.link] && page.start == .link)
        let words = SharedContent(text: "words")
        #expect(words.choices == [.note, .scratchpad] && words.start == .scratchpad)
        #expect(SharedItem(.quote, of: words) == nil && SharedContent().start == nil)
        #expect(SharedItem(.link, of: both)?.text == "")
    }

    @Test func aPassageComesBackAsItWas() throws {
        let item = try #require(SharedItem(.scratchpad, of: SharedContent(text: "words"), note: "why"))
        try inbox.add(item)
        let read = try #require(inbox.all().first)
        #expect(read.kind == .scratchpad && read.text == "words" && read.note == "why" && read.url.isEmpty)
    }

    @Test func aFileOfTheFirstVersionIsALink() throws {
        let id = UUID()
        try FileManager.default.createDirectory(at: inbox.folder, withIntermediateDirectories: true)
        try Data(#"{"id":"\#(id)","url":"https://example.com/a","title":"T","note":"why","shared":1}"#.utf8)
            .write(to: inbox.folder.appendingPathComponent("\(id).json"))
        let item = try #require(inbox.all().first)
        #expect(item.id == id && item.kind == .link && item.url == "https://example.com/a" && item.text.isEmpty)
    }

    @Test func aBuildWithoutAGroupHasNoInbox() { #expect(ShareInbox.shared() == nil) }
}
