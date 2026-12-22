import SwiftUI
import Testing

@testable import OmasivUI

@Suite("A collection on the Mac and the iPad")
struct EntriesLayoutTests {
    @Test func aNewColumnStartsInItsNaturalOrderAndASecondClickTurnsIt() {
        #expect(EntryColumn.order(EntryColumn(key: "date"), startingNew: true) == .init(key: "date", descending: true))
        #expect(EntryColumn.order(EntryColumn(key: "saved"), startingNew: true).descending)
        #expect(EntryColumn.order(EntryColumn(key: "tags"), startingNew: true) == .init(key: "tags", descending: false))
        #expect(EntryColumn.order(EntryColumn(key: "date", order: .forward), startingNew: false).descending == false)
        #expect(EntryColumn.order(EntryColumn(key: "title", order: .reverse), startingNew: false).descending)
    }
}
