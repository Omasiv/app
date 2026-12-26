import OmasivEditor
import SwiftUI

#if os(iOS)
    import UIKit
#endif

/// What the menus can do in one window now (ADR 0236). Each page offers its commands while it is on screen; a command
/// nobody offers is greyed out.
@MainActor
@Observable
public final class MenuBoard {
    typealias Actions = [AppCommand: @MainActor () -> Void]

    /// Where an offer comes from. The one furthest in runs the command: a post's before its page's before the app's.
    enum Level: Int { case app, page, post }

    /// One page's offer. Its actions are replaced each time the page is drawn, so they never act on what it showed before.
    final class Offer {
        var actions: Actions = [:]
    }

    /// A page of the open site, in the Go menu.
    struct Page: Equatable, Identifiable {
        let destination: SitesHome.Destination
        let title: String
        let symbol: String
        var id: SitesHome.Destination { destination }
    }

    /// Something to start on a page that is being opened. The page takes it once it is there.
    enum Request: Hashable {
        case newPost(site: UUID, collection: String)
        case newNote, scratchpad, saveLink, newMap
        /// A note, a link or a map that the palette found (ADR 0237).
        case open(LibraryPlace)

        /// The Library's list it starts from; nil for a post.
        var section: LibrarySection? {
            switch self {
            case .newPost: nil
            case .newNote, .scratchpad: .notes
            case .saveLink: .links
            case .newMap: .maps
            case .open(.link): .links
            case .open(.note): .notes
            case .open(.map): .maps
            case .open(.picture): .media
            case .open(.post): nil
            }
        }
    }

    private struct Listed {
        let offer: Offer
        let level: Level
        let commands: Set<AppCommand>
    }

    private var listed: [Listed] = []
    var pages: [Page] = []
    var request: Request?
    /// The command palette while it is open (ADR 0237).
    private(set) var palette: CommandPalette?
    /// A sheet or a question is over the window, so nothing under it may change. Only the Mac tells.
    var isUnderSheet = false

    public init() {}

    func put(_ offer: Offer, level: Level) {
        let new = Listed(offer: offer, level: level, commands: Set(offer.actions.keys))
        if let at = listed.firstIndex(where: { $0.offer === offer }) { listed[at] = new } else { listed.append(new) }
    }

    func withdraw(_ offer: Offer) {
        listed.removeAll { $0.offer === offer }
    }

    /// The offer that runs the command: the furthest in, and the newest of two at the same level.
    private func source(of command: AppCommand) -> Listed? {
        var found: Listed?
        for one in listed where one.commands.contains(command) {
            if found.map({ one.level.rawValue >= $0.level.rawValue }) ?? true { found = one }
        }
        return found
    }

    /// The cursor is in an editor's text.
    var isInText: Bool { source(of: .returnToText) != nil }

    func canRun(_ command: AppCommand) -> Bool {
        guard !isUnderSheet, source(of: command) != nil else { return false }
        return command != .searchSites || source(of: .focusMode) == nil
    }

    func run(_ command: AppCommand) {
        guard canRun(command), !Self.hasSheet else { return }
        if command != .palette { palette = nil }
        source(of: command)?.offer.actions[command]?()
    }

    // MARK: The palette

    /// Opens the palette with what can be done now, or closes it.
    func togglePalette() {
        guard palette == nil else { return closePalette() }
        let commands = AppCommand.all.filter { $0 != .palette && canRun($0) }.map {
            CommandPalette.Command(
                command: $0, isOfPage: source(of: $0)?.level != .app, shortcut: shortcut(for: $0))
        }
        let text = source(of: .returnToText)?.offer.actions.filter { $0.key.isFormat || $0.key == .returnToText }
        palette = CommandPalette(commands: commands, textActions: text ?? [:])
    }

    /// Closes the palette, and puts the cursor back in the text if it was there.
    func closePalette() {
        let back = palette?.textActions[.returnToText]
        palette = nil
        back?()
    }

    /// Closes the palette and runs a row: a command here, anything else with `open`.
    func choose(_ choice: CommandPalette.Choice, else open: (CommandPalette.Choice) -> Void) {
        let text = palette?.textActions ?? [:]
        palette = nil
        guard case .command(let command) = choice else { return open(choice) }
        // A format puts the cursor back itself, and runs on what was selected.
        if let format = text[command] { format() } else { run(command) }
    }

    /// The command's key. ⇧⌘F is the post's focus mode where there is one, and the search elsewhere, so that two items never
    /// have the same key.
    ///
    /// ⌘K is Link while the cursor is in the text, and the palette elsewhere; in the text the palette has ⇧⌘K.
    func shortcut(for command: AppCommand) -> KeyboardShortcut? {
        Self.shortcut(for: command, focuses: source(of: .focusMode) != nil, isInText: isInText)
    }

    static func shortcut(for command: AppCommand, focuses: Bool, isInText: Bool) -> KeyboardShortcut? {
        switch command {
        case .focusMode: focuses ? command.shortcut : nil
        case .searchSites: focuses ? nil : command.shortcut
        case .format(.link): isInText ? command.shortcut : nil
        case .palette: isInText ? paletteInText : command.shortcut
        default: command.shortcut
        }
    }

    static let paletteInText = KeyboardShortcut("k", modifiers: [.command, .shift])

    /// On the iPhone and the iPad the menus' keys also work under a sheet, so it is looked for when a command runs.
    private static var hasSheet: Bool {
        #if os(iOS)
            UIApplication.shared.connectedScenes.contains {
                $0.activationState == .foregroundActive
                    && ($0 as? UIWindowScene)?.keyWindow?.rootViewController?.presentedViewController != nil
            }
        #else
            false
        #endif
    }

    /// The Format menu's commands, while the cursor is in the editor's text.
    static func formatting(_ editor: MarkdownEditorController) -> Actions {
        guard editor.isFocused else { return [:] }
        var actions: Actions = [.returnToText: { editor.focus() }]
        for command in MarkdownCommand.textKinds + MarkdownCommand.blockKinds {
            actions[.format(command)] = { editor.run(command) }
        }
        return actions
    }
}

extension View {
    /// Offers commands to the menus while the view is on screen. Leave out what can't be done now; it is greyed out.
    func offers(_ level: MenuBoard.Level, _ actions: MenuBoard.Actions) -> some View {
        modifier(Offers(level: level, actions: actions))
    }

    /// Greys the menus out while a sheet or a question is over the window.
    func minding(sheets board: MenuBoard) -> some View {
        #if os(macOS)
            onReceive(NotificationCenter.default.publisher(for: NSWindow.willBeginSheetNotification)) { _ in
                board.isUnderSheet = true
            }
            .onReceive(NotificationCenter.default.publisher(for: NSWindow.didEndSheetNotification)) { _ in
                // Once the window has let go of it. A sheet over a sheet leaves the first one open.
                Task { board.isUnderSheet = NSApplication.shared.windows.contains { $0.attachedSheet != nil } }
            }
        #else
            self
        #endif
    }
}

private struct Offers: ViewModifier {
    let level: MenuBoard.Level
    let actions: MenuBoard.Actions

    @Environment(MenuBoard.self) private var board: MenuBoard?
    @State private var offer = MenuBoard.Offer()
    @State private var isShown = false

    func body(content: Content) -> some View {
        offer.actions = actions
        return content
            .onAppear {
                isShown = true
                board?.put(offer, level: level)
            }
            .onDisappear {
                isShown = false
                board?.withdraw(offer)
            }
            // A page under another one, or in a tab that is not open, stays out.
            .onChange(of: Set(actions.keys)) { if isShown { board?.put(offer, level: level) } }
    }
}
