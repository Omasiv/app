import Foundation
import Testing
import UniformTypeIdentifiers

@testable import OmasivInbox

@Suite("Files on their way to a site")
struct FileInboxTests {
    private let folder = FileManager.default.temporaryDirectory.appendingPathComponent(
        UUID().uuidString, isDirectory: true)
    private var inbox: FileInbox { FileInbox(folder: folder.appendingPathComponent("inbox", isDirectory: true)) }
    private let blog = SharedSite(id: UUID(), name: "blog")

    /// A provider as another app makes one from a file.
    private func provider(_ name: String, _ text: String = "x", in place: String = "a") throws -> NSItemProvider {
        let place = folder.appendingPathComponent(place, isDirectory: true)
        try FileManager.default.createDirectory(at: place, withIntermediateDirectories: true)
        let file = place.appendingPathComponent(name)
        try Data(text.utf8).write(to: file)
        let provider = try #require(NSItemProvider(contentsOf: file))
        provider.suggestedName = name
        return provider
    }

    private func item(_ providers: [NSItemProvider]) -> NSExtensionItem {
        let item = NSExtensionItem()
        item.attachments = providers
        return item
    }

    @Test func filesAreCopiedAndGivenToTheSite() async throws {
        let items = [item([try provider("a.jpg", "one"), try provider("b.pdf", "two")])]
        #expect(FileInbox.hasFiles(items))
        let staged = try await inbox.stage(items)
        #expect(staged.files == ["a.jpg", "b.pdf"] && staged.leftOut.isEmpty && staged.summary == "2 files")
        #expect(inbox.all().isEmpty, "nothing waits before a site is chosen")
        try inbox.add(staged, to: blog)
        let share = try #require(inbox.all().first)
        #expect(share.site == blog && share.files == ["a.jpg", "b.pdf"] && share.problem == nil)
        #expect(try inbox.data("b.pdf", of: share) == Data("two".utf8))
    }

    @Test func twoWithOneNameBothArrive() async throws {
        let staged = try await inbox.stage([
            item([try provider("a.jpg", "one", in: "x"), try provider("a.jpg", "two", in: "y")])
        ])
        #expect(staged.files == ["a.jpg", "a 2.jpg"])
    }

    @Test func whatASiteCannotTakeIsNamed() async throws {
        let big = String(repeating: "x", count: FileInbox.mostBytes + 1)
        let staged = try await inbox.stage([item([try provider("big.png", big), try provider("a.png")])])
        #expect(staged.files == ["a.png"] && staged.leftOut == [LeftOutFile(name: "big.png", reason: .size)])
        #expect(staged.summary == "a.png" && staged.notes == ["Left out: big.png. A file can have 20 MB at most."])
        #expect(FileInbox.refusal("a.mov", size: 1) == .kind && FileInbox.refusal("noending", size: 1) == .kind)
        #expect(FileInbox.refusal("A.HEIC", size: 1) == nil && FileInbox.refusal("a.svg", size: 1) == nil)
        #expect(FileInbox.refusal("a.CSV", size: FileInbox.mostBytes) == nil)
    }

    @Test func onlySoManyAreTaken() async throws {
        let many = try (1...FileInbox.mostFiles + 2).map { try provider("\($0).txt") }
        let staged = try await inbox.stage([item(many)])
        #expect(staged.files.count == FileInbox.mostFiles && staged.leftOut.map(\.reason) == [.tooMany, .tooMany])
    }

    @Test func aFileKnownOnlyByItsAddressIsRead() async throws {
        _ = try provider("a.pdf", "one")
        let address = folder.appendingPathComponent("a/a.pdf")
        let staged = try await inbox.stage([
            item([NSItemProvider(item: address as NSURL, typeIdentifier: UTType.fileURL.identifier)])
        ])
        #expect(staged.files == ["a.pdf"])
    }

    @Test func linksAndTextAreNoFiles() async throws {
        let url = try #require(URL(string: "https://example.com/a"))
        let link = item([NSItemProvider(object: url as NSURL)])
        #expect(
            !FileInbox.hasFiles([link]) && !FileInbox.hasFiles([item([NSItemProvider(object: "words" as NSString)])]))
        let both = [link, item([try provider("a.jpg")])]
        #expect(FileInbox.hasFiles(both))
        #expect(await SharedContent.read(both).url == url)
    }

    @Test func aFileLeavesWhenItIsOnTheSiteAndTheShareWithItsLast() async throws {
        let staged = try await inbox.stage([item([try provider("a.jpg"), try provider("b.jpg")])])
        try inbox.add(staged, to: blog)
        let id = try #require(inbox.all().first?.id)
        try inbox.setProblem("no network", of: id)
        try inbox.remove("a.jpg", of: id)
        #expect(inbox.all().map(\.files) == [["b.jpg"]] && inbox.all().first?.problem == "no network")
        try inbox.setProblem(nil, of: id)
        #expect(inbox.all().first?.problem == nil)
        try inbox.remove("b.jpg", of: id)
        try inbox.remove(id)
        #expect(inbox.all().isEmpty)
    }

    @Test func aClosedSheetLeavesNothing() async throws {
        let staged = try await inbox.stage([item([try provider("a.jpg")])])
        inbox.discard(staged)
        #expect(!FileManager.default.fileExists(atPath: inbox.staging(staged.id).path))
        let left = try await inbox.stage([item([try provider("a.jpg")])])
        inbox.removeLeftovers()
        #expect(FileManager.default.fileExists(atPath: inbox.staging(left.id).path), "its sheet may be open")
        inbox.removeLeftovers(now: Date().addingTimeInterval(25 * 3600))
        #expect(!FileManager.default.fileExists(atPath: inbox.staging(left.id).path))
    }

    @Test func theSitesAreOffered() throws {
        #expect(inbox.sites().isEmpty)
        try inbox.offer([blog])
        #expect(inbox.sites() == [blog] && inbox.all().isEmpty)
        try inbox.offer([])
        #expect(inbox.sites().isEmpty)
    }
}
