import Foundation
import OmasivInbox
import OmasivKit

/// A saved link as the Library's list shows it.
struct SavedRow: Equatable {
    let title: String
    /// The site, when it was saved, its highlights and whether a copy is missing.
    let details: String
    let note: String

    init(_ item: SavedItemSummary, now: Date = Date(), locale: Locale = .current, timeZone: TimeZone = .current) {
        title = item.title.isEmpty ? item.url : item.title
        note = item.note
        var parts = [item.site, Self.day(item.saved, now: now, locale: locale, timeZone: timeZone)]
        if item.highlights > 0 { parts.append(Self.count(item.highlights)) }
        if item.copy == "none" { parts.append("No copy") }
        details = parts.filter { !$0.isEmpty }.joined(separator: " · ")
    }

    /// Something from another app that is not saved yet (ADR 0139, 0140).
    init(_ item: SharedItem) {
        let name = item.title.isEmpty ? item.url : item.title
        let isPage = item.kind.readsPage
        title = isPage ? name : NoteRow.title(of: item.text)
        note = item.note.isEmpty && isPage ? item.text : item.note
        let kind =
            switch item.kind {
            case .link: ""
            case .quote: "Quote"
            case .note: "New note"
            case .scratchpad: "Scratchpad"
            }
        details = [URL(string: item.url)?.host() ?? "", kind, "Waiting"].filter { !$0.isEmpty }
            .joined(separator: " · ")
    }

    static func matching(_ items: [SharedItem], _ words: String) -> [SharedItem] {
        let words = words.trimmed
        guard !words.isEmpty else { return items }
        return items.filter { item in
            [item.title, item.url, item.text, item.note].contains { $0.localizedStandardContains(words) }
        }
    }

    static func count(_ highlights: Int64) -> String {
        highlights == 1 ? "1 highlight" : "\(highlights) highlights"
    }

    /// "Today", "Yesterday", then the date.
    static func day(_ saved: String, now: Date, locale: Locale = .current, timeZone: TimeZone = .current) -> String {
        guard let date = try? Date(saved, strategy: .iso8601) else { return "" }
        var calendar = Calendar.current
        calendar.timeZone = timeZone
        if calendar.isDate(date, inSameDayAs: now) { return "Today" }
        if let before = calendar.date(byAdding: .day, value: -1, to: now), calendar.isDate(date, inSameDayAs: before) {
            return "Yesterday"
        }
        var style = Date.FormatStyle(locale: locale, timeZone: timeZone).day().month(.abbreviated)
        if !calendar.isDate(date, equalTo: now, toGranularity: .year) { style = style.year() }
        return date.formatted(style)
    }

    /// The items whose title, site or note has the words. No words find everything.
    static func matching(_ items: [SavedItemSummary], _ words: String) -> [SavedItemSummary] {
        let words = words.trimmed
        guard !words.isEmpty else { return items }
        return items.filter { item in
            [item.title, item.site, item.note].contains { $0.localizedStandardContains(words) }
        }
    }

    /// An address that a browser opens. A saved page is someone else's text, so nothing else is followed.
    static func webURL(_ text: String) -> URL? {
        guard let url = URL(string: text), let scheme = url.scheme?.lowercased(), ["http", "https"].contains(scheme),
            url.host?.isEmpty == false
        else { return nil }
        return url
    }
}
