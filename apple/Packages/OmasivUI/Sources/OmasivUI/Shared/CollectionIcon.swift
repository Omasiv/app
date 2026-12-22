import SwiftUI

/// How the app draws a collection's sidebar icon (ADR 0203). The core names the icon; this is its SF Symbol and the
/// word a picker shows for it.
enum CollectionIcon {
    /// Drawn for a name the app does not know.
    static let fallback = "doc.text"

    private static let table: [String: (symbol: String, title: String)] = [
        "doc": ("doc.text", "Document"),
        "pen": ("pencil", "Writing"),
        "folder": ("folder", "Folder"),
        "briefcase": ("briefcase", "Work"),
        "note": ("note.text", "Note"),
        "clock": ("clock", "Clock"),
        "library": ("books.vertical", "Library"),
        "link": ("link", "Link"),
        "person": ("person", "Person"),
        "calendar": ("calendar", "Calendar"),
        "book": ("book", "Book"),
        "media": ("photo", "Pictures"),
        "code": ("chevron.left.forwardslash.chevron.right", "Code"),
        "quote": ("quote.opening", "Quote"),
        "tag": ("tag", "Tag"),
        "feed": ("dot.radiowaves.up.forward", "Feed"),
        "site": ("globe", "Website"),
    ]

    /// The SF Symbol for an icon name.
    nonisolated static func symbol(_ name: String) -> String { table[name]?.symbol ?? fallback }

    /// The word for an icon name; the name itself when the app does not know it.
    nonisolated static func title(_ name: String) -> String { table[name]?.title ?? name.capitalized }
}
