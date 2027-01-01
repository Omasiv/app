import CryptoKit
import Foundation
import OmasivKit

/// Where Spotlight, a shortcut or a widget leads.
enum SystemPlace: Equatable {
    case item(CommandPalette.Choice)
    case newPost(site: UUID, collection: String)
    /// The Scratchpad with the cursor in it, and the rest of what a widget leads to (ADR 0285).
    case scratchpad, newNote
    case reader(ReaderPlace, post: PostID?)
}

/// Something of the user's that the system can find and open: a note, a link, a map, a site or a post. Spotlight and the
/// Open shortcut are both made from it (ADR 0283, 0284).
public struct SystemItem: Identifiable, Hashable, Sendable {
    /// What it is and where, such as "note/<id>". The system keeps it, so it must not change.
    public let id: String
    public let title: String
    /// One line under the title.
    public let detail: String
    public let symbol: String
    /// Its words, besides the title.
    var text = ""
    var keywords: [String] = []
    var changed: Date?
    /// A post with a draft on this device.
    var isDraft = false

    /// Goes up when the index is given something else of each item, so that all of them are sent again.
    private static let version = "2"

    /// Tells whether the index has it as it is now, without keeping its words.
    var digest: String {
        let parts = [Self.version, title, detail, text, changed.map { "\($0.timeIntervalSince1970)" } ?? ""] + keywords
        var hash = SHA256()
        for part in parts {
            let data = Data(part.utf8)
            hash.update(data: Data("\(data.count):".utf8))
            hash.update(data: data)
        }
        return hash.finalize().map { String(format: "%02x", $0) }.joined()
    }

    // MARK: Its id

    static func id(_ choice: CommandPalette.Choice) -> String? {
        switch choice {
        case .site(let id): "site/\(id.uuidString)"
        case .post(let site, let collection, let path): postPrefix(site) + "\(part(collection))/\(path)"
        case .library(.note(let id)): "note/\(id)"
        case .library(.link(let id)): "link/\(id)"
        case .library(.map(let id)): "map/\(id)"
        case .command, .library: nil
        }
    }

    static func postPrefix(_ site: UUID) -> String { "post/\(site.uuidString)/" }

    /// A collection's name without a slash.
    private static func part(_ name: String) -> String {
        name.addingPercentEncoding(withAllowedCharacters: .alphanumerics) ?? name
    }

    /// What the id opens. Nil for one that this version does not know.
    static func choice(_ id: String) -> CommandPalette.Choice? {
        let parts = id.split(separator: "/", maxSplits: 1).map(String.init)
        guard parts.count == 2 else { return nil }
        switch parts[0] {
        case "note": return .library(.note(parts[1]))
        case "link": return .library(.link(parts[1]))
        case "map": return .library(.map(parts[1]))
        case "site": return UUID(uuidString: parts[1]).map { .site($0) }
        case "post":
            let place = parts[1].split(separator: "/", maxSplits: 2).map(String.init)
            guard place.count == 3, let site = UUID(uuidString: place[0]), let name = place[1].removingPercentEncoding
            else { return nil }
            return .post(site: site, collection: name, path: place[2])
        default: return nil
        }
    }
}

/// Everything the system can find, and what could not be read: the starts of the ids of what is missing.
struct SystemItems: Sendable {
    var items: [SystemItem] = []
    var unread: [String] = []
}

extension SystemItem {
    init(_ note: Note) {
        let title = note.title.trimmed
        self.init(
            id: "note/\(note.id)", title: title.isEmpty ? NoteRow.untitled : title, detail: NoteRow.excerpt(note.body),
            symbol: LibrarySection.notes.symbol, text: note.body, keywords: note.tags, changed: Self.date(note.updated))
    }

    init(_ link: SavedItemSummary) {
        self.init(
            id: "link/\(link.id)", title: link.title.isEmpty ? link.url : link.title,
            detail: [link.site, link.note].filter { !$0.isEmpty }.joined(separator: " · "), symbol: "bookmark",
            text: link.note, keywords: URL(string: link.url)?.host().map { [$0] } ?? [], changed: Self.date(link.saved))
    }

    init(_ map: MapSummary) {
        let title = map.title.trimmed
        self.init(
            id: "map/\(map.id)", title: title.isEmpty ? MapRow.untitled : title, detail: "Map",
            symbol: LibrarySection.maps.symbol, changed: Self.date(map.updated))
    }

    init(_ site: Site) {
        self.init(id: "site/\(site.id.uuidString)", title: site.name, detail: site.host, symbol: "square.stack")
    }

    static func posts(_ all: [CollectionEntries], of site: Site) -> [SystemItem] {
        all.flatMap { one -> [SystemItem] in
            let label = one.collection.label.isEmpty ? one.collection.name : one.collection.label
            return one.entries.compactMap { entry -> SystemItem? in
                // A draft deletes it.
                guard entry.pending.isEmpty,
                    let id = id(.post(site: site.id, collection: one.collection.name, path: entry.ref.path))
                else { return nil }
                return SystemItem(
                    id: id, title: entry.title,
                    detail: ((entry.hasDraft ? ["Draft"] : []) + [label, site.name]).joined(separator: " · "),
                    symbol: "doc.text", keywords: entry.fields.filter { one.tagFields.contains($0.name) }.flatMap(\.values),
                    changed: date(entry.editedAt) ?? date(entry.date), isDraft: entry.hasDraft)
            }
        }
    }

    private static func date(_ text: String) -> Date? { try? Date(text, strategy: .iso8601) }
}
