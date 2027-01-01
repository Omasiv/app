#if os(macOS)
    import AppKit
    import SwiftUI
    import Testing

    @testable import OmasivEditor

    /// The real text view of the Mac, in a window that is never shown.
    @Suite("Typing in the editor")
    @MainActor
    struct MarkdownTextViewTests {
        private final class Box { var text = "" }

        private let box = Box()
        private let controller = MarkdownEditorController()
        private let coordinator: MarkdownTextView.Coordinator
        private let view = MarkdownNSTextView(usingTextLayoutManager: true)
        private let window = NSWindow(
            contentRect: CGRect(x: 0, y: 0, width: 400, height: 300), styleMask: .titled, backing: .buffered,
            defer: true)

        init() {
            let body = NSFont.systemFont(ofSize: 13)
            let theme = EditorTheme(
                name: 1, body: body, headings: [.systemFont(ofSize: 20)],
                code: .monospacedSystemFont(ofSize: 12, weight: .regular), lineSpacing: 0, column: 720, text: .primary,
                muted: .secondary, accent: .blue, shade: .gray, page: .white)
            let box = box
            coordinator = MarkdownTextView(
                text: Binding(get: { box.text }, set: { box.text = $0 }), theme: theme, controller: controller
            ).makeCoordinator()
            view.isRichText = false
            view.allowsUndo = true
            view.delegate = coordinator
            view.controller = controller
            view.textStorage?.delegate = coordinator.edited
            controller.attach(view)
            window.isReleasedWhenClosed = false
            window.contentView = view
        }

        private var search: TextSearch { controller.search }

        /// The words that are lit, and the one that is lit most.
        private func lit() -> (all: [String], current: String?) {
            guard let storage = view.textStorage else { return ([], nil) }
            var all: [String] = []
            var (most, current): (CGFloat, String?) = (0.3, nil)
            storage.enumerateAttribute(.backgroundColor, in: NSRange(location: 0, length: storage.length)) { value, range, _ in
                guard let colour = value as? NSColor, colour != NSColor(Color.gray) else { return }
                let words = "\(range.location):" + (storage.string as NSString).substring(with: range)
                all.append(words)
                if colour.alphaComponent > most { (most, current) = (colour.alphaComponent, words) }
            }
            return (all, current)
        }

        private func searchable(_ text: String) {
            controller.restyle = { [coordinator, view] in view.textStorage.map(coordinator.styleAll) }
            controller.matchColor = .systemYellow
            type(text)
            view.setSelectedRange(NSRange(location: 0, length: 0))
            nextEvent()
        }

        @Test func theSearchLightsWhatItFindsAndTakesTheLightAway() {
            searchable("sync one Sync two sync")
            search.open()
            search.query = "sync"
            #expect(lit().all == ["0:sync", "9:Sync", "18:sync"] && lit().current == "0:sync")
            search.move(by: -1)
            #expect(search.current == 2 && lit().current == "18:sync")
            search.move(by: 1)
            #expect(search.current == 0)
            search.options = .matchCase
            #expect(lit().all == ["0:sync", "18:sync"])
            search.close()
            #expect(lit().all.isEmpty && search.matches.isEmpty)
            #expect(box.text == "sync one Sync two sync")
        }

        @Test func theSearchStartsFromTheSelectedWordsAndFollowsTheText() {
            searchable("red blue red blue")
            view.setSelectedRange(NSRange(location: 13, length: 4))
            search.open()
            #expect(search.query == "blue" && search.matches.count == 2 && search.current == 1)
            type(" blue")
            #expect(search.matches.count == 3 && lit().all.count == 3)
            view.string = ""
            search.textChanged()
            #expect(search.matches.isEmpty && search.current == nil)
        }

        /// The new words have the old ones in them, and are not found again at once.
        @Test func replaceGoesOnToTheNext() {
            searchable("a cat, a cat")
            search.open()
            search.query = "cat"
            search.replacement = "cats"
            search.replace()
            #expect(box.text == "a cats, a cat" && search.current == 1)
            search.replace()
            #expect(box.text == "a cats, a cats")
        }

        @Test func anExpressionPutsItsGroupsInWhatReplacesIt() {
            searchable("2026-12-31 and 2027-01-01")
            search.open()
            search.options = .expression
            search.query = #"(\d{4})-(\d\d)-(\d\d)\b"#
            search.replacement = "$3.$2.$1"
            search.replace()
            #expect(box.text == "31.12.2026 and 2027-01-01")
            search.replaceAll()
            #expect(box.text == "31.12.2026 and 01.01.2027")
            search.query = "(d"
            #expect(search.problem == .notAnExpression && search.matches.isEmpty && lit().all.isEmpty)
            // The same words, as they are.
            search.options = []
            #expect(search.problem == nil)
        }

        @Test func replaceAllIsSavedAndIsOneStepToUndo() {
            searchable("colour one **colour** two Colour.")
            search.open()
            search.query = "colour"
            search.replacement = "hue"
            search.replaceAll()
            #expect(box.text == "hue one **hue** two hue.")
            #expect(search.matches.isEmpty)
            view.undoManager?.undo()
            #expect(view.string == "colour one **colour** two Colour." && box.text == view.string)
            #expect(search.matches.count == 3)
        }

        @Test func leavingTheSearchSelectsTheMatch() {
            searchable("one two three")
            search.open()
            search.query = "two"
            #expect(!controller.hasSelection)
            search.returnToText()
            #expect(controller.selection == NSRange(location: 4, length: 3) && controller.isFocused)
        }

        /// The outline asks for a line while the preview is in the text's place.
        @Test func aLineAskedForBeforeTheTextIsThereIsShownThen() async {
            let controller = MarkdownEditorController()
            controller.reveal(line: 3)
            view.string = "one\ntwo\nthree"
            controller.attach(view)
            await withCheckedContinuation { done in DispatchQueue.main.async { done.resume() } }
            #expect(view.selectedRange().location == 8)
        }

        private func type(_ text: String, at place: Int? = nil) {
            let end = (view.string as NSString).length
            view.insertText(text, replacementRange: NSRange(location: place ?? end, length: 0))
        }

        /// Ends an event, as between two presses. The system puts all edits of one event in one step.
        private func nextEvent() { RunLoop.current.run(until: Date(timeIntervalSinceNow: 0.02)) }

        private func font(_ word: String) -> NSFont? {
            let place = (view.string as NSString).range(of: word).location
            return view.textStorage?.attribute(.font, at: place, effectiveRange: nil) as? NSFont
        }

        @Test func theControllerKnowsWhetherTheCursorIsInTheText() {
            window.makeFirstResponder(nil)
            #expect(!controller.isFocused)
            controller.focus()
            #expect(controller.isFocused)
            window.makeFirstResponder(nil)
            #expect(!controller.isFocused)
            controller.focus()
            view.removeFromSuperview()
            #expect(!controller.isFocused)
        }

        @Test func theSelectionIsKnown() {
            type("one two")
            #expect(!controller.hasSelection && controller.selection == NSRange(location: 7, length: 0))
            view.setSelectedRange(NSRange(location: 4, length: 3))
            #expect(controller.hasSelection && controller.selection == NSRange(location: 4, length: 3))
            type("", at: 0)
            view.setSelectedRange(NSRange(location: 0, length: 0))
            #expect(!controller.hasSelection)
        }

        @Test func theMenuOfSelectedTextStartsWithTheScreensAction() throws {
            final class Count { var runs = 0 }
            let count = Count()
            coordinator.view.actions = [EditorAction("Make a note", symbol: "note.text") { count.runs += 1 }]
            type("one two")
            let event = try #require(
                NSEvent.mouseEvent(
                    with: .rightMouseDown, location: .zero, modifierFlags: [], timestamp: 0, windowNumber: 0,
                    context: nil, eventNumber: 0, clickCount: 1, pressure: 1))
            func titles() -> [String]? {
                let menu = NSMenu()
                menu.addItem(withTitle: "Cut", action: nil, keyEquivalent: "")
                return coordinator.textView(view, menu: menu, for: event, at: 0)?.items.map(\.title)
            }
            #expect(titles() == ["Cut"])
            view.setSelectedRange(NSRange(location: 0, length: 3))
            #expect(titles() == ["Make a note", "", "Cut"])
            let menu = try #require(coordinator.textView(view, menu: NSMenu(), for: event, at: 0))
            menu.performActionForItem(at: 0)
            #expect(count.runs == 1)
        }

        @Test func typingIsStyledAndReported() throws {
            type("plain\n")
            type("# Big\n")
            type("last")
            #expect(box.text == "plain\n# Big\nlast")
            let body = try #require(font("plain"))
            #expect(try #require(font("Big")).pointSize > body.pointSize)
            #expect(font("last") == body, "a heading ends with its line")

            type("```\n", at: 0)
            #expect(font("Big")?.isFixedPitch == true, "an open block of code goes on to the end")
            view.insertText("", replacementRange: NSRange(location: 0, length: 4))
            #expect(font("Big")?.isFixedPitch == false && font("last") == body)
            #expect(box.text == "plain\n# Big\nlast" && view.textLayoutManager != nil)
        }

        @Test func aCommandIsOneStepToUndo() {
            type("one\ntwo")
            nextEvent()
            view.setSelectedRange(NSRange(location: 0, length: 7))
            controller.run(.bulletList)
            #expect(box.text == "- one\n- two" && controller.active == [.bulletList])
            nextEvent()
            controller.run(.bold)
            #expect(box.text == "- **one**\n- **two**")
            nextEvent()
            view.undoManager?.undo()
            #expect(box.text == "- one\n- two")
            view.undoManager?.undo()
            #expect(box.text == "one\ntwo" && view.string == box.text, "the app has what is on the screen")
            #expect(controller.active.isEmpty)
            view.undoManager?.redo()
            #expect(box.text == "- one\n- two")
        }

        @Test func returnStartsTheNextItem() {
            type("- one")
            view.doCommand(by: #selector(NSResponder.insertNewline(_:)))
            #expect(box.text == "- one\n- ")
            view.doCommand(by: #selector(NSResponder.insertNewline(_:)))
            #expect(box.text == "- one\n")
            view.doCommand(by: #selector(NSResponder.insertNewline(_:)))
            #expect(box.text == "- one\n\n")
        }
    }
#endif
