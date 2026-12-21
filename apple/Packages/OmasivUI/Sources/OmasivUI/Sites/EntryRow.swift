import Foundation
import OmasivKit

/// A post in a collection's list, ready to show (ADR 0178).
struct EntryRow: Equatable, Identifiable {
    enum Badge: String, Equatable {
        case draft = "Draft"
        case new = "New"
        case deleting = "Deleting"
    }

    let id: String
    let title: String
    let day: String
    /// When it was last edited, only when that is another day than its date.
    let edited: String
    let badge: Badge?

    init(_ entry: EntrySummary, now: Date = Date(), locale: Locale = .current, timeZone: TimeZone = .current) {
        id = entry.ref.path
        title = entry.title.trimmed.isEmpty ? entry.slug : entry.title.trimmed
        let date = Self.date(entry.date)
        let edit = Self.date(entry.editedAt)
        day = date.map { Self.day($0, now: now, locale: locale, timeZone: timeZone) } ?? ""
        var calendar = Calendar.current
        calendar.timeZone = timeZone
        if let edit, date.map({ !calendar.isDate($0, inSameDayAs: edit) }) ?? true {
            edited = "Edited " + Self.day(edit, now: now, locale: locale, timeZone: timeZone)
        } else {
            edited = ""
        }
        badge =
            entry.pending == "delete" ? .deleting : entry.draftOnly ? .new : entry.hasDraft ? .draft : nil
    }

    /// A date as a site writes it: a whole ISO 8601 time, or only the day.
    static func date(_ text: String) -> Date? {
        let text = text.trimmed
        guard !text.isEmpty else { return nil }
        if let full = try? Date(text, strategy: .iso8601) { return full }
        let dayOnly = Date.ISO8601FormatStyle(timeZone: .gmt).year().month().day()
        return try? Date(String(text.prefix(10)), strategy: dayOnly)
    }

    static func day(_ date: Date, now: Date, locale: Locale, timeZone: TimeZone) -> String {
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
}

/// How a collection's list is ordered.
enum EntrySort: String, CaseIterable, Identifiable {
    case newest = "Newest First"
    case edited = "Recently Edited"
    case title = "Title A–Z"
    var id: Self { self }
}

/// Which posts a collection's list shows.
enum EntryFilter: String, CaseIterable, Identifiable {
    case all = "All"
    case drafts = "Drafts"
    case published = "Published"
    var id: Self { self }
}

enum EntryListing {
    /// The entries to show: those `found` by a search when there is one, then filtered and sorted. Undated posts go last.
    static func apply(
        _ entries: [EntrySummary], filter: EntryFilter, sort: EntrySort, found: Set<String>? = nil
    ) -> [EntrySummary] {
        let kept = entries.filter { entry in
            if let found, !found.contains(entry.ref.path) { return false }
            switch filter {
            case .all: return true
            case .drafts: return entry.hasDraft || entry.draftOnly
            case .published: return !entry.draftOnly
            }
        }
        let title = { (e: EntrySummary) in e.title.trimmed.isEmpty ? e.slug : e.title.trimmed }
        switch sort {
        case .title:
            return kept.sorted { title($0).localizedStandardCompare(title($1)) == .orderedAscending }
        case .newest, .edited:
            let key = { (e: EntrySummary) in EntryRow.date(sort == .newest ? e.date : e.editedAt) }
            return kept.sorted { a, b in
                switch (key(a), key(b)) {
                case (let x?, let y?): return x != y ? x > y : title(a) < title(b)
                case (.some, nil): return true
                case (nil, .some): return false
                case (nil, nil): return title(a).localizedStandardCompare(title(b)) == .orderedAscending
                }
            }
        }
    }
}
