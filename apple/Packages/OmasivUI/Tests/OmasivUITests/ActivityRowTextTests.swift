import Foundation
import OmasivKit
import Testing

@testable import OmasivUI

@Suite("Activity row text")
struct ActivityRowTextTests {
    private func event(_ action: ActivityAction?, ok: Bool, message: String) -> ActivityEvent {
        ActivityEvent(kind: .sync, siteID: UUID(), siteName: "blog", ok: ok, message: message, action: action)
    }

    @Test(arguments: [
        (ActivityAction?.some(.add), "Added"),
        (.remove, "Removed from this device"),
        (.fetch, "Fetched"),
        (nil, "Added blog"),
    ])
    func aSuccessSaysWhatHappened(action: ActivityAction?, title: String) {
        let text = ActivityRowText(.event(event(action, ok: true, message: "Added blog")))
        #expect(text.title == title)
        #expect(text.siteName == "blog")
        #expect(text.error == nil)
    }

    @Test(arguments: [
        (ActivityAction?.some(.add), "Could not add"),
        (.remove, "Could not remove"),
        (.fetch, "Fetch failed"),
        (nil, "Sync failed"),
    ])
    func aFailureCarriesItsError(action: ActivityAction?, title: String) {
        let text = ActivityRowText(.event(event(action, ok: false, message: "offline")))
        #expect(text.title == title)
        #expect(text.siteName == "blog")
        #expect(text.error == "offline")
    }

    @Test func aRunSaysHowManyFetches() {
        let newest = event(.fetch, ok: true, message: "Fetched blog")
        let text = ActivityRowText(.run(siteName: "blog", count: 3, newest: newest))
        #expect(text.title == "Fetched 3 times")
        #expect(text.siteName == "blog")
        #expect(text.error == nil)
    }
}
