import Foundation
import Testing

@testable import OmasivEditor

@Suite("The slash menu")
struct SlashCommandTests {
    @Test func aSlashAtALineStartIsAQuery() throws {
        let text = "Intro\n  /hea"
        let found = try #require(SlashCommand.query(in: text, selection: NSRange(location: 12, length: 0)))
        #expect(found.range == NSRange(location: 8, length: 4) && found.query == "hea")
        #expect(SlashCommand.query(in: "a /b", selection: NSRange(location: 4, length: 0)) == nil)
        #expect(SlashCommand.query(in: "/usr/bin", selection: NSRange(location: 8, length: 0)) == nil)
        #expect(SlashCommand.query(in: "/", selection: NSRange(location: 1, length: 0))?.query == "")
    }

    @Test func neverInCode() {
        let text = "```\n/x\n```"
        #expect(SlashCommand.query(in: text, selection: NSRange(location: 6, length: 0)) == nil)
    }

    @Test func matchesNamesAndKeywords() {
        #expect(SlashCommand.matching("h2").map(\.name) == ["Heading 2"])
        #expect(SlashCommand.matching("todo").map(\.name) == ["To-do list"])
        #expect(SlashCommand.matching("li").map(\.name).contains("Link"))
        #expect(SlashCommand.matching("").count == SlashCommand.all.count)
        #expect(SlashCommand.matching("zzz").isEmpty)
        #expect(SlashCommand.matching("pdf", extra: [.picture, .file]) == [.file])
    }

    @Test func anInsertPutsTheCursorAtItsMark() throws {
        let code = try #require(SlashCommand.all.first { $0.name == "Code block" })
        let edit = code.edit(replacing: NSRange(location: 6, length: 3))
        #expect(edit.text == "```\n\n```" && edit.selection == NSRange(location: 10, length: 0))
        let link = try #require(SlashCommand.all.first { $0.name == "Link" })
        #expect(link.edit(replacing: NSRange(location: 0, length: 1)).selection.location == 1)
    }

    @Test func fromAMenuItTakesAnEmptyLineOrStartsOne() throws {
        let quote = try #require(SlashCommand.all.first { $0.name == "Quote" })
        let empty = quote.edit(in: "a\n\nb", selection: NSRange(location: 2, length: 0))
        #expect(empty.range == NSRange(location: 2, length: 0) && empty.text == "> ")
        let after = quote.edit(in: "abc\nd", selection: NSRange(location: 1, length: 0))
        #expect(after.range == NSRange(location: 3, length: 0) && after.text == "\n> ")
        #expect(after.selection.location == 6)
    }
}
