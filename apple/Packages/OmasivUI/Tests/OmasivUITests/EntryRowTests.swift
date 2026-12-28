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
}

@Suite("Taking a post off the list")
struct EntryRemovalTests {
    private func removal(draft: Bool = false, only: Bool = false, pending: String = "") -> EntryRemoval {
        EntryRemoval(
            EntryRow(
                EntrySummary(
                    ref: EntryRef(collection: "posts", path: "p/a.md"), slug: "a", title: "A", date: "", hasDraft: draft,
                    draftOnly: only, pending: pending, editedAt: "", fields: [])))
    }

    @Test func aRowOffersWhatItsStateAllows() {
        #expect(removal() == .delete)
        #expect(removal(draft: true) == .discard)
        #expect(removal(draft: true, only: true) == .discardNew)
        #expect(removal(draft: true, pending: "delete") == .keep)
    }

    @Test func aPostThatWasNeverPublishedIsSaidToGo() {
        #expect(EntryRemoval.discardNew.message.contains("never published"))
        #expect(!EntryRemoval.discard.message.contains("never published"))
    }
}

@Suite("A post's title")
@MainActor
struct PostTitleTests {
    private func entry(_ body: String, title: String) -> Entry {
        Entry(
            ref: EntryRef(collection: "posts", path: "p/a.md"), slug: "a", fieldsJSON: #"{"title":"\#(title)"}"#,
            keys: ["title"], body: body, format: "md", source: "published", base: "",
            readOnly: false, readOnlyReason: "", pending: "", locked: [])
    }

    @Test func theTitleIsTheFirstHeading() {
        #expect(SitePostView.withTitle(entry("\nHello.", title: "Owning")) == "# Owning\n\nHello.")
        #expect(SitePostView.withTitle(entry("# Mine\n\nHello.", title: "Owning")) == "# Mine\n\nHello.")
    }
}
