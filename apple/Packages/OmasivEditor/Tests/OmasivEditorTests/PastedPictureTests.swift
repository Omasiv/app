#if os(macOS)
    import AppKit
    import Testing

    @testable import OmasivEditor

    @Suite("Pasted and dropped pictures")
    @MainActor
    struct PastedPictureTests {
        private func board(_ fill: (NSPasteboard) -> Void) -> NSPasteboard {
            let board = NSPasteboard(name: .init("omasiv-test-\(UUID().uuidString)"))
            board.clearContents()
            fill(board)
            return board
        }

        private let png = Data([0x89, 0x50, 0x4E, 0x47, 1, 2, 3])

        @Test func aPictureAloneIsTaken() {
            let found = MarkdownNSTextView.pictures(in: board { $0.setData(png, forType: .png) })
            #expect(found == [png])
        }

        @Test func aPictureWithTextIsLeftAsText() {
            let found = MarkdownNSTextView.pictures(in: board {
                $0.declareTypes([.png, .string], owner: nil)
                $0.setData(png, forType: .png)
                $0.setString("words", forType: .string)
            })
            #expect(found.isEmpty)
        }

        @Test func filesAreTakenOnlyWhenAllArePictures() throws {
            let folder = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
            try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
            defer { try? FileManager.default.removeItem(at: folder) }
            let picture = folder.appendingPathComponent("a.png")
            let text = folder.appendingPathComponent("b.txt")
            try png.write(to: picture)
            try Data("hi".utf8).write(to: text)
            #expect(MarkdownNSTextView.pictures(in: board { $0.writeObjects([picture as NSURL]) }) == [png])
            #expect(MarkdownNSTextView.pictures(in: board { $0.writeObjects([picture as NSURL, text as NSURL]) }).isEmpty)
        }
    }
#endif

import Foundation
import Testing

@testable import OmasivEditor

@Suite("A placeholder swapped for its picture")
struct PlaceholderSwapTests {
    private let mark = "![Adding picture 1…]()"

    @Test func theLineReplacesThePlaceholderAndTheCursorMovesWithTheText() throws {
        let text = "a\n\n\(mark)\nmore"
        let cursor = (text as NSString).length
        let edit = try #require(MarkdownEditing.swap(mark, with: "![](pictures/x.png)", in: text, selection: NSRange(location: cursor, length: 0)))
        let result = (text as NSString).replacingCharacters(in: edit.range, with: edit.text)
        #expect(result == "a\n\n![](pictures/x.png)\nmore")
        #expect(edit.selection == NSRange(location: (result as NSString).length, length: 0))
    }

    @Test func aCursorBeforeThePlaceholderStays() throws {
        let edit = try #require(MarkdownEditing.swap(mark, with: "x", in: "ab\(mark)", selection: NSRange(location: 1, length: 0)))
        #expect(edit.selection == NSRange(location: 1, length: 0))
    }

    @Test func nothingTakesThePlaceholderAndItsLineBreakAway() throws {
        let text = "a\n\n\(mark)\nb"
        let edit = try #require(MarkdownEditing.swap(mark, with: "", in: text, selection: NSRange(location: 0, length: 0)))
        #expect((text as NSString).replacingCharacters(in: edit.range, with: edit.text) == "a\n\nb")
    }

    @Test func aMissingPlaceholderChangesNothing() {
        #expect(MarkdownEditing.swap(mark, with: "x", in: "abc", selection: NSRange(location: 0, length: 0)) == nil)
    }
}
