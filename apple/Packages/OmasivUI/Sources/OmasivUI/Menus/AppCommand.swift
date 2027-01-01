import OmasivEditor
import SwiftUI

/// Everything the menus can do (ADR 0236). A command is named and given its key here only; the page that can do it says so
/// with `offers`.
enum AppCommand: Hashable, Sendable {
    case settings
    case newPost, newNote, scratchpad, saveLink, newMap, addSite, sync
    case find, searchSites
    case format(MarkdownCommand)
    case focusMode, refresh
    case palette
    case sites, activity, library, reader
    /// A page of the open site.
    case page(SitesHome.Destination)
    case publish, history, rename, duplicate, copyToSite, discard, delete, openOnWeb
    /// The live preview's window, on the Mac (ADR 0267).
    case sitePreview
    /// Puts the cursor back in the text. In no menu: the palette does it when it closes.
    case returnToText

    var title: String {
        switch self {
        case .settings: "Settings…"
        case .newPost: "New Post"
        case .newNote: "New Note"
        case .scratchpad: "Open Scratchpad"
        case .saveLink: "Save Link…"
        case .newMap: "New Map…"
        case .addSite: "Add Site…"
        case .sync: "Sync Now"
        case .find: "Find…"
        case .searchSites: "Search All Sites"
        case .format(let command): command.title
        case .focusMode: "Focus Mode"
        case .refresh: "Refresh"
        case .palette: "Command Palette…"
        case .sites: "Sites"
        case .activity: "Activity"
        case .library: "Library"
        case .reader: "Reader"
        // Its title is the page's own, in `MenuBoard.pages`.
        case .page, .returnToText: ""
        case .publish: "Publish…"
        case .history: "History…"
        case .rename: "Rename or Move…"
        case .duplicate: "Duplicate…"
        case .copyToSite: "Copy to Another Site…"
        case .discard: "Discard Draft"
        case .delete: "Delete…"
        case .openOnWeb: "Open on the Web"
        case .sitePreview: "Site Preview"
        }
    }

    var symbol: String {
        switch self {
        case .settings: "gearshape"
        case .newPost: "square.and.pencil"
        case .newNote: "note.text.badge.plus"
        case .scratchpad: "note.text"
        case .saveLink: "bookmark"
        case .newMap: LibrarySection.maps.symbol
        case .addSite: "plus"
        case .sync: "arrow.triangle.2.circlepath"
        case .find: "text.magnifyingglass"
        case .searchSites: "magnifyingglass"
        case .format(let command): command.symbol
        case .focusMode: "scope"
        case .refresh: "arrow.clockwise"
        case .palette: "command"
        case .sites: "square.stack"
        case .activity: "clock.arrow.circlepath"
        case .library: "books.vertical"
        case .reader: "newspaper"
        case .page, .returnToText: ""
        case .publish: "arrow.up"
        case .history: "clock.arrow.circlepath"
        case .rename: "pencil"
        case .duplicate: "plus.square.on.square"
        case .copyToSite: "square.on.square.dashed"
        case .discard: "arrow.uturn.backward"
        case .delete: "trash"
        case .openOnWeb: "safari"
        case .sitePreview: "macwindow"
        }
    }

    var shortcut: KeyboardShortcut? {
        switch self {
        case .settings: KeyboardShortcut(",")
        case .newPost: KeyboardShortcut("n")
        case .newNote: KeyboardShortcut("n", modifiers: [.command, .shift])
        case .scratchpad: KeyboardShortcut("j", modifiers: [.command, .shift])
        case .saveLink: KeyboardShortcut("l", modifiers: [.command, .shift])
        case .sync: KeyboardShortcut("s", modifiers: [.command, .shift])
        case .find: KeyboardShortcut("f")
        // One key, two meanings: `MenuBoard.shortcut(for:)` gives it to the one that applies.
        case .searchSites, .focusMode: KeyboardShortcut("f", modifiers: [.command, .shift])
        case .format(let command):
            command.key.map {
                KeyboardShortcut(
                    KeyEquivalent(Character($0)), modifiers: command.isShifted ? [.command, .shift] : .command)
            }
        case .refresh: KeyboardShortcut("r")
        case .palette: KeyboardShortcut("k")
        case .sites: KeyboardShortcut("1")
        case .activity: KeyboardShortcut("2")
        case .library: KeyboardShortcut("3")
        case .reader: KeyboardShortcut("4")
        case .publish: KeyboardShortcut("p", modifiers: [.command, .shift])
        default: nil
        }
    }

    // The menus, in order. A nil is a line between two groups.
    static let file: [AppCommand?] = [
        .newPost, .newNote, .scratchpad, .saveLink, .newMap, .addSite, nil, .sync,
    ]
    static let text: [AppCommand?] = [
        .format(.bold), .format(.italic), .format(.link), .format(.strikethrough), .format(.code),
    ]
    static let blocks: [AppCommand?] = MarkdownCommand.blockKinds.map(AppCommand.format)
    static let view: [AppCommand?] = [.focusMode, .refresh]
    static let go: [AppCommand?] = [.palette, nil, .sites, .activity, .library, .reader]
    static let post: [AppCommand?] =
        [.publish, nil, .history, .rename, .duplicate, .copyToSite, nil, .discard, .delete, nil] + shown
    private static var shown: [AppCommand?] {
        #if os(macOS)
            [.sitePreview, .openOnWeb]
        #else
            [.openOnWeb]
        #endif
    }
    /// Every item, as the palette lists them. The open site's pages are in `MenuBoard.pages`.
    static let all: [AppCommand] =
        (post + view + file + [.find, .searchSites, .settings] + go + text + blocks).compactMap { $0 }

    var isPlace: Bool { [.sites, .activity, .library, .reader].contains(self) }
    var isFormat: Bool { if case .format = self { true } else { false } }
}
