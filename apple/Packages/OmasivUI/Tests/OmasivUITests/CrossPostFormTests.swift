import Foundation
import OmasivKit
import OmasivSync
import Testing

@testable import OmasivUI

struct CrossPostFormTests {
    @Test func eachServicesSettingsComeBackAsTheyWent() {
        let bluesky = BlueskySettings(
            did: "did:plc:x", url: "https://s.example", key: "bluesky",
            collections: [BlueskyCollection(name: "posts", post: "auto", url: "/p/{slug}/", template: "{title}", linkCard: false)])
        #expect(CrossPostForm(bluesky).bluesky == bluesky.collections)
        let fedi = [FediverseCollection(name: "notes", post: "explicit", url: "/n/{slug}/", template: "{url}", visibility: "unlisted")]
        #expect(
            CrossPostForm(FediverseSettings(acct: "me@x", instance: "x", url: "", key: "k", collections: fedi)).fediverse == fedi)
        let micro = [MicropubCollection(name: "posts", post: "off", url: "", template: "", title: true, tags: false)]
        #expect(CrossPostForm(MicropubSettings(endpoint: "e", url: "", key: "k", collections: micro)).micropub == micro)
        let dev = [DevtoCollection(name: "posts", post: "auto", url: "/b/{slug}", publish: true, tags: true, cover: false)]
        #expect(CrossPostForm(DevtoSettings(account: "me", url: "", key: "k", collections: dev)).devto == dev)
    }

    @Test func aDestinationsStateSaysWhatToDo() {
        #expect(CrossPostState(on: true, problem: "", hasAccount: true) == .on)
        #expect(CrossPostState(on: true, problem: "", hasAccount: false) == .signedOut)
        #expect(CrossPostState(on: false, problem: "", hasAccount: false) == .off)
        #expect(CrossPostState(on: true, problem: "bad file", hasAccount: true) == .fixNeeded)
    }

    @Test func theSummarySaysHowTheCollectionsPost() {
        var form = CrossPostForm(collections: [.init(name: "a", post: .auto), .init(name: "b", post: .explicit)])
        #expect(form.summary == "2 collections · some automatic")
        form.collections[1].post = .off
        #expect(form.summary == "1 collection · posts automatically")
        form.collections[0].post = .off
        #expect(form.summary == "No collection posts")
    }

    @Test func anAccountIsMatchedAsItsServiceNamesIt() {
        let fedi = SyncedServiceAccount(id: UUID(), service: "fediverse", identity: "Me@Example.social", label: "", updatedAt: Date())
        #expect(CrossPostForm.names(fedi, "me@example.social", for: .fediverse))
        let sky = SyncedServiceAccount(id: UUID(), service: "bluesky", identity: "did:plc:A", label: "", updatedAt: Date())
        #expect(!CrossPostForm.names(sky, "did:plc:a", for: .bluesky))
    }
}
