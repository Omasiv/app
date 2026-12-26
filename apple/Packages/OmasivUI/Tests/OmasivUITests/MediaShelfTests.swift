import Foundation
import OmasivKit
import Testing

@testable import OmasivUI

private let images = SchemaMedia(name: "images", input: "public/images", output: "/images")
private let cdn = SchemaMedia(
    name: "cdn", storage: "s3",
    s3: SchemaS3(endpoint: "https://s3.example.com", bucket: "b", publicUrl: "https://cdn.example", prefix: "blog/{year}"))

func asset(
    _ path: String = "", key: String = "", kind: String = "image", usedBy: [String] = [], size: Int64 = 10,
    url: String = "/x", onBranch: Bool = true, drafts: [MediaDraftState] = []
) -> MediaAsset {
    let isObject = !key.isEmpty
    return MediaAsset(
        id: isObject ? "s3:cdn:\(key)" : "repo:\(path)", source: isObject ? "s3" : "repo",
        target: isObject ? "cdn" : "images", path: path, key: key, url: url, kind: kind, size: size, sizeKnown: true,
        onBranch: onBranch, drafts: drafts, usage: usedBy.map { MediaUsage(collection: "posts", path: $0, draft: "") },
        altSet: false, alt: "", focalSet: false, focalX: 0, focalY: 0, metaBase: "", metaOwner: "")
}

@Suite("The site's media library")
struct MediaShelfTests {
    typealias Place = MediaShelf.Place

    private let one = MediaShelf(
        [
            asset("public/images/logo.png", usedBy: ["posts/a.md"]), asset("public/images/.gitkeep", kind: "file"),
            asset("public/images/2026/b10.jpg"), asset("public/images/2026/b9.jpg"),
            asset("public/images/2026/trip/guide.pdf", kind: "pdf"),
        ], targets: [images])

    private func names(_ files: [MediaAsset]) -> [String] { files.map(MediaShelf.name) }

    @Test func oneMediaFolderOpensOnItsOwnFiles() {
        #expect(one.folders(in: Place()).map(\.name) == ["2026"])
        #expect(one.folders(in: Place()).first?.count == 3, "a folder counts the files in its folders too")
        #expect(names(one.files(in: Place())) == ["logo.png"], "a hidden file is not shown")
        #expect(one.crumbs(Place()).isEmpty)
    }

    @Test func aFolderShowsItsFilesInTheOrderAPersonReadsThem() {
        let place = one.folders(in: Place())[0].place
        #expect(names(one.files(in: place)) == ["b9.jpg", "b10.jpg"])
        #expect(one.crumbs(place).map(\.title) == ["All", "2026"])
        let trip = one.folders(in: place)[0].place
        #expect(one.crumbs(trip).map(\.title) == ["All", "2026", "trip"])
        #expect(one.crumbs(trip)[1].place == place)
    }

    @Test func aFilterListsEveryFolderBelowAsOne() {
        #expect(one.folders(in: Place(), filter: .images).isEmpty)
        #expect(names(one.files(in: Place(), filter: .images)) == ["b9.jpg", "b10.jpg", "logo.png"])
        #expect(names(one.files(in: Place(), filter: .documents)) == ["guide.pdf"])
        #expect(names(one.files(in: Place(), filter: .unused)) == ["b9.jpg", "b10.jpg", "guide.pdf"])
    }

    @Test func severalTargetsAreTheFirstLevel() {
        let shelf = MediaShelf([asset("public/images/a.png"), asset(key: "blog/2026/c.png")], targets: [images, cdn])
        #expect(shelf.folders(in: Place()).map(\.name) == ["images", "cdn"])
        #expect(shelf.files(in: Place()).isEmpty)
        let bucket = Place(target: "cdn")
        #expect(shelf.folders(in: bucket).map(\.name) == ["2026"], "the bucket's folder before its date is its root")
        #expect(shelf.crumbs(Place(target: "cdn", folders: ["2026"])).map(\.title) == ["All", "cdn", "2026"])
        #expect(shelf.files(in: Place(), filter: .images).count == 2)
        #expect(shelf.facts(shelf.files[1]).hasSuffix("cdn"))
    }

    @Test func aFileGoesToTheFolderThatIsOpen() throws {
        let shelf = MediaShelf([asset("public/images/2026/a.png")], targets: [images, cdn])
        let first = try #require(shelf.destination(Place()))
        #expect(first.target.name == "images" && first.folder == "", "the site's first target is its default")
        let folder = try #require(shelf.destination(Place(target: "images", folders: ["2026"])))
        #expect(MediaShelf.describe(folder.target, folder: folder.folder) == "public/images/2026")
        let dated = try #require(shelf.destination(Place(target: "cdn", folders: ["2025"])))
        #expect(dated.target.name == "cdn" && dated.folder == "", "the date decides the folder")
        #expect(MediaShelf([], targets: []).destination(Place()) == nil)
    }

    @Test func aFolderThatBecameEmptyIsLeft() {
        let place = Place(target: "images", folders: ["2026", "gone"])
        #expect(one.nearest(place) == Place(target: "images", folders: ["2026"]))
        #expect(one.nearest(Place(target: "old", folders: ["x"])) == Place())
    }

    @Test func deletingSaysWhichPostsLoseTheFile() {
        let file = asset("public/images/a.png")
        let uses = ["posts/hello.md", "posts/trip/index.md"].map { MediaUsage(collection: "posts", path: $0, draft: "") }
        #expect(
            MediaShelf.deleteMessage(file, uses: uses)
                == "These posts lose it: hello, trip. It leaves the published site at once, and stays in the site's history.")
        #expect(MediaShelf.deleteMessage(file, uses: []).hasPrefix("No post uses it, but a page or the theme might."))
        #expect(MediaShelf.deleteMessage(file, uses: nil).hasPrefix("The posts that use it couldn't be read."))
        #expect(MediaShelf.deleteMessage(asset(key: "blog/a.png"), uses: []).hasSuffix("can't be brought back."))
    }

    @Test func aBucketWithoutKeysSaysWhereToAddThem() {
        let statuses = [
            MediaTargetStatus(target: "cdn", complete: false, reason: "no storage"),
            MediaTargetStatus(target: "big", complete: false, reason: "too many"),
            MediaTargetStatus(target: "fine", complete: true, reason: ""),
        ]
        let notes = MediaShelf.notes(statuses, ready: ["big", "fine"])
        #expect(notes.count == 2 && notes[0].contains("Settings › Services") && notes[1] == "big: too many")
    }

    @Test func aPicturesNameLeadsBackToItsFile() throws {
        let file = asset(key: "blog/2026/a b&c.png")
        let source = try #require(SiteMedia.source(SiteMedia.pictureURL(file, site: UUID())))
        #expect(source.key == file.key && source.target == "cdn" && source.path.isEmpty)
        #expect(SiteMedia.source(URL(string: "https://example.com/?key=a")!) == nil)
    }

    @Test func aChangedAltTextIsNamedInTheChangesToPublish() {
        let name = "media/" + String(repeating: "a1", count: 32)
        #expect(ChangesToPublishSheet.title(name) == "Alt text")
        #expect(ChangesToPublishSheet.title("media/my-post") == "my-post")
    }

    @Test func onlyAFewPicturesAreReadAtATime() async throws {
        actor Count {
            var now = 0
            var most = 0
            func start() { now += 1; most = max(most, now) }
            func end() { now -= 1 }
        }
        let turns = Turns(2)
        let count = Count()
        try await withThrowingTaskGroup(of: Void.self) { group in
            for _ in 0..<10 {
                group.addTask {
                    try await turns.run {
                        await count.start()
                        try await Task.sleep(for: .milliseconds(5))
                        await count.end()
                    }
                }
            }
            try await group.waitForAll()
        }
        #expect(await count.most == 2)
    }
}
