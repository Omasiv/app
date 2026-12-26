import OmasivKit
import Testing

@testable import OmasivUI

@Suite("A post's history, rename and duplicate")
@MainActor
struct PostHistoryTests {
    @Test func changedLinesShowWithTheLinesRoundThem() {
        let old = "a\nb\nc\nd\ne\nf"
        #expect(PostChanges.lines(from: old, to: old).isEmpty)
        #expect(
            PostChanges.lines(from: old, to: "a\nb\nc\nd\nE\nf\ng", context: 1)
                == [.gap(3), .same("d"), .removed("e"), .added("E"), .same("f"), .added("g")])
        #expect(PostChanges.lines(from: "", to: "x") == [.removed(""), .added("x")])
        #expect(PostChanges.lines(from: "x\ny\nz\nw", to: "y\nz\nw", context: 1) == [.removed("x"), .same("y"), .gap(2)])
    }

    @Test func changedFieldsLeaveTheTextOut() {
        let found = PostChanges.fields(
            from: ["title": "A", "tags": ["x"], "body": "1", "same": 1], to: ["title": "B", "date": "2026", "body": "2", "same": 1])
        #expect(
            found == [
                .init(name: "date", was: "", now: "2026"), .init(name: "tags", was: "x", now: ""),
                .init(name: "title", was: "A", now: "B"),
            ])
    }

    @Test func aRevisionIsNamedByItsDateAndFirstLine() {
        let revision = Revision(rev: "r", message: "Fix it\n\nMore", author: "A", when: "2026-12-03T09:12:00Z")
        #expect(PostHistorySheet.summary(revision) == "Fix it" && PostHistorySheet.when(revision) != revision.when)
        #expect(PostHistorySheet.when(Revision(rev: "r", message: "", author: "", when: "soon")) == "soon")
    }

    @Test func theNameStartsFromThePost() {
        #expect(PostNameSheet.startingName(.rename, slug: "hello", path: "p/hello.md") == "hello")
        #expect(PostNameSheet.startingName(.duplicate, slug: "hello", path: "p/hello.md") == "hello-copy")
        // A post made since the page opened.
        #expect(PostNameSheet.startingName(.duplicate, slug: "", path: "p/2026-01-02-new.md") == "new-copy")
    }

    @Test func aRenameNeedsAChangeAndANameAPlaceInAFile() {
        #expect(!PostNameSheet.canGo(.rename, name: "Hello", from: "hello", movesCollection: false))
        #expect(PostNameSheet.canGo(.rename, name: "hello", from: "hello", movesCollection: true))
        #expect(PostNameSheet.canGo(.rename, name: "Hi", from: "hello", movesCollection: false))
        #expect(!PostNameSheet.canGo(.duplicate, name: " !! ", from: "hello-copy", movesCollection: false))
        #expect(PostNameSheet.canGo(.duplicate, name: "hello-copy", from: "hello-copy", movesCollection: false))
    }

    @Test func aDiscardedRenameGoesBackToTheOldPost() {
        #expect(PostActions.renamedFrom(["p/new.md", "p/old.md"], path: "p/new.md") == "p/old.md")
        #expect(PostActions.renamedFrom(["p/new.md", "media/a.png"], path: "p/new.md") == nil)
    }
}
