import Foundation
import OmasivKit
import Testing

@testable import OmasivUI

struct StandardSiteCardTests {
    private func entry(included: Bool, uri: String = "", mode: String = "all") -> StandardSiteEntry {
        StandardSiteEntry(on: true, mode: mode, included: included, uri: uri)
    }

    @Test func aPostIsWaitingRecordedNotYetInOrLeftOut() {
        let uri = "at://did:plc:x/site.standard.document/3k"
        #expect(StandardSiteCard.state(entry(included: true, uri: uri), waiting: "No sign-in") == .waiting("No sign-in"))
        #expect(StandardSiteCard.state(entry(included: true, uri: uri), waiting: nil) == .recorded)
        #expect(StandardSiteCard.state(entry(included: true), waiting: nil) == .notYet)
        #expect(StandardSiteCard.state(entry(included: false, mode: "explicit"), waiting: nil) == .leftOut)
        // A post left out has nothing waiting, whatever was noted before.
        #expect(StandardSiteCard.state(entry(included: false, uri: uri), waiting: "old") == .leftOut)
    }

    @Test func theMenuLeavesOutAnIncludedPostAndWritesARecordedOneAgain() {
        let uri = "at://did:plc:x/site.standard.document/3k"
        #expect(StandardSiteCard.menu(entry(included: true, uri: uri), waiting: nil) == [.retry, .exclude])
        #expect(StandardSiteCard.menu(entry(included: true, uri: uri), waiting: "x") == [.exclude])
        #expect(StandardSiteCard.menu(entry(included: false), waiting: nil).isEmpty)
    }

    @Test func aRecordWaitsWhenPendingOrSignedOut() {
        func outcome(_ state: String, _ detail: String = "") -> RecordOutcome {
            RecordOutcome(collection: "posts", path: "p.md", uri: "", state: state, detail: detail)
        }
        #expect(AppModel.recordWaiting(outcome("published")) == nil)
        #expect(AppModel.recordWaiting(outcome("deleted")) == nil)
        #expect(AppModel.recordWaiting(outcome("pending", "server down")) == "server down")
        #expect(AppModel.recordWaiting(outcome("signedOut"))?.contains("Bluesky") == true)
    }
}
