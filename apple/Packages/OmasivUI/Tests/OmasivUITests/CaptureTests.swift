#if os(macOS)
    import AppKit
    import Carbon.HIToolbox
    import Foundation
    import OmasivInbox
    import OmasivKit
    import OmasivSync
    import Testing

    @testable import OmasivUI

    private let controlN = CaptureKey(code: UInt32(kVK_ANSI_N), modifiers: UInt32(controlKey), label: "N")
    private let commandJ = CaptureKey(code: UInt32(kVK_ANSI_J), modifiers: UInt32(cmdKey | optionKey), label: "J")

    @MainActor
    private final class FakeHotKeys: HotKeys {
        var onPress: () -> Void = {}
        var refused: [CaptureKey: HotKeyRefusal] = [:]
        private(set) var held: CaptureKey?

        func hold(_ key: CaptureKey) throws(HotKeyRefusal) {
            held = nil
            if let refusal = refused[key] { throw refusal }
            held = key
        }

        func letGo() { held = nil }
    }

    @MainActor
    private final class FakeWindow: CaptureWindow {
        private(set) var isOpen = false
        func show() { isOpen = true }
        func close() { isOpen = false }
    }

    @MainActor
    private final class FakeHost: CaptureHost {
        var refusal: OmasivError?
        private(set) var kept: [String] = []
        func addToScratchpad(_ text: String) throws -> Task<Void, Never> {
            if let refusal { throw refusal }
            kept.append(text)
            return Task {}
        }
    }

    @MainActor
    @Suite("The capture shortcut")
    struct CaptureTests {
        private let folder = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        private let hotKeys = FakeHotKeys()
        private let window = FakeWindow()
        private let host = FakeHost()

        private func desk() -> CaptureDesk {
            let desk = CaptureDesk(hotKeys: hotKeys, folder: folder)
            desk.host = host
            desk.start(window)
            return desk
        }

        @Test func thereIsNoKeyUntilOneIsRecorded() {
            let first = desk()
            #expect(first.key == nil && hotKeys.held == nil)
            first.startRecording()
            first.record(controlN)
            #expect(first.key == controlN && hotKeys.held == controlN && !first.isRecording)
            #expect(desk().key == controlN, "it is there at the next start")
        }

        @Test func aKeyNeedsCommandOrControl() {
            let desk = desk()
            desk.startRecording()
            desk.record(CaptureKey(code: 1, modifiers: UInt32(optionKey | shiftKey), label: "S"))
            #expect(desk.key == nil && hotKeys.held == nil)
            #expect(desk.isRecording && desk.keyProblem != nil, "the user can go on and press another")
        }

        @Test(arguments: [HotKeyRefusal.system, .taken])
        func aRefusedKeyLeavesTheOldOne(refusal: HotKeyRefusal) {
            let desk = desk()
            desk.record(controlN)
            hotKeys.refused[commandJ] = refusal
            desk.startRecording()
            desk.record(commandJ)
            #expect(desk.key == controlN && hotKeys.held == controlN && !desk.isRecording)
            #expect(desk.keyProblem?.contains("⌥⌘J") == true)
            desk.startRecording()
            #expect(desk.keyProblem == nil)
        }

        /// Pressing the old key again while recording must reach the settings page, and not open the window.
        @Test func theKeyRestsWhileAnotherIsRecorded() {
            let desk = desk()
            desk.record(controlN)
            desk.startRecording()
            #expect(hotKeys.held == nil)
            desk.stopRecording()
            #expect(hotKeys.held == controlN && desk.key == controlN)
        }

        @Test func aClearedKeyIsLetGo() {
            let first = desk()
            first.record(controlN)
            first.clear()
            #expect(first.key == nil && hotKeys.held == nil)
            #expect(desk().key == nil)
        }

        @Test func aKeyThatIsGoneAtTheStartSaysSo() {
            desk().record(controlN)
            hotKeys.refused[controlN] = .taken
            let next = desk()
            #expect(next.key == controlN && next.keyProblem != nil)
        }

        @Test func theTextGoesToTheScratchpadAndTheWindowCloses() {
            let desk = desk()
            hotKeys.onPress()
            #expect(window.isOpen)
            desk.text = "  a thought\n"
            desk.add()
            #expect(host.kept == ["a thought"] && desk.text.isEmpty && !window.isOpen)
            #expect(self.desk().text.isEmpty)
        }

        @Test func nothingIsAddedWithoutWords() {
            let desk = desk()
            hotKeys.onPress()
            desk.text = " \n "
            #expect(!desk.canAdd)
            desk.add()
            #expect(host.kept.isEmpty && window.isOpen)
        }

        @Test func aFailureKeepsTheWindowAndTheText() {
            let desk = desk()
            hotKeys.onPress()
            desk.text = "a thought"
            host.refusal = OmasivError(code: "x", message: "disk full")
            desk.add()
            #expect(window.isOpen && desk.text == "a thought" && desk.problem == "disk full")
            host.refusal = nil
            desk.add()
            #expect(desk.problem == nil && !window.isOpen)
        }

        @Test func closingKeepsTheTextAlsoOverAQuit() {
            let first = desk()
            hotKeys.onPress()
            first.text = "half a tho"
            first.close()
            #expect(!window.isOpen && first.text == "half a tho")
            #expect(desk().text == "half a tho")
        }

        @Test func aKeyIsShownAsTheMenusShowIt() {
            #expect(controlN.title == "⌃N" && commandJ.title == "⌥⌘J")
            let all = CaptureKey(code: 1, modifiers: UInt32(cmdKey | shiftKey | optionKey | controlKey), label: "S")
            #expect(all.title == "⌃⌥⇧⌘S")
            #expect(CaptureKey.label(code: kVK_Space, characters: " ") == "Space")
            #expect(CaptureKey.label(code: kVK_F5, characters: "\u{F708}") == "F5")
            #expect(CaptureKey.label(code: kVK_ANSI_N, characters: "n") == "N")
            #expect(CaptureKey.label(code: kVK_ANSI_N, characters: "") == nil)
        }
    }

    @MainActor
    @Suite("A capture on its way to the Library")
    struct CaptureToLibraryTests {
        private let notes = FakeNotes()
        private let keeper = FakeKeeper()
        private let inbox = ShareInbox(
            folder: FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true))

        @Test func itIsAddedToTheEndOfTheScratchpad() async throws {
            await keeper.set { $0.kept[.library] = RepositoryStatus(isSet: true) }
            await notes.set { $0.pad = sample("scratchpad", "r0", body: "before") }
            let model = await Device(repositories: keeper, notes: notes, inbox: inbox).launch()
            try await model.addToScratchpad("a thought").value
            #expect(await notes.pad.body == "before\n\na thought\n")
            #expect(inbox.all().isEmpty)
        }

        @Test func itWaitsForALibrary() async throws {
            let model = await Device(repositories: keeper, notes: notes, inbox: inbox).launch()
            try await model.addToScratchpad("a thought").value
            #expect(inbox.all().map(\.text) == ["a thought"])
        }

        @Test func aBuildWithoutAnInboxSaysSo() async {
            let model = await Device(repositories: keeper, notes: notes).launch()
            #expect(throws: OmasivError.self) { try model.addToScratchpad("a thought") }
        }

        /// The second comes after the first is saved, while the Library is still being read again.
        @Test func twoInARowAreBothAdded() async throws {
            await keeper.set { $0.kept[.library] = RepositoryStatus(isSet: true) }
            let model = await Device(repositories: keeper, notes: notes, inbox: inbox).launch()
            let first = try model.addToScratchpad("one")
            while !inbox.all().isEmpty { await Task.yield() }
            #expect(model.isTakingItems)
            let second = try model.addToScratchpad("two")
            await first.value
            await second.value
            #expect(await notes.pad.body == "one\n\ntwo\n")
            #expect(inbox.all().isEmpty)
        }

        /// The panel is made and never shown.
        @Test func thePanelFitsItsFormAndLeavesTheOtherAppInFront() async {
            let model = await Device(repositories: keeper, notes: notes, inbox: inbox).launch()
            let panel = CapturePanel(model: model).make(model)
            #expect(panel.styleMask.contains(.nonactivatingPanel) && panel.canBecomeKey && !panel.canBecomeMain)
            #expect(panel.collectionBehavior.contains([.canJoinAllSpaces, .fullScreenAuxiliary]))
            #expect(panel.frame.width == 500 && (240...300).contains(panel.frame.height), "\(panel.frame)")
        }
    }
#endif
