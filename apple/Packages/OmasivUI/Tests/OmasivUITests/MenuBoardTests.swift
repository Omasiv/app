import Foundation
import OmasivEditor
import SwiftUI
import Testing

@testable import OmasivUI

@Suite("The menus")
@MainActor
struct MenuBoardTests {
    private func offer(_ actions: MenuBoard.Actions) -> MenuBoard.Offer {
        let offer = MenuBoard.Offer()
        offer.actions = actions
        return offer
    }

    @Test func whatNobodyOffersIsGreyedOut() {
        let board = MenuBoard()
        #expect(!board.canRun(.publish))
        let post = offer([.publish: {}])
        board.put(post, level: .post)
        #expect(board.canRun(.publish))
        #expect(!board.canRun(.delete))
        board.withdraw(post)
        #expect(!board.canRun(.publish))
    }

    @Test func thePageFurthestInRunsTheCommand() {
        let board = MenuBoard()
        var ran: [String] = []
        // The page is there before the app's own offer, and stays first when the app's changes.
        let page = offer([.newPost: { ran.append("page") }])
        let app = offer([.newPost: { ran.append("app") }])
        board.put(page, level: .page)
        board.put(app, level: .app)
        board.run(.newPost)
        board.put(app, level: .app)
        board.run(.newPost)
        board.withdraw(page)
        board.run(.newPost)
        #expect(ran == ["page", "page", "app"])
    }

    @Test func anOfferRunsWhatThePageShowsNow() {
        let board = MenuBoard()
        var ran = ""
        let page = offer([.refresh: { ran = "first" }])
        board.put(page, level: .page)
        page.actions = [.refresh: { ran = "second" }]
        board.run(.refresh)
        #expect(ran == "second")
    }

    @Test func nothingRunsUnderASheet() {
        let board = MenuBoard()
        var ran = false
        board.put(offer([.sites: { ran = true }]), level: .app)
        board.isUnderSheet = true
        #expect(!board.canRun(.sites))
        board.run(.sites)
        #expect(!ran)
    }

    @Test func oneKeyIsFocusModeInAPostAndSearchElsewhere() {
        let board = MenuBoard()
        board.put(offer([.searchSites: {}]), level: .app)
        #expect(board.canRun(.searchSites))
        #expect(board.shortcut(for: .searchSites) != nil)
        #expect(board.shortcut(for: .focusMode) == nil)
        let post = offer([.focusMode: {}])
        board.put(post, level: .post)
        #expect(!board.canRun(.searchSites))
        #expect(board.shortcut(for: .searchSites) == nil)
        #expect(board.shortcut(for: .focusMode) != nil)
    }

    @Test func noTwoItemsHaveTheSameKey() {
        for offered in [[:], [AppCommand.focusMode: {}], [.returnToText: {}], [.focusMode: {}, .returnToText: {}]] as [MenuBoard.Actions] {
            let board = MenuBoard()
            board.put(offer(offered), level: .post)
            let keys = AppCommand.all.compactMap(board.shortcut)
            #expect(keys.count == Set(keys).count)
        }
    }

    @Test func commandKIsThePaletteAlsoInTheText() {
        let board = MenuBoard()
        #expect(board.shortcut(for: .palette) == KeyboardShortcut("k"))
        board.put(offer([.returnToText: {}, .format(.link): {}]), level: .post)
        #expect(board.shortcut(for: .palette) == KeyboardShortcut("k"))
        #expect(board.shortcut(for: .format(.link)) == KeyboardShortcut("k", modifiers: [.command, .shift]))
    }

    @Test func formatsAreOnlyForTheText() {
        #expect(MenuBoard.formatting(MarkdownEditorController()).isEmpty)
    }

    @Test func aRequestStartsFromItsList() {
        #expect(MenuBoard.Request.newNote.section == .notes)
        #expect(MenuBoard.Request.scratchpad.section == .notes)
        #expect(MenuBoard.Request.saveLink.section == .links)
        #expect(MenuBoard.Request.newMap.section == .maps)
        #expect(MenuBoard.Request.newPost(site: UUID(), collection: "blog").section == nil)
    }
}
