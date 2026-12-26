import Foundation
import OmasivKit
import Testing

@testable import OmasivUI

@Suite("A collection's table")
struct EntryQueryTests {
    private let utc: Calendar = {
        var c = Calendar(identifier: .gregorian)
        c.timeZone = TimeZone(identifier: "UTC")!
        return c
    }()

    private func entry(
        _ path: String, title: String, date: String = "", edited: String = "", draft: Bool = false, only: Bool = false,
        fields: [String: [String]] = [:]
    ) -> EntrySummary {
        EntrySummary(
            ref: EntryRef(collection: "posts", path: path), slug: (path as NSString).deletingPathExtension, title: title,
            date: date, hasDraft: draft, draftOnly: only, pending: "", editedAt: edited,
            fields: fields.sorted { $0.key < $1.key }.map { FieldValue(name: $0.key, values: $0.value) })
    }

    private func view(fields: [String] = [], sort: [String] = [], search: [String] = [], by: String = "", order: String = "")
        -> ListView
    {
        ListView(fields: fields, sort: sort, search: search, defaultSort: by, defaultOrder: order)
    }

    @Test func theColumnsAreTheViewsFieldsElseTheTags() {
        let fields = [
            FieldDefinition(name: "title", type: "string"), FieldDefinition(name: "topics", type: "list", of: "string"),
            FieldDefinition(name: "tags", type: "list", of: "string"),
        ]
        #expect(EntryQuery.columns(view: view(fields: ["title", "state", "topics"]), fields: fields) == ["topics"])
        #expect(EntryQuery.columns(view: view(), fields: fields) == ["tags"])
        #expect(EntryQuery.columns(view: view(), fields: Array(fields.prefix(2))) == ["topics"])
        #expect(EntryQuery.columns(view: view(), fields: [fields[0]]).isEmpty)
        #expect(EntryQuery.heading("date", fields: fields) == "Date")
    }

    @Test func theDateShowsWhenTheCollectionHasOneOrItsSettingsListIt() {
        let dated = [FieldDefinition(name: "tags", type: "list", of: "string"), FieldDefinition(name: "pubDate", type: "datetime")]
        let undated = [FieldDefinition(name: "tags", type: "list", of: "string")]
        #expect(EntryQuery.columns(view: view(), fields: dated) == ["tags", "date"])
        #expect(EntryQuery.columns(view: view(), fields: undated) == ["tags"])
        // Settings that list columns are followed exactly, in their order.
        #expect(EntryQuery.columns(view: view(fields: ["tags"]), fields: dated) == ["tags"])
        #expect(EntryQuery.columns(view: view(fields: ["date", "tags"]), fields: undated) == ["date", "tags"])
    }

    @Test func cellsSayYesForTrueAndNothingForFalse() {
        let e = entry("a.md", title: "A", fields: ["tags": ["go", "swift"], "featured": ["true"], "hidden": ["false"]])
        #expect(EntryQuery.cell(e, "tags") == "go, swift")
        #expect(EntryQuery.cell(e, "featured") == "yes" && EntryQuery.cell(e, "hidden").isEmpty)
        #expect(EntryQuery.cell(e, "missing").isEmpty)
    }

    @Test func theViewSetsTheOpeningOrderAndWhatSorts() {
        #expect(EntryQuery.opening(view: view()) == .init(key: "title", descending: false))
        #expect(EntryQuery.opening(view: view(by: "date", order: "desc")) == .init(key: "date", descending: true))
        #expect(EntryQuery.isSortable("tags", view: view()))
        #expect(!EntryQuery.isSortable("tags", view: view(sort: ["title"])))
    }

    @Test func thePhonesListSortsByWhatTheSettingsAllow() {
        let newest = EntryQuery.Order(key: "date", descending: true)
        #expect(EntryQuery.opening(view: view(), otherwise: newest) == newest)
        #expect(EntryQuery.opening(view: view(by: "title"), otherwise: newest) == .init(key: "title", descending: false))
        #expect(
            EntryQuery.sortKeys(view: view(), columns: ["tags", "date"]) == ["title", "date", "state", "saved", "tags"])
        #expect(EntryQuery.sortKeys(view: view(sort: ["tags", "title"]), columns: ["tags"]) == ["title", "tags"])
        // The one in use turns round; another starts newest first or A to Z.
        #expect(EntryQuery.choosing("date", from: newest) == .init(key: "date", descending: false))
        #expect(EntryQuery.choosing("saved", from: newest) == .init(key: "saved", descending: true))
        #expect(EntryQuery.choosing("tags", from: newest) == .init(key: "tags", descending: false))
    }

    @Test func aRowOnThePhoneHasTheColumnsValuesButNotTheDate() {
        let post = entry("a.md", title: "A", date: "2026-01-02", fields: ["tags": ["go", "swift"], "mood": [], "pinned": ["true"]])
        #expect(EntryQuery.line(post, columns: ["tags", "date", "mood", "pinned"]) == "go, swift · yes")
        #expect(EntryQuery.line(post, columns: ["date"]).isEmpty)
    }

    @Test func aPostWithNoTitleSortsByTheSlugItShows() {
        let posts = [entry("m.md", title: ""), entry("z.md", title: "Alpha"), entry("b.md", title: "Zed")]
        let sorted = EntryQuery.apply(posts, filters: .init(), order: .init(key: "title", descending: false))
        #expect(sorted.map(\.ref.path) == ["z.md", "m.md", "b.md"])
    }

    @Test func filtersMatchTextStatesFieldsAndDates() {
        let rows = [
            entry("hello.md", title: "Hello", date: "2026-03-04", fields: ["tags": ["Go"]]),
            entry("draft.md", title: "Second", date: "2026-05-01", draft: true, fields: ["tags": ["swift", "go"]]),
            entry("new.md", title: "Third", only: true, fields: ["series": ["Notes"]]),
        ]
        let titles = { (f: EntryQuery.Filters, search: [String]) in
            EntryQuery.apply(rows, filters: f, order: .init(key: "title", descending: false), search: search, calendar: utc)
                .map(\.title)
        }
        #expect(titles(.init(text: "hel"), []) == ["Hello"])
        #expect(titles(.init(text: "DRAFT"), []) == ["Second"])  // the slug
        #expect(titles(.init(text: "notes"), []).isEmpty)
        #expect(titles(.init(text: "notes"), ["series"]) == ["Third"])
        #expect(titles(.init(states: [.new, .draft]), []) == ["Second", "Third"])
        #expect(titles(.init(fields: [.init(name: "tags", value: "go")]), []) == ["Hello", "Second"])
        #expect(
            titles(.init(fields: [.init(name: "tags", value: "go"), .init(name: "tags", value: "swift")]), []) == ["Second"])
    }

    @Test func dateFiltersCountBackFromToday() {
        let rows = [
            entry("a.md", title: "Old", date: "2025-12-31"), entry("b.md", title: "Month", date: "2026-04-20"),
            entry("c.md", title: "Week", date: "2026-05-12"), entry("d.md", title: "Undated"),
        ]
        let now = try! Date("2026-05-14T12:00:00Z", strategy: .iso8601)
        let titles = { (w: EntryQuery.Within) in
            EntryQuery.apply(
                rows, filters: .init(within: w), order: .init(key: "title", descending: false), now: now, calendar: utc
            ).map(\.title)
        }
        #expect(titles(.week) == ["Week"])
        #expect(titles(.month) == ["Month", "Week"])
        #expect(titles(.year) == ["Month", "Week"])
    }

    @Test func theSummaryNamesEachFilterAndFieldsAreOfferedOnce() {
        let fields = [FieldDefinition(name: "tags", label: "Tags", type: "list")]
        let f = EntryQuery.Filters(states: [.published, .draft], fields: [.init(name: "tags", value: "go")], within: .week)
        #expect(EntryQuery.summary(f, fields: fields) == "Draft · Published · Tags: go · Last 7 Days")
        let rows = [entry("a.md", title: "a", fields: ["tags": ["go"], "series": ["x"], "title": ["a"], "date": ["d"]])]
        #expect(EntryQuery.filterable(rows, fields: fields, columns: ["tags", "date"]) == ["tags"])
    }

    @Test func emptyValuesGoLastWhicheverWayItSorts() {
        let rows = [
            entry("a.md", title: "a", fields: ["tags": ["beta"]]),
            entry("b.md", title: "b"),
            entry("c.md", title: "c", fields: ["tags": ["alpha"]]),
        ]
        let order = { (key: String, desc: Bool) in
            EntryQuery.apply(rows, filters: .init(), order: .init(key: key, descending: desc)).map(\.title)
        }
        #expect(order("tags", false) == ["c", "a", "b"])
        #expect(order("tags", true) == ["a", "c", "b"])
        #expect(order("title", true) == ["c", "b", "a"])
    }

    @Test func datesSortNewestFirstAndStatesNewFirst() {
        let rows = [
            entry("a.md", title: "a", date: "2026-01-01"), entry("b.md", title: "b", date: "2026-06-01", draft: true),
            entry("c.md", title: "c", only: true),
        ]
        let order = { (key: String, desc: Bool) in
            EntryQuery.apply(rows, filters: .init(), order: .init(key: key, descending: desc)).map(\.title)
        }
        #expect(order("date", true) == ["b", "a", "c"])
        #expect(order("state", false) == ["c", "b", "a"])
    }

    @Test func choicesAreMostUsedFirstAndFileNamesShowBundles() {
        let rows = [
            entry("a.md", title: "a", fields: ["tags": ["go", "swift"]]), entry("b.md", title: "b", fields: ["tags": ["go"]]),
        ]
        #expect(EntryQuery.choices(rows, "tags") == ["go", "swift"])
        #expect(EntryQuery.fileName(entry("content/posts/trip/index.md", title: "t")) == "trip/")
        #expect(EntryQuery.fileName(entry("content/posts/a.md", title: "a")) == "a.md")
    }
}
