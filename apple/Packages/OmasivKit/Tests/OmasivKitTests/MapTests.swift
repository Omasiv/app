import Foundation
import Testing

@testable import OmasivKit

/// The real core, on this device only.
@Suite("Maps in the Library")
struct MapTests {
    private let client = SiteClient(
        dataDir: FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true),
        credentials: MemoryCredentialStore(), signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""))

    @Test func aMapIsMadeArrangedRefreshedAndDeleted() async throws {
        try await client.create(.library)
        let one = try await client.createNote(title: "One", body: "Text", tags: ["trip"])
        _ = try await client.createNote(title: "Two", body: "[One](\(one.id).md)", tags: [])
        let scope = MapScope(notes: true, saved: false, sites: [], tags: [], seeds: [])
        let made = try await client.createMap(MapNew(title: "Plan", purpose: "", scope: scope), sites: [])
        #expect(made.graph.nodes.count == 3 && made.graph.edges.count == 2, "two notes and a tag")
        #expect(made.graph.nodes.allSatisfy { !$0.hasPosition })
        #expect(Set(made.graph.nodes.map { "\($0.x) \($0.y)" }).count == 3, "each item has its own place")
        #expect(try await client.maps().maps.map(\.title) == ["Plan"])

        let key = "note:\(one.id)"
        let layout = MapLayout(positions: [MapPosition(key: key, x: 12.5, y: -4)], view: made.graph.view)
        let moved = try await client.saveMapLayout(made.id, revision: made.revision, layout: layout)
        let node = try #require(moved.graph.nodes.first { $0.key == key })
        #expect(node.hasPosition && node.x == 12.5 && node.y == -4)

        _ = try await client.createNote(title: "Three", body: "", tags: ["trip"])
        let fresh = try await client.refreshMap(made.id, sites: [])
        #expect(fresh.graph.nodes.count == 4)
        #expect(
            try await client.refreshMap(made.id, sites: []).revision == fresh.revision, "nothing new writes nothing")

        let empty = MapEdge(from: "", to: "", kind: "", reason: "", label: "")
        let idea = MapOp(
            name: "addNode", hasNode: true,
            node: MapNodeRow(key: "plan:a", type: "plan", title: "Idea", note: "", color: "", url: ""), hasEdge: false,
            edge: empty, key: "", newKey: "", text: "", hasPlace: true, x: 3, y: 4)
        let edited = try await client.editMap(made.id, revision: fresh.revision, ops: [idea])
        let drawn = try #require(edited.graph.nodes.first { $0.key == "plan:a" })
        #expect(drawn.manual && drawn.hasPosition && drawn.x == 3 && drawn.y == 4)

        let renders = try await client.renderMap(made.id)
        #expect(renders.svg.contains("<svg") && renders.mermaid.contains("flowchart") && renders.svgWarnings.isEmpty)

        let lost = Site(name: "Blog", url: "https://example.com/blog.git")
        let withSite = MapScope(
            notes: true, saved: false, sites: [MapSiteScope(site: lost.id.uuidString, collections: [])], tags: [],
            seeds: [])
        await #expect(throws: OmasivError.self, "the site has no clone here") {
            _ = try await client.updateMapScope(made.id, revision: edited.revision, scope: withSite, sites: [lost])
        }

        await #expect(throws: OmasivError.self) { try await client.deleteMap(made.id, revision: made.revision) }
        try await client.deleteMap(made.id, revision: edited.revision)
        #expect(try await client.maps().maps.isEmpty)
    }
}
