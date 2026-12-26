import Foundation
import OmasivKit
import SwiftUI
import Testing

@testable import OmasivUI

@Suite("The command palette")
@MainActor
struct CommandPaletteTests {
    private func palette(_ typed: String = "") -> CommandPalette {
        let palette = CommandPalette(commands: [
            .init(command: .publish, isOfPage: true, shortcut: AppCommand.publish.shortcut),
            .init(command: .format(.bold), isOfPage: true, shortcut: nil),
            .init(command: .newPost, isOfPage: false, shortcut: nil),
            .init(command: .newNote, isOfPage: false, shortcut: nil),
            .init(command: .library, isOfPage: false, shortcut: nil),
        ])
        palette.typed = typed
        return palette
    }

    private var content: CommandPalette.Content {
        func note(_ id: String, _ title: String) -> Note {
            Note(id: id, title: title, revision: "", tags: [], created: "", updated: "", body: "publish")
        }
        return CommandPalette.Content(
            notes: [note("a", "Publishing checklist"), note("b", "Bread")],
            maps: [MapSummary(id: "m", title: "How to publish", nodes: 1, updated: "")])
    }

    private func titles(_ palette: CommandPalette) -> [String: [String]] {
        Dictionary(uniqueKeysWithValues: palette.groups(content).map { ($0.title, $0.rows.map(\.title)) })
    }

    @Test func beforeTypingItShowsWhatThePageCanDoFirst() {
        let groups = palette().groups(content)
        #expect(groups.map(\.title) == ["This Page", "Commands", "Go To"])
        #expect(groups[0].rows.map(\.title) == ["Publish…"])
    }

    @Test func wordsFindCommandsAndTheLibrarysTitles() {
        let found = titles(palette("pub"))
        #expect(found == ["Commands": ["Publish…"], "Notes": ["Publishing checklist"], "Maps": ["How to publish"]])
        #expect(titles(palette("nn"))["Commands"] == ["New Note"])
        #expect(titles(palette("bold"))["Commands"] == ["Bold"])
        #expect(titles(palette("lib"))["Go To"] == ["Library"])
    }

    @Test func aSignNarrowsIt() {
        let commands = palette("> new")
        #expect(titles(commands) == ["Commands": ["New Post", "New Note"]])
        #expect(commands.posts.words.isEmpty)
        #expect(palette("@").groups(content).isEmpty)
        #expect(palette("travel").posts.words == "travel")
    }

    @Test func looseLettersHaveToMakeSense() throws {
        #expect(CommandPalette.score("xyz", in: "New Note") == nil)
        #expect(CommandPalette.score("eoe", in: "New Note") == nil)
        #expect(CommandPalette.score("éd", in: "Edit") != nil)
        let start = try #require(CommandPalette.score("not", in: "Notes"))
        let word = try #require(CommandPalette.score("not", in: "New Note"))
        let inside = try #require(CommandPalette.score("ote", in: "Notes"))
        let loose = try #require(CommandPalette.score("nn", in: "New Note"))
        #expect(start > word && word > inside && inside > loose)
    }

    @Test func theArrowsGoRoundAndTypingStartsAgain() {
        let palette = palette("new")
        let groups = palette.groups(content)
        #expect(palette.current(in: groups)?.title == "New Post")
        palette.move(by: 1, in: groups)
        #expect(palette.current(in: groups)?.title == "New Note")
        palette.move(by: 1, in: groups)
        #expect(palette.current(in: groups)?.title == "New Post")
        palette.move(by: -1, in: groups)
        #expect(palette.current(in: groups)?.title == "New Note")
        palette.typed = "new "
        palette.typed = "new p"
        #expect(palette.current(in: palette.groups(content))?.title == "New Post")
    }

    @Test func itOpensWithWhatCanBeDoneAndGivesTheTextItsCursorBack() {
        let board = MenuBoard()
        var ran: [String] = []
        let app = MenuBoard.Offer()
        app.actions = [.palette: { board.togglePalette() }, .sites: { ran.append("sites") }]
        board.put(app, level: .app)
        let post = MenuBoard.Offer()
        post.actions = [
            .format(.bold): { ran.append("bold") }, .returnToText: { ran.append("text") }, .publish: { ran.append("publish") },
        ]
        board.put(post, level: .post)

        board.run(.palette)
        #expect(board.palette?.commands.map(\.command) == [.publish, .sites, .format(.bold)])
        #expect(board.palette?.commands.map(\.isOfPage) == [true, false, true])
        // Typing in the palette takes the cursor out of the text.
        post.actions = [.publish: { ran.append("publish") }]
        board.put(post, level: .post)
        board.choose(.command(.format(.bold))) { _ in }
        #expect(board.palette == nil && ran == ["bold"])

        post.actions[.returnToText] = { ran.append("text") }
        board.put(post, level: .post)
        board.run(.palette)
        board.run(.palette)
        #expect(board.palette == nil && ran == ["bold", "text"])

        board.run(.palette)
        board.run(.sites)
        #expect(board.palette == nil && ran == ["bold", "text", "sites"])
        var opened: CommandPalette.Choice?
        board.run(.palette)
        board.choose(.library(.note("a"))) { opened = $0 }
        #expect(opened == .library(.note("a")))
    }

    @Test func commandKIsLinkInTheTextAndThePaletteElsewhere() {
        let board = MenuBoard()
        #expect(board.shortcut(for: .palette)?.signs == "⌘K")
        #expect(board.shortcut(for: .format(.link)) == nil)
        let post = MenuBoard.Offer()
        post.actions = [.returnToText: {}]
        board.put(post, level: .post)
        #expect(board.shortcut(for: .palette)?.signs == "⇧⌘K")
        #expect(board.shortcut(for: .format(.link))?.signs == "⌘K")
    }
}
