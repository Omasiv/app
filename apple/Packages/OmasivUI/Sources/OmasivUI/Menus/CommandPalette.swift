import Foundation
import Observation
import OmasivKit
import SwiftUI

/// The open command palette (ADR 0237): what is typed, what it finds, and the row that Return opens.
@MainActor
@Observable
final class CommandPalette {
    /// What a row opens or runs.
    enum Choice: Hashable {
        case command(AppCommand)
        case site(UUID)
        case post(site: UUID, collection: String, path: String)
        case library(LibraryPlace)
    }

    struct Row: Identifiable, Equatable {
        let choice: Choice
        let title: String
        var detail = ""
        let symbol: String
        var shortcut: KeyboardShortcut?
        var id: Choice { choice }
    }

    struct Group: Identifiable, Equatable {
        let title: String
        let rows: [Row]
        var id: String { title }
    }

    /// A command that could run when the palette opened.
    struct Command: Equatable {
        let command: AppCommand
        /// The page or the post on screen offers it, not the app.
        let isOfPage: Bool
        let shortcut: KeyboardShortcut?
    }

    /// The titles that can be found on this device.
    struct Content {
        var pages: [MenuBoard.Page] = []
        var sites: [Site] = []
        var notes: [Note] = []
        var links: [SavedItemSummary] = []
        var maps: [MapSummary] = []
    }

    /// Everything typed, with its sign.
    var typed = "" {
        didSet {
            guard typed != oldValue else { return }
            picked = nil
            posts.words = scope == .all ? words : ""
        }
    }
    /// The row picked with the arrows; the first one until then.
    private var picked: Choice?
    let commands: [Command]
    /// Text formats and going back to the text, as they were when the palette took the cursor out of it.
    @ObservationIgnored let textActions: MenuBoard.Actions
    let posts = SitesSearch()

    static let postLimit = 8
    private static let limit = 6

    init(commands: [Command], textActions: MenuBoard.Actions = [:]) {
        self.commands = commands
        self.textActions = textActions
    }

    enum Scope { case all, commands, sites }
    /// As in Pressroom: ">" is for commands, "@" for sites.
    var scope: Scope {
        switch typed.trimmed.first {
        case ">": .commands
        case "@": .sites
        default: .all
        }
    }
    var words: String {
        let text = typed.trimmed
        return scope == .all ? text : String(text.dropFirst()).trimmed
    }

    // MARK: What it finds

    func groups(_ content: Content) -> [Group] {
        let words = words
        var groups: [Group] = []
        func add(_ title: String, _ rows: [Row]) { if !rows.isEmpty { groups.append(Group(title: title, rows: rows)) } }

        let sites = Self.best(
            content.sites.map { Row(choice: .site($0.id), title: $0.name, detail: $0.host, symbol: "square.stack") }, for: words)
        switch scope {
        case .sites:
            add("Sites", sites)
        case .commands:
            add("Commands", Self.best(commands.map(Self.row), for: words))
        case .all where words.isEmpty:
            add("This Page", commands.filter { $0.isOfPage && !$0.command.isFormat }.map(Self.row))
            add("Commands", commands.filter { !$0.isOfPage && !$0.command.isPlace }.map(Self.row))
            add("Go To", places(content))
        case .all:
            add("Commands", Array(Self.best(commands.filter { !$0.command.isPlace }.map(Self.row), for: words).prefix(Self.limit)))
            add("Go To", Array((Self.best(places(content), for: words) + sites).prefix(Self.limit)))
            add("Posts", postRows(content.sites))
            add(
                "Notes",
                Self.named(
                    content.notes.map {
                        Row(
                            choice: .library(.note($0.id)), title: $0.title.trimmed.isEmpty ? NoteRow.untitled : $0.title,
                            symbol: LibrarySection.notes.symbol)
                    }, words))
            add(
                "Links",
                Self.named(
                    content.links.map {
                        Row(
                            choice: .library(.link($0.id)), title: $0.title.isEmpty ? $0.url : $0.title, detail: $0.site,
                            symbol: "bookmark")
                    }, words))
            add(
                "Maps",
                Self.named(
                    content.maps.map {
                        Row(
                            choice: .library(.map($0.id)), title: $0.title.trimmed.isEmpty ? MapRow.untitled : $0.title,
                            symbol: LibrarySection.maps.symbol)
                    }, words))
        }
        return groups
    }

    private static func row(_ one: Command) -> Row {
        Row(choice: .command(one.command), title: one.command.title, symbol: one.command.symbol, shortcut: one.shortcut)
    }

    /// The app's places, then the open site's pages.
    private func places(_ content: Content) -> [Row] {
        commands.filter(\.command.isPlace).map(Self.row)
            + content.pages.map { Row(choice: .command(.page($0.destination)), title: $0.title, symbol: $0.symbol) }
    }

    /// The posts for the words typed, not for the ones before.
    private func postRows(_ sites: [Site]) -> [Row] {
        guard !posts.isRunning, let hits = posts.page?.hits else { return [] }
        return hits.compactMap { hit in
            guard let site = UUID(uuidString: hit.siteID) else { return nil }
            return Row(
                choice: .post(site: site, collection: hit.hit.ref.collection, path: hit.hit.ref.path), title: hit.hit.title,
                detail: SitesSearch.place(hit, sites: sites), symbol: "doc.text")
        }
    }

    /// Titles that have every word.
    private static func named(_ rows: [Row], _ words: String) -> [Row] {
        let words = words.split(whereSeparator: \.isWhitespace)
        return Array(rows.filter { row in words.allSatisfy { row.title.localizedStandardContains($0) } }.prefix(limit))
    }

    /// Loose matches, best first. With no words, all of them as they are.
    private static func best(_ rows: [Row], for words: String) -> [Row] {
        guard !words.isEmpty else { return rows }
        var found: [(at: Int, score: Int, row: Row)] = []
        for (at, row) in rows.enumerated() {
            if let score = score(words, in: row.title) { found.append((at, score, row)) }
        }
        found.sort { $0.score == $1.score ? $0.at < $1.at : $0.score > $1.score }
        return found.map(\.row)
    }

    /// How well the letters fit a title they are in, in order: "nn" is in New Note. Nil when they are not. Whole runs come
    /// first, then letters that start words.
    static func score(_ words: String, in title: String) -> Int? {
        func plain(_ text: String) -> [Character] {
            Array(text.folding(options: [.caseInsensitive, .diacriticInsensitive], locale: nil))
        }
        let title = plain(title)
        let letters = plain(words).filter { !$0.isWhitespace }
        guard !letters.isEmpty, letters.count <= title.count else { return nil }
        func startsWord(_ at: Int) -> Bool { at == 0 || !title[at - 1].isLetter && !title[at - 1].isNumber }

        let run = plain(words)
        if let at = title.indices.first(where: { title[$0...].starts(with: run) && startsWord($0) }) {
            return at == 0 ? 1000 : 900
        }
        if title.indices.contains(where: { title[$0...].starts(with: run) }) { return 800 }

        // The best place for each letter, given the best places of the ones before it.
        var best = [Int?](repeating: nil, count: title.count)
        for (n, letter) in letters.enumerated() {
            var next = [Int?](repeating: nil, count: title.count)
            var before: Int?
            for at in title.indices {
                if title[at] == letter {
                    let own = startsWord(at) ? 10 : 1
                    if n == 0 {
                        next[at] = own
                    } else {
                        let beside = at > 0 ? best[at - 1].map { $0 + 5 } : nil
                        if let from = [before, beside].compactMap({ $0 }).max() { next[at] = from + own }
                    }
                }
                if let here = best[at] { before = max(before ?? here, here) }
            }
            best = next
        }
        guard let found = best.compactMap({ $0 }).max() else { return nil }
        // Letters scattered inside words are chance: on average each has to start a word or follow the one before it.
        return found >= letters.count * 5 ? found : nil
    }

    // MARK: Picking

    /// The row that Return opens: the picked one, or the first when it is gone.
    func current(in groups: [Group]) -> Row? {
        let rows = groups.flatMap(\.rows)
        return rows.first { $0.id == picked } ?? rows.first
    }

    /// Moves to the next row or the one before, round the ends.
    func move(by step: Int, in groups: [Group]) {
        let rows = groups.flatMap(\.rows)
        guard !rows.isEmpty else { return }
        let at = rows.firstIndex { $0.id == current(in: groups)?.id } ?? 0
        picked = rows[(at + step + rows.count) % rows.count].id
    }
}
