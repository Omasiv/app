import Foundation
import OmasivKit
import Testing

@testable import OmasivUI

@Suite("A collection's list")
struct EntryRowTests {
    private let now = try! Date("2026-12-21T12:00:00Z", strategy: .iso8601)
    private let utc = TimeZone(identifier: "UTC")!
    private let en = Locale(identifier: "en_GB")

    private func entry(
        _ path: String, title: String = "", date: String = "", edited: String = "", draft: Bool = false,
        only: Bool = false, pending: String = ""
    ) -> EntrySummary {
        EntrySummary(
            ref: EntryRef(collection: "posts", path: path), slug: (path as NSString).lastPathComponent, title: title,
            date: date, hasDraft: draft, draftOnly: only, pending: pending, editedAt: edited, fields: [])
    }

    @Test func aRowHasItsTitleDayAndBadge() {
        let row = EntryRow(
            entry("p/a.md", title: " Hello ", date: "2026-03-04", edited: "2026-12-20T09:00:00Z", draft: true),
            now: now, locale: en, timeZone: utc)
        #expect(row.title == "Hello" && row.day == "4 Mar" && row.edited == "Edited Yesterday" && row.badge == .draft)
        let same = EntryRow(entry("p/b.md", date: "2026-12-21", edited: "2026-12-21T10:00:00Z"), now: now, locale: en, timeZone: utc)
        #expect(same.title == "b.md" && same.day == "Today" && same.edited.isEmpty && same.badge == nil)
        #expect(EntryRow(entry("p/c.md", only: true), now: now).badge == .new)
        #expect(EntryRow(entry("p/d.md", draft: true, pending: "delete"), now: now).badge == .deleting)
        #expect(EntryRow(entry("p/e.md", date: "2024-01-02"), now: now, locale: en, timeZone: utc).day == "2 Jan 2024")
    }

    @Test func theListIsFilteredAndSorted() {
        let all = [
            entry("a", title: "Beta", date: "2026-01-02", edited: "2026-06-01T00:00:00Z"),
            entry("b", title: "alpha", date: "2026-05-01", edited: "2026-02-01T00:00:00Z", draft: true),
            entry("c", title: "Gamma", only: true),
        ]
        let paths = { (list: [EntrySummary]) in list.map(\.ref.path) }
        #expect(paths(EntryListing.apply(all, filter: .all, sort: .newest)) == ["b", "a", "c"])
        #expect(paths(EntryListing.apply(all, filter: .all, sort: .edited)) == ["a", "b", "c"])
        #expect(paths(EntryListing.apply(all, filter: .all, sort: .title)) == ["b", "a", "c"])
        #expect(paths(EntryListing.apply(all, filter: .drafts, sort: .newest)) == ["b", "c"])
        #expect(paths(EntryListing.apply(all, filter: .published, sort: .newest)) == ["b", "a"])
        #expect(paths(EntryListing.apply(all, filter: .all, sort: .newest, found: ["a", "c"])) == ["a", "c"])
    }
}

@Suite("A post's title")
@MainActor
struct PostTitleTests {
    private func entry(_ body: String, title: String) -> Entry {
        Entry(
            ref: EntryRef(collection: "posts", path: "p/a.md"), slug: "a", fieldsJSON: #"{"title":"\#(title)"}"#,
            keys: ["title"], body: body, format: "md", source: "published", base: "",
            readOnly: false, readOnlyReason: "", pending: "")
    }

    @Test func theTitleIsTheFirstHeading() {
        #expect(SitePostView.withTitle(entry("\nHello.", title: "Owning")) == "# Owning\n\nHello.")
        #expect(SitePostView.withTitle(entry("# Mine\n\nHello.", title: "Owning")) == "# Mine\n\nHello.")
    }
}
