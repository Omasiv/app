import Foundation
import OmasivKit

/// A collection's rules, for the table on the Mac and the iPad and the list on the phone: its columns, filters and order,
/// as Pressroom's `content/list/query.ts` had them (ADR 0182, 0216).
enum EntryQuery {
    /// Where a post is: only in a draft so far, published with a draft, or published.
    enum State: String, CaseIterable, Identifiable, Comparable {
        case new = "New"
        case draft = "Draft"
        case published = "Published"
        var id: Self { self }

        static func < (a: Self, b: Self) -> Bool {
            allCases.firstIndex(of: a)! < allCases.firstIndex(of: b)!
        }
    }

    /// A field filter: the field holds the value (a list has it among its items), ignoring case.
    struct FieldFilter: Hashable, Identifiable {
        let name: String
        let value: String
        var id: String { name + "\u{0}" + value }
    }

    /// A date filter, counted back from today. A menu can't hold date pickers, so these stand in for Pressroom's From
    /// and To.
    enum Within: String, CaseIterable, Identifiable {
        case week = "Last 7 Days"
        case month = "Last 30 Days"
        case year = "This Year"
        var id: Self { self }

        /// The first day it keeps.
        func start(now: Date, calendar: Calendar) -> Date {
            let today = calendar.startOfDay(for: now)
            switch self {
            case .week: return calendar.date(byAdding: .day, value: -6, to: today)!
            case .month: return calendar.date(byAdding: .day, value: -29, to: today)!
            case .year: return calendar.dateInterval(of: .year, for: now)!.start
            }
        }
    }

    /// What the filter menu asks for. Empty is everything.
    struct Filters: Equatable {
        /// Matches the title, the slug or the view's search fields, ignoring case.
        var text = ""
        /// Any of these; empty is all.
        var states: Set<State> = []
        /// Every one must match.
        var fields: [FieldFilter] = []
        /// Dates compare by their day; a post with no date never matches.
        var within: Within?

        var isEmpty: Bool { self == Filters() }
    }

    /// The order the table is in: "title", "state", "date", "saved", or a field's name.
    struct Order: Equatable {
        var key: String
        var descending: Bool
    }

    static func state(_ e: EntrySummary) -> State {
        e.draftOnly ? .new : e.hasDraft ? .draft : .published
    }

    /// The columns after the title and state, in order. A collection whose settings list columns gets exactly those
    /// ("date" is the post's date). Otherwise it gets the tags field (else the first list field), then the date when the
    /// collection has a date field. Never the title or the state, which have their own columns.
    static func columns(view: ListView, fields: [FieldDefinition]) -> [String] {
        if !view.fields.isEmpty {
            return view.fields.filter { !["title", "state"].contains($0) }
        }
        var shown: [String] = []
        if let tags = fields.first(where: { $0.name == "tags" }) ?? fields.first(where: { $0.type == "list" }) {
            shown.append(tags.name)
        }
        if fields.contains(where: { ["date", "datetime"].contains($0.type) }) { shown.append("date") }
        return shown
    }

    /// A column's heading: its field's label, else its name.
    static func heading(_ name: String, fields: [FieldDefinition]) -> String {
        if name == "date" { return "Date" }
        let label = fields.first { $0.name == name }?.label ?? ""
        return label.isEmpty ? name.capitalized : label
    }

    /// A field's values in a row, as text. True reads "yes"; false and empty read as nothing.
    static func values(_ e: EntrySummary, _ name: String) -> [String] {
        (e.fields.first { $0.name == name }?.values ?? []).compactMap {
            $0 == "true" ? "yes" : $0 == "false" || $0.isEmpty ? nil : $0
        }
    }

    /// A cell's text: the field's values, comma-separated.
    static func cell(_ e: EntrySummary, _ name: String) -> String {
        values(e, name).joined(separator: ", ")
    }

    /// Whether a column may be sorted by: any, unless the view names the ones that may.
    static func isSortable(_ key: String, view: ListView) -> Bool {
        view.sort.isEmpty || view.sort.contains(key)
    }

    /// The order a list opens in: the view's default, else the title, A to Z, or the order the caller gives.
    static func opening(view: ListView, otherwise: Order = Order(key: "title", descending: false)) -> Order {
        view.defaultSort.isEmpty ? otherwise : Order(key: view.defaultSort, descending: view.defaultOrder == "desc")
    }

    /// What the phone's menu sorts by: the table's columns that may be sorted.
    static func sortKeys(view: ListView, columns: [String]) -> [String] {
        let fixed = ["title", "date", "state", "saved"]
        return (fixed + columns.filter { !fixed.contains($0) }).filter { isSortable($0, view: view) }
    }

    /// The order after a key is chosen in the menu: the one in use turns round, another starts in its natural order.
    static func choosing(_ key: String, from order: Order) -> Order {
        order.key == key
            ? Order(key: key, descending: !order.descending) : EntryColumn.order(EntryColumn(key: key), startingNew: true)
    }

    /// The columns' values as one line under a title in the phone's list; its date is elsewhere in the row.
    static func line(_ e: EntrySummary, columns: [String]) -> String {
        columns.filter { $0 != "date" }.map { cell(e, $0) }.filter { !$0.isEmpty }.joined(separator: " · ")
    }

    /// The values a field takes across the rows, most used first, then A to Z.
    static func choices(_ rows: [EntrySummary], _ name: String) -> [String] {
        var counts: [String: Int] = [:]
        for row in rows {
            for v in row.fields.first(where: { $0.name == name })?.values ?? [] { counts[v, default: 0] += 1 }
        }
        return counts.sorted { $0.value != $1.value ? $0.value > $1.value : $0.key < $1.key }.map(\.key)
    }

    /// The rows the filters keep, in the order asked for. A row with no value for the order's key goes last whichever
    /// way it runs; ties run newest first, then by title.
    static func apply(
        _ rows: [EntrySummary], filters f: Filters, order: Order, search: [String] = [], now: Date = Date(),
        calendar: Calendar = .current
    ) -> [EntrySummary] {
        let q = f.text.trimmed.lowercased()
        let kept = rows.filter { e in
            if !q.isEmpty, !e.title.lowercased().contains(q), !e.slug.lowercased().contains(q),
                !search.contains(where: { n in values(e, n).contains { $0.lowercased().contains(q) } })
            {
                return false
            }
            if !f.states.isEmpty, !f.states.contains(state(e)) { return false }
            for want in f.fields {
                let have = e.fields.first { $0.name == want.name }?.values ?? []
                if !have.contains(where: { $0.lowercased() == want.value.lowercased() }) { return false }
            }
            if let within = f.within {
                guard let day = EntryRow.date(e.date) else { return false }
                if calendar.startOfDay(for: day) < within.start(now: now, calendar: calendar) { return false }
            }
            return true
        }
        // What the row shows: a post with no title shows its slug.
        let title = { (e: EntrySummary) in (e.title.trimmed.isEmpty ? e.slug : e.title.trimmed).lowercased() }
        let byDate = { (a: EntrySummary, b: EntrySummary) -> Bool in
            if a.date == b.date { return title(a) < title(b) }
            if a.date.isEmpty { return false }
            if b.date.isEmpty { return true }
            return a.date > b.date
        }
        let value = { (e: EntrySummary) -> String? in
            switch order.key {
            case "title": return title(e)
            case "state": return String(State.allCases.firstIndex(of: state(e))!)
            case "date": return e.date.isEmpty ? nil : e.date
            case "saved": return e.editedAt.isEmpty ? nil : e.editedAt
            default:
                let text = cell(e, order.key).lowercased()
                return text.isEmpty ? nil : text
            }
        }
        return kept.sorted { a, b in
            switch (value(a), value(b)) {
            case (nil, nil): return byDate(a, b)
            case (nil, _): return false
            case (_, nil): return true
            case (let x?, let y?):
                if x == y { return byDate(a, b) }
                return order.descending ? x > y : x < y
            }
        }
    }

    /// The active filters in words, for the line under the table: "Draft · Tags: go · Last 7 Days".
    static func summary(_ f: Filters, fields: [FieldDefinition]) -> String {
        var parts = State.allCases.filter(f.states.contains).map(\.rawValue)
        parts += f.fields.map { "\(heading($0.name, fields: fields)): \($0.value)" }
        if let within = f.within { parts.append(within.rawValue) }
        return parts.joined(separator: " · ")
    }

    /// The fields worth filtering by: the columns first, then any other field the posts have a value for; never the
    /// title or the date.
    static func filterable(_ rows: [EntrySummary], fields: [FieldDefinition], columns: [String]) -> [String] {
        let used = Set(rows.flatMap { $0.fields.map(\.name) })
        let rest = fields.map(\.name).filter { used.contains($0) && !columns.contains($0) }
        return (columns.filter(used.contains) + rest).filter { !["title", "date"].contains($0) }
    }

    /// The file a row is, as the table shows it under the title: the folder's name for a page bundle.
    static func fileName(_ e: EntrySummary) -> String {
        let parts = e.ref.path.split(separator: "/")
        guard let last = parts.last else { return e.ref.path }
        if ["index.md", "_index.md"].contains(String(last)), parts.count > 1 { return parts[parts.count - 2] + "/" }
        return String(last)
    }
}
