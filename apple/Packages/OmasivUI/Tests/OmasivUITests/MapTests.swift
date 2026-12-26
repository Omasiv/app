import CoreGraphics
import Foundation
import ImageIO
import OmasivKit
import OmasivSync
import SwiftUI
import Testing

@testable import OmasivUI

private func node(
    _ key: String, _ title: String = "", type: String = "note", at: CGPoint = .zero, saved: Bool = false,
    missing: Bool = false, url: String = "", manual: Bool = false
) -> MapGraphNode {
    MapGraphNode(
        key: key, type: type, title: title, note: "", color: "", url: url, missing: missing, manual: manual,
        hasPosition: saved, x: at.x, y: at.y)
}

private func edge(
    _ from: String, _ to: String, kind: String = "note-link", reason: String = "r", label: String = "",
    vanished: Bool = false
) -> MapGraphEdge {
    MapGraphEdge(
        from: from, to: to, kind: kind, reason: reason, label: label, manual: kind == "manual", annotated: false,
        vanished: vanished)
}

private func view(
    _ nodes: [MapGraphNode], _ edges: [MapGraphEdge] = [], revision: String = "r0", title: String = "Trip",
    truncated: Bool = false, hidden: [MapEdge] = []
) -> MapView {
    MapView(
        id: "m1", title: title, purpose: "", revision: revision, created: "", updated: "2026-12-20T10:00:00Z",
        scope: MapScope(notes: true, saved: true, sites: [], tags: [], seeds: []), exclusions: [], dismissed: [],
        annotations: [],
        graph: MapGraph(
            nodes: nodes, edges: edges, excluded: hidden, view: MapCanvas(x: 1, y: 2, zoom: 3), truncated: truncated,
            warnings: []), diagnostics: [])
}

/// One map, as the core keeps it: a write needs the newest revision.
actor FakeMaps: MapKeeper {
    var kept: MapView?
    var refreshed: MapView?
    var refusal: OmasivError?
    private(set) var saves: [MapLayout] = []
    private(set) var made: [MapNew] = []
    private(set) var scopes: [MapScope] = []
    private(set) var askedSites: [[String]] = []
    private(set) var edits: [[MapOp]] = []
    private var count = 0

    func set(_ change: @Sendable (isolated FakeMaps) -> Void) { change(self) }

    func maps() async throws -> MapList {
        MapList(
            maps: (kept.map { [$0] } ?? []).map {
                MapSummary(id: $0.id, title: $0.title, nodes: Int64($0.graph.nodes.count), updated: $0.updated)
            }, diagnostics: [])
    }
    func map(_ id: String) async throws -> MapView {
        guard let kept, kept.id == id else { throw OmasivError(code: "notFound", message: "gone") }
        return kept
    }
    func createMap(_ new: MapNew, sites: [Site]) async throws -> MapView {
        if let refusal { throw refusal }
        made.append(new)
        let made = view([], title: new.title)
        kept = made
        return made
    }
    func deleteMap(_ id: String, revision: String) async throws {
        guard try await map(id).revision == revision else { throw OmasivError(code: "stale", message: "changed") }
        kept = nil
    }
    func saveMapLayout(_ id: String, revision: String, layout: MapLayout) async throws -> MapView {
        let now = try await map(id)
        if let refusal { throw refusal }
        guard now.revision == revision else { throw OmasivError(code: "stale", message: "changed") }
        saves.append(layout)
        count += 1
        let places = Dictionary(uniqueKeysWithValues: layout.positions.map { ($0.key, CGPoint(x: $0.x, y: $0.y)) })
        let nodes = now.graph.nodes.map { old in
            places[old.key].map { node(old.key, old.title, type: old.type, at: $0, saved: true) } ?? old
        }
        let next = view(nodes, now.graph.edges, revision: "s\(count)")
        kept = next
        return next
    }
    func updateMapScope(_ id: String, revision: String, scope: MapScope, sites: [Site]) async throws -> MapView {
        if let refusal { throw refusal }
        guard try await map(id).revision == revision else { throw OmasivError(code: "stale", message: "changed") }
        scopes.append(scope)
        askedSites.append(sites.map(\.name))
        return try await map(id)
    }
    /// Only what the tests look at: new items and new lines.
    func editMap(_ id: String, revision: String, ops: [MapOp]) async throws -> MapView {
        let now = try await map(id)
        if let refusal { throw refusal }
        guard now.revision == revision else { throw OmasivError(code: "stale", message: "changed") }
        edits.append(ops)
        count += 1
        var (nodes, edges) = (now.graph.nodes, now.graph.edges)
        for op in ops {
            if op.name == "addNode" {
                let key = op.node.key.isEmpty ? "url:" + op.node.url : op.node.key
                nodes.append(
                    node(
                        key, op.node.title, type: op.node.type, at: CGPoint(x: op.x, y: op.y), saved: op.hasPlace,
                        url: op.node.url, manual: true))
            }
            if op.name == "draftPlan" {
                nodes = nodes.map { $0.key == op.key ? node(op.newKey, op.text, type: "Entry") : $0 }
            }
            if op.name == "addEdge" { edges.append(edge(op.edge.from, op.edge.to, kind: "manual", reason: "")) }
        }
        let next = view(nodes, edges, revision: "e\(count)")
        kept = next
        return next
    }
    func renderMap(_ id: String) async throws -> MapRenders {
        if let refusal { throw refusal }
        let title = try await map(id).title
        return MapRenders(svg: "<svg>\(title)", mermaid: "flowchart", svgWarnings: [], mermaidWarnings: [])
    }
    func refreshMap(_ id: String, sites: [Site]) async throws -> MapView {
        if let refreshed { kept = refreshed }
        return try await map(id)
    }
}

@Suite("What a map shows")
struct MapPictureTests {
    @Test func anItemSaysWhatItIsConnectedToAndWhy() throws {
        let picture = MapPicture(
            view(
                [
                    node("note:a", "Alpha"), node("note:b", "  "), node("tag:x", "trip", type: "tag"),
                    node("url:u", "https://www.example.com/a/", type: "url", url: "https://www.example.com/a/"),
                ],
                [
                    edge("note:a", "note:b"), edge("note:b", "note:a"), edge("note:a", "tag:x", kind: "tag"),
                    edge("note:a", "url:u", kind: "link", label: "The hotel", vanished: true),
                    edge("note:a", "note:gone"),
                ]))
        let alpha = try #require(picture.connections["note:a"])
        #expect(alpha.map(\.title) == ["#trip", "example.com/a", NoteRow.untitled])
        #expect(alpha[0].reasons == ["Has this tag"])
        #expect(alpha[1].reasons == ["The hotel (no longer in the text)"])
        #expect(alpha[2].reasons == ["Links to it", "Links here"], "both lines are told")
        #expect(picture.connections["tag:x"]?.first?.reasons == ["Tagged with this"])
        #expect(picture.lines.count == 4, "a line to something that is not on the map is not drawn")
        #expect(picture.order.first == "note:a")
        #expect(
            picture.spoken(try #require(picture.nodes["note:a"]))
                == "Alpha, note, connected to #trip, example.com/a, \(NoteRow.untitled)")
        #expect(picture.isConnected("tag:x", to: "note:a") && !picture.isConnected("tag:x", to: "note:b"))
    }

    @Test func onlyWhatIsThereOpens() {
        let picture = MapPicture(
            view([
                node("note:a", "A"), node("saved:s-1", "S", type: "saved", url: "https://example.com"),
                node("url:u", "https://example.com", type: "url", url: "https://example.com"),
                node("url:bad", "x", type: "url", url: "javascript:alert(1)"), node("tag:x", "x", type: "tag"),
                node("note:gone", "Gone", missing: true),
            ]))
        #expect(picture.nodes["note:a"]?.target == .place(.note("a")))
        #expect(picture.nodes["saved:s-1"]?.target == .place(.link("s-1")))
        #expect(picture.nodes["url:u"]?.target == .web(URL(string: "https://example.com")!))
        for key in ["url:bad", "tag:x", "note:gone"] { #expect(picture.nodes[key]?.target == nil) }
        #expect(MapPicture(view([], truncated: true)).notices.count == 1)
    }

    @Test func aPostSaysWhichSiteItIsIn() {
        let picture = MapPicture(view([node("entry:S1:posts/a.md", "A post", type: "entry"), node("note:a", "A")]))
        #expect(picture.nodes["entry:S1:posts/a.md"]?.siteID == "S1")
        #expect(picture.nodes["note:a"]?.siteID == nil)
    }

    @Test func aPostOpensInTheApp() {
        let picture = MapPicture(view([node("entry:S1:posts/a:b.md", "A post", type: "entry")]))
        guard case .place(.post(let site, let path, _)) = picture.nodes["entry:S1:posts/a:b.md"]?.target else {
            Issue.record("a post opens nothing")
            return
        }
        #expect(site == "S1" && path == "posts/a:b.md")
    }

    @Test func eachLineCanBeChangedByItself() throws {
        let picture = MapPicture(
            view(
                [node("note:a", "A"), node("note:b", "B"), node("plan:c", "C", type: "plan", manual: true)],
                [
                    edge("note:a", "note:b"), edge("note:a", "note:b", kind: "manual", label: "leads to"),
                    edge("note:a", "plan:c", kind: "link", label: "old", vanished: true),
                ],
                hidden: [
                    MapEdge(from: "note:b", to: "note:a", kind: "note-link", reason: "", label: ""),
                    MapEdge(from: "note:b", to: "note:gone", kind: "note-link", reason: "", label: ""),
                ]))
        let connections = try #require(picture.connections["note:a"])
        #expect(connections.map { $0.lines.map(\.isManual) } == [[false, true], [false]])
        #expect(
            connections.flatMap(\.lines).map { MapOp.takeAway($0).name } == [
                "excludeEdge", "removeEdge", "dismissEdge",
            ])
        #expect(picture.hidden.map(\.from) == ["note:b"], "a line that cannot show is not offered")
        #expect(picture.nodes["plan:c"]?.isManual == true && picture.nodes["plan:c"]?.target == nil)
    }

    @Test func onlyWhatIsNotOnTheMapIsOffered() {
        let notes = ["a", "b"].map {
            Note(
                id: $0, title: $0 == "b" ? " " : "Alpha", revision: "", tags: [], created: "", updated: "", body: "")
        }
        let picture = MapPicture(view([node("note:a")]))
        let all = MapAddition.choices(notes: notes, links: [], on: picture, words: "")
        #expect(all == [.item(key: "note:b", kind: .note, title: NoteRow.untitled, url: "")])
        #expect(MapAddition.choices(notes: notes, links: [], on: nil, words: "alph").count == 1)
        #expect(MapAddition.address(from: " example.com/a ") == "https://example.com/a")
        #expect(MapAddition.address(from: "a sauna") == nil && MapAddition.address(from: "ftp://example.com") == nil)
    }

    @Test func theFormKeepsWhatItDoesNotShow() {
        let old = MapScope(
            notes: false, saved: true, sites: [MapSiteScope(site: "gone", collections: ["b", "a"])], tags: ["x"],
            seeds: ["note:1"])
        var draft = MapDraft(old)
        #expect(draft.scope == old && !draft.isEmpty)
        draft.toggleSite("S1")
        draft.toggle("posts", in: "S1")
        draft.toggle("pages", in: "S1")
        draft.toggle("posts", in: "S1")
        #expect(draft.scope.sites.last == MapSiteScope(site: "S1", collections: ["pages"]))
        draft.toggleSite("gone")
        draft.toggleSite("S1")
        draft.links = false
        #expect(draft.scope.sites.isEmpty && draft.isEmpty)
        #expect(draft.scope.seeds == ["note:1"])
    }

    @Test func theCameraKeepsWhatIsUnderTheFingers() {
        var camera = MapCamera(scale: 0.5, origin: CGPoint(x: 30, y: -10))
        let finger = CGPoint(x: 120, y: 80)
        let under = camera.map(finger)
        camera.zoom(1.7, around: finger)
        #expect(abs(camera.screen(under).x - finger.x) < 0.001 && abs(camera.screen(under).y - finger.y) < 0.001)
        camera.zoom(1000, around: finger)
        #expect(camera.scale == MapCamera.scales.upperBound)
        let before = camera
        camera.zoom(0, around: finger)
        camera.zoom(.nan, around: finger)
        #expect(camera == before)
    }

    @Test func theWholeMapFits() {
        let size = CGSize(width: 390, height: 600)
        let points = [CGPoint(x: -900, y: 50), CGPoint(x: 1400, y: 700), CGPoint(x: 0, y: -800)]
        let camera = MapCamera.fitting(points, in: CGRect(origin: .zero, size: size))
        for point in points { #expect(CGRect(origin: .zero, size: size).contains(camera.screen(point))) }
        let one = MapCamera.fitting([CGPoint(x: 500, y: 500)], in: CGRect(origin: .zero, size: size))
        #expect(one.scale == 1 && one.screen(CGPoint(x: 500, y: 500)) == CGPoint(x: 195, y: 300))
        #expect(MapCamera.fitting([], in: CGRect(origin: .zero, size: size)) == MapCamera())
        let beside = CGRect(x: 300, y: 80, width: 500, height: 500)
        let besidePanel = MapCamera.fitting(points, in: beside)
        for point in points { #expect(beside.contains(besidePanel.screen(point)), "not under the list") }

        var moved = one
        moved.reveal(CGPoint(x: 500, y: 700), in: CGRect(x: 40, y: 40, width: 310, height: 300))
        #expect(moved.screen(CGPoint(x: 500, y: 700)) == CGPoint(x: 195, y: 340), "no further than it must")
    }

    @Test func theListHasAWidthOnlyBesideAnOpenItem() {
        #expect(LibraryLayouts.listWidth(.split(.fraction(0.4)), total: 1000) == 400)
        #expect(LibraryLayouts.listWidth(.single, total: 1000) == nil)
    }

    @Test func theDotsAreNeverTooCloseAndFadeBeforeTheyGo() {
        for scale in stride(from: MapCamera.scales.lowerBound, through: MapCamera.scales.upperBound, by: 0.01) {
            let grid = MapDrawing.grid(scale: scale)
            #expect((20..<40).contains(grid.step) && (0...1).contains(grid.strength))
        }
        #expect(MapDrawing.grid(scale: 1).step == 32 && MapDrawing.grid(scale: 0.5).step == 32)
        #expect(MapDrawing.grid(scale: 0.63).strength < 0.05, "they are almost gone before every second one goes")
    }

    @Test func aPressMeansTheNearestItem() {
        let items = [
            (key: "a", at: CGPoint(x: 0, y: 0), radius: CGFloat(10)),
            (key: "b", at: CGPoint(x: 30, y: 0), radius: CGFloat(10)),
        ]
        #expect(MapDrawing.item(at: CGPoint(x: 18, y: 0), in: items, reach: 16) == "b")
        #expect(MapDrawing.item(at: CGPoint(x: 0, y: 60), in: items, reach: 16) == nil)
    }

    @Test func namesDoNotCoverEachOther() {
        var labels = MapLabels()
        labels.block(CGRect(x: 0, y: 0, width: 10, height: 10))
        var taken = false
        taken = labels.take(CGRect(x: 5, y: 5, width: 10, height: 10))
        #expect(!taken)
        taken = labels.take(CGRect(x: 20, y: 0, width: 10, height: 10))
        #expect(taken)
        taken = labels.take(CGRect(x: 25, y: 0, width: 10, height: 10))
        #expect(!taken)
    }

    @Test func aRowCountsItsItems() {
        let now = Date(timeIntervalSince1970: 1_797_760_800)
        let map = MapSummary(id: "m", title: " ", nodes: 1, updated: now.formatted(.iso8601))
        #expect(MapRow(map, now: now).title == MapRow.untitled && MapRow(map, now: now).details == "1 item · Today")
    }
}

@Suite("An open map")
@MainActor
struct MapSessionTests {
    private let keeper = FakeKeeper()
    private let fake = FakeMaps()

    private func launch(_ map: MapView?) async -> AppModel {
        await fake.set { $0.kept = map }
        await keeper.set { $0.kept[.library] = RepositoryStatus(isSet: true) }
        let model = await Device(repositories: keeper, notes: FakeNotes(), maps: fake).launch()
        await model.readLibrary()
        return model
    }

    @Test func anIdeaBecomesThePostMadeFromIt() async throws {
        let site = UUID()
        let model = await launch(
            view(
                [node("plan:1", "Owning", type: "Plan", saved: true), node("note:a", "Why", saved: true)],
                [edge("plan:1", "note:a", kind: "manual", reason: "", label: "because")]))
        let before = await model.maps(showing: "plan:1")
        #expect(before.map(\.title) == ["Trip"])
        #expect(before.first?.items.map(\.title) == ["Why"])
        #expect(before.first?.items.first?.target == .place(.note("a")))
        let idea = IdeaDraft(mapID: "m1", key: "plan:1", title: "Owning", siteID: site, collection: "posts")
        let revision = model.savedRevision
        try await model.turn(idea, into: "posts/owning.md", title: " Owning it ")
        let op = try #require(await fake.edits.last?.last)
        #expect(op.name == "draftPlan" && op.key == "plan:1" && op.text == "Owning it")
        #expect(op.newKey == "entry:\(site.uuidString):posts/owning.md")
        #expect(model.savedRevision > revision, "an open map and the post read it again")
        #expect(await model.maps(showing: op.newKey).count == 1)
        #expect(await model.maps(showing: "plan:1").isEmpty)
        // The idea is gone: said, and nothing is written.
        let count = await fake.edits.count
        await #expect(throws: OmasivError.self) { try await model.turn(idea, into: "posts/b.md", title: "") }
        #expect(await fake.edits.count == count)
    }

    @Test func aDeletedItemStandsForAnotherOne() async throws {
        let notes = FakeNotes()
        let (new, here) = (sample("new", "", title: "New"), sample("here", "", title: "Here"))
        await notes.set { $0.kept = [new, here] }
        await fake.set {
            $0.kept = view([
                node("note:gone", "Old", missing: true, manual: true), node("note:\(here.id)", "Here", manual: true),
            ])
        }
        await keeper.set { $0.kept[.library] = RepositoryStatus(isSet: true) }
        let model = await Device(repositories: keeper, notes: notes, maps: fake).launch()
        await model.readLibrary()
        let session = MapSession("m1", keeper: fake)
        await model.refresh(session)
        let picture = try #require(session.picture)
        let old = try #require(picture.nodes["note:gone"])
        #expect(old.canRelink && picture.nodes["note:\(here.id)"]?.canRelink == false)
        #expect(try await model.relinks(for: old, on: picture).map(\.key) == ["note:\(new.id)"], "one of its kind, not there yet")
        try await model.relink(old, to: "note:\(new.id)", on: session)
        let op = try #require(await fake.edits.last?.last)
        #expect(op.name == "relinkNode" && op.key == "note:gone" && op.newKey == "note:\(new.id)")
    }

    @Test func whatIsHiddenIsKeptByMapAndDevice() async throws {
        let device = Device(repositories: keeper, notes: FakeNotes(), maps: fake)
        let model = await device.launch()
        var filter = MapFilter()
        filter.show(MapItemKind.tag, false)
        model.setMapFilter(filter, of: "m1")
        model.setMinimap(false)
        let again = await device.launch()
        #expect(again.mapFilter("m1") == filter && again.mapFilter("m2").isEmpty && !again.showsMinimap)
        again.setMapFilter(MapFilter(), of: "m1")
        #expect(await device.launch().mapFilter("m1").isEmpty)
    }

    @Test func aFilterLeavesOutItemsAndTheirLines() throws {
        let all = MapPicture(
            view(
                [
                    node("note:a", "A"), node("note:b", "B"), node("tag:x", "x", type: "tag"),
                    node("saved:c", "C", type: "saved", missing: true),
                ],
                [
                    edge("note:a", "note:b"), edge("note:a", "note:b", kind: "manual", label: "mine"),
                    edge("note:b", "tag:x", kind: "tag"),
                ]))
        let counts = MapCounts(all)
        #expect(counts.kinds.map(\.kind) == [.note, .saved, .tag] && counts.kinds.map(\.count) == [2, 1, 1])
        #expect(counts.groups.map(\.group) == [.link, .tag, .drawn] && counts.alone == 1)
        #expect(counts.hubs.map(\.id) == ["note:b", "note:a", "tag:x"] && counts.hubs.map(\.lines) == [3, 2, 1])
        #expect(counts.missing.map(\.id) == ["saved:c"])
        #expect(all.showing(MapFilter()) == all)

        var filter = MapFilter()
        filter.show(.note, false)
        #expect(all.showing(filter).lines.isEmpty && Set(all.showing(filter).nodes.keys) == ["tag:x", "saved:c"])
        filter = MapFilter(hidesAlone: true)
        filter.show(.link, false)
        filter.show(MapLineGroup.tag, false)
        let left = all.showing(filter)
        #expect(Set(left.nodes.keys) == ["note:a", "note:b"] && left.order.count == 2)
        #expect(left.connections["note:a"]?.first?.reasons == ["mine"])
        #expect(left.connections["note:b"]?.map(\.id) == ["note:a"])
        filter.reveal("saved:c", in: all)
        #expect(!filter.hidesAlone && all.showing(filter).nodes["saved:c"] != nil && !filter.shows(.tag as MapLineGroup))
        #expect(MapRow.count(4, shown: 2) == "2 of 4 items" && MapRow.count(4, shown: 4) == "4 items")
    }

    @Test func theSmallMapShowsWhereTheViewIs() {
        let places = [CGPoint(x: 0, y: 0), CGPoint(x: 9000, y: 3000)]
        let small = MapMinimap.camera(places)
        let box = CGRect(origin: .zero, size: MapMinimap.size)
        #expect(places.allSatisfy { box.contains(small.screen($0)) }, "also a map larger than the zoom goes")
        let screen = CGRect(x: 0, y: 0, width: 900, height: 600)
        var camera = MapCamera()
        #expect(MapMinimap.isNeeded(places, camera: camera, shown: screen))
        #expect(!MapMinimap.isNeeded(places, camera: .fitting(places, in: screen), shown: screen))
        #expect(!MapMinimap.isNeeded(places, camera: camera, shown: CGRect(x: 0, y: 0, width: 500, height: 600)))
        camera.center(CGPoint(x: 4500, y: 1500), at: CGPoint(x: 450, y: 300))
        let part = MapMinimap.part(screen, of: camera, in: small)
        #expect(abs(part.midX - box.midX) < 0.01 && abs(part.midY - box.midY) < 0.01)
    }

    @Test func whatAMapShowsIsReadAsAPage() async throws {
        let notes = FakeNotes()
        let note = try await notes.createNote(title: "Why", body: "Because.", tags: [])
        let model = await Device(repositories: keeper, notes: notes, maps: fake).launch()
        #expect(try await model.page(of: .note(note.id)) == MapItemPage(text: "# Why\n\nBecause."))
        // A post whose site is not on this device.
        await #expect(throws: OmasivError.self) { try await model.page(of: .post(site: "x", path: "a", address: "")) }
    }

    @Test func theFirstDragSavesWhereEverythingShows() async {
        let model = await launch(
            view([
                node("note:a", at: CGPoint(x: 1, y: 1)), node("note:b", at: CGPoint(x: 9, y: 9), saved: true),
                node("note:c", at: CGPoint(x: 5, y: 5)),
            ]))
        let session = MapSession("m1", keeper: fake)
        await model.refresh(session)
        session.move("note:a", to: CGPoint(x: 40.4, y: 2))
        #expect(session.place("note:a") == CGPoint(x: 40.4, y: 2), "it shows before it is saved")
        await model.saveMoves(session)
        let saves = await fake.saves
        #expect(
            saves.map(\.positions) == [
                [MapPosition(key: "note:a", x: 40, y: 2), MapPosition(key: "note:c", x: 5, y: 5)]
            ])
        #expect(saves.first?.view == MapCanvas(x: 1, y: 2, zoom: 3), "the view in the file stays")
        #expect(session.moved.isEmpty && session.place("note:a") == CGPoint(x: 40, y: 2))
    }

    @Test func aDragOfAnOldMapIsSavedOnTheNewOne() async {
        let model = await launch(view([node("note:a")]))
        let session = MapSession("m1", keeper: fake)
        await model.refresh(session)
        await fake.set { $0.kept = view([node("note:a"), node("note:new", at: CGPoint(x: 7, y: 7))], revision: "r9") }
        session.move("note:a", to: CGPoint(x: 3, y: 3))
        await model.saveMoves(session)
        #expect(session.problem == nil && session.picture?.nodes.count == 2)
        #expect(session.place("note:a") == CGPoint(x: 3, y: 3))
    }

    @Test func aDragThatIsNotSavedGoesBackAndSaysWhy() async {
        let model = await launch(view([node("note:a")]))
        let session = MapSession("m1", keeper: fake)
        await model.refresh(session)
        await fake.set { $0.refusal = OmasivError(code: "readOnly", message: "It can only be read.") }
        session.move("note:a", to: CGPoint(x: 3, y: 3))
        await model.saveMoves(session)
        #expect(session.problem != nil && session.place("note:a") == .zero)
    }

    @Test func dragsAndARefreshTakeTurns() async {
        let model = await launch(view([node("note:a"), node("note:b")]))
        let session = MapSession("m1", keeper: fake)
        await model.refresh(session)
        session.move("note:a", to: CGPoint(x: 1, y: 1))
        async let one: Void = model.saveMoves(session)
        session.move("note:b", to: CGPoint(x: 2, y: 2))
        async let two: Void = model.saveMoves(session)
        async let three: Void = model.refresh(session)
        _ = await (one, two, three)
        #expect(session.problem == nil)
        #expect(session.place("note:a") == CGPoint(x: 1, y: 1) && session.place("note:b") == CGPoint(x: 2, y: 2))
    }

    @Test func openingFindsWhatIsNewAndADeletedMapSaysSo() async {
        let model = await launch(view([node("note:a")]))
        let session = MapSession("m1", keeper: fake)
        await fake.set { $0.refreshed = view([node("note:a"), node("note:b")], revision: "r1") }
        await model.refresh(session)
        #expect(session.picture?.nodes.count == 2)
        #expect(model.maps?.first?.nodes == 2, "the list counts them too")
        await fake.set {
            $0.kept = nil
            $0.refreshed = nil
        }
        await model.refresh(session)
        #expect(session.isGone)
    }

    @Test func aNewIdeaIsConnectedAndNothingElseMoves() async throws {
        let model = await launch(
            view([node("note:a", at: CGPoint(x: 1, y: 2)), node("note:b", at: CGPoint(x: 9, y: 9), saved: true)]))
        let session = MapSession("m1", keeper: fake)
        await model.refresh(session)
        let key = try #require(
            try await model.add(
                .idea(title: " Sauna ", note: ""), to: session, at: CGPoint(x: 5.4, y: 6), from: "note:a"))
        let ops = try #require(await fake.edits.first)
        #expect(ops.map(\.name) == ["placeNode", "addNode", "addEdge"], "one commit")
        #expect(ops[0].key == "note:a" && ops[0].x == 1 && ops[0].y == 2)
        #expect(ops[1].node.title == "Sauna" && ops[1].x == 5 && ops[2].edge.from == "note:a" && ops[2].edge.to == key)
        #expect(session.picture?.isConnected("note:a", to: key) == true)
        #expect(model.maps?.first?.nodes == 3, "the list counts it")
        #expect(
            try await model.add(.address("https://example.com"), to: session) == "url:https://example.com",
            "the core names an address")
    }

    @Test func aMapIsExportedAsAFileWithItsName() async throws {
        let model = await launch(
            view(
                [node("note:a", "A", at: CGPoint(x: -50, y: 0)), node("note:b", "B", at: CGPoint(x: 350, y: 200))],
                [edge("note:a", "note:b")], title: "Trip: day 1/2"))
        let session = MapSession("m1", keeper: fake)
        await model.refresh(session)
        let svg = try await session.export(.svg, scheme: .dark)
        #expect(svg.name == "Trip- day 1-2.svg" && String(decoding: svg.data, as: UTF8.self).hasPrefix("<svg>"))
        #expect(try await session.export(.mermaid, scheme: .dark).name.hasSuffix(".mmd"))
        #expect(MapExportKind.picture.fileName(" ..") == "Map.png")

        var corners: [[UInt8]] = []
        for scheme in [ColorScheme.light, .dark] {
            let file = try await session.export(.picture, scheme: scheme)
            let source = try #require(CGImageSourceCreateWithData(file.data as CFData, nil))
            let image = try #require(CGImageSourceCreateImageAtIndex(source, 0, nil))
            #expect(image.width == 1200 && image.height == 624, "everything, with room for names, twice as sharp")
            var pixel = [UInt8](repeating: 0, count: 4)
            let context = try #require(
                CGContext(
                    data: &pixel, width: 1, height: 1, bitsPerComponent: 8, bytesPerRow: 4,
                    space: CGColorSpaceCreateDeviceRGB(), bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue))
            context.draw(image, in: CGRect(x: 0, y: 0, width: image.width, height: image.height))
            corners.append(pixel)
        }
        #expect(corners[0][0] > 200 && corners[1][0] < 60, "the colours are the ones the app shows")

        let large = try #require(MapPhoto.frame([.zero, CGPoint(x: 9000, y: 100)]))
        #expect(large.size.width <= MapPhoto.longest)
        #expect(CGRect(origin: .zero, size: large.size).contains(large.camera.screen(CGPoint(x: 9000, y: 100))))
        await fake.set { $0.refusal = OmasivError(code: "readOnly", message: "no") }
        await #expect(throws: OmasivError.self) { _ = try await session.export(.svg, scheme: .dark) }
    }

    @Test func anEditOfAnOldMapIsMadeOnTheNewOne() async throws {
        let model = await launch(view([node("note:a", saved: true)]))
        let session = MapSession("m1", keeper: fake)
        await model.refresh(session)
        await fake.set { $0.kept = view([node("note:a", saved: true), node("note:new", saved: true)], revision: "r9") }
        var seen: [Int] = []
        try await model.edit(session) { picture in
            seen.append(picture.nodes.count)
            return [.connect("note:a", "note:new")]
        }
        #expect(seen == [1, 2], "it looks at the new map again")
        #expect(session.picture?.isConnected("note:a", to: "note:new") == true)
        try await model.edit(session) { _ in [] }
        #expect(await fake.edits.count == 1, "nothing to do saves nothing")
        await fake.set { $0.refusal = OmasivError(code: "readOnly", message: "It can only be read.") }
        await #expect(throws: OmasivError.self) { try await model.edit(session) { _ in [.remove("note:a")] } }
        #expect(session.problem == nil, "who asked says it")
    }

    @Test func aMapReadsOnlyItsOwnSites() async throws {
        _ = await launch(view([node("note:a")]))
        let session = MapSession("m1", keeper: fake)
        _ = await session.refresh()
        let blog = Site(name: "Blog", url: "https://example.com/b")
        let shop = Site(name: "Shop", url: "https://example.com/s")
        let scope = MapScope(
            notes: true, saved: true, sites: [MapSiteScope(site: blog.id.uuidString, collections: [])], tags: [],
            seeds: [])
        try await session.setScope(scope, sites: [blog, shop])
        #expect(await fake.scopes == [scope])
        #expect(await fake.askedSites == [["Blog"]])
        await fake.set { $0.refusal = OmasivError(code: "invalid", message: "Blog can't be read now.") }
        await #expect(throws: OmasivError.self) { try await session.setScope(scope, sites: []) }
        #expect(session.problem == nil, "the form says it")
    }

    @Test func aMapIsMadeAndDeleted() async throws {
        let model = await launch(nil)
        #expect(model.maps == [])
        let id = try await model.createMap(
            title: " Trip ", scope: MapScope(notes: true, saved: false, sites: [], tags: ["food"], seeds: []))
        #expect(
            await fake.made == [
                MapNew(
                    title: "Trip", purpose: "",
                    scope: MapScope(notes: true, saved: false, sites: [], tags: ["food"], seeds: []))
            ])
        #expect(model.maps?.map(\.id) == [id])
        try await model.deleteMap(id)
        #expect(model.maps == [])
        await #expect(throws: OmasivError.self) { try await model.deleteMap(id) }
        #expect(model.savedProblem != nil)
    }
}

#if os(macOS)
    @Suite("A full map")
    @MainActor
    struct FullMapTests {
        /// The most items the core puts on a map.
        @Test func fiveHundredItemsAreDrawnFastEnoughToMove() async throws {
            let nodes = (0..<500).map { index in
                node(
                    "note:\(index)", "A note about number \(index)",
                    at: CGPoint(x: (index % 25) * 160, y: (index / 25) * 160), saved: true)
            }
            let keeper = FakeMaps()
            await keeper.set { [edges = (1..<500).map { edge("note:\($0)", "note:\($0 / 10)") }] in
                $0.kept = view(nodes, edges)
            }
            let session = MapSession("m1", keeper: keeper)
            _ = await session.refresh()
            let picture = try #require(session.picture)
            func canvas(_ width: CGFloat) -> some View {
                MapCanvasView(
                    session: session, picture: picture, selected: nil, isConnecting: false, fits: 0,
                    covered: EdgeInsets(), onPress: { _, _ in }, onAdd: { _ in }, onMoved: {}
                ).frame(width: width, height: 800)
            }
            let host = NSHostingView(rootView: canvas(1200))
            host.frame = CGRect(x: 0, y: 0, width: 1200, height: 800)
            let window = NSWindow(contentRect: host.frame, styleMask: [], backing: .buffered, defer: false)
            window.contentView = host
            host.layoutSubtreeIfNeeded()
            // The camera is set after the first layout.
            try await Task.sleep(for: .milliseconds(50))
            let image = try #require(host.bitmapImageRepForCachingDisplay(in: host.bounds))
            host.cacheDisplay(in: host.bounds, to: image)
            let time = ContinuousClock().measure {
                for index in 0..<10 {
                    // Another width moves the map, so that nothing can be drawn from a cache.
                    host.rootView = canvas(1190 - CGFloat(index))
                    host.layoutSubtreeIfNeeded()
                    host.cacheDisplay(in: host.bounds, to: image)
                }
            }
            print("A full map is drawn in \(time / 10)")
            // A debug build on a busy computer. This only finds a drawing that became many times slower.
            #expect(time / 10 < .milliseconds(250))
        }
    }
#endif
