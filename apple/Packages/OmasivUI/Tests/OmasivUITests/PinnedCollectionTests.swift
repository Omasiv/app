import Foundation
import OmasivKit
import OmasivSync
import Testing

@testable import OmasivUI

@Suite("Pinned collections")
@MainActor
struct PinnedCollectionTests {
    private let dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true)
    private let site = UUID()

    private func makeModel() -> AppModel {
        AppModel(
            dataDir: dir, credentials: MemoryCredentialStore(),
            signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""), cloud: MemoryStateBacking(), namespace: "test")
    }

    private func pin(_ name: String, label: String = "", site other: UUID? = nil) -> CollectionPin {
        CollectionPin(siteID: other ?? site, collection: name, label: label.isEmpty ? name : label, icon: "")
    }

    private func collection(_ name: String, label: String) -> OmasivKit.Collection {
        OmasivKit.Collection(name: name, label: label, path: "", format: "", url: "", icon: "",
            view: ListView(fields: [], sort: [], search: [], defaultSort: "", defaultOrder: ""))
    }

    @Test func aPinIsKeptOnTheDeviceAndTakenAway() {
        let model = makeModel()
        model.togglePin(pin("posts"))
        model.togglePin(pin("notes"))
        #expect(makeModel().collectionPins.map(\.collection) == ["posts", "notes"])
        // The same collection under a new label is still the pinned one.
        #expect(model.isPinned(pin("posts", label: "Writing")))
        #expect(!model.isPinned(pin("posts", site: UUID())))
        model.togglePin(pin("posts", label: "Writing"))
        #expect(makeModel().collectionPins.map(\.collection) == ["notes"])
    }

    @Test func aPinOfASiteThatIsNotHereIsKeptButNotShown() {
        let model = makeModel()
        model.togglePin(pin("posts"))
        #expect(model.pinnedCollections.isEmpty && model.collectionPins.count == 1)
    }

    @Test func readingASiteBringsItsPinsUpToDate() {
        let model = makeModel()
        let elsewhere = pin("old", site: UUID())
        for pin in [pin("posts"), pin("old"), elsewhere] { model.togglePin(pin) }
        model.updatePins(of: site, with: [collection("posts", label: "Writing")])
        #expect(model.collectionPins == [pin("posts", label: "Writing"), elsewhere])
    }
}
