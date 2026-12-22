import Foundation
import OmasivKit
import Testing

@testable import OmasivUI

@MainActor
struct CollectionEditorTests {
    private func info(source: String = "omasiv.yml") -> CollectionSchemaInfo {
        CollectionSchemaInfo(
            source: source, opened: "[]",
            collections: [SchemaCollection(name: "posts", path: "content/posts"), SchemaCollection(name: "collection")],
            media: [])
    }

    @Test func anEditIsAChangeAndARenameKeepsTheOldName() {
        let e = CollectionsEditor()
        e.reset(info())
        #expect(!e.isChanged)
        e.items[0].collection.name = "articles"
        #expect(e.isChanged)
        #expect(e.edits[0].from == "posts" && e.edits[0].collection.name == "articles")
        e.items[0].collection.name = "posts"
        #expect(!e.isChanged)
    }

    @Test func anAddedCollectionHasAFreeNameAndNoOldOne() {
        let e = CollectionsEditor()
        e.reset(info())
        let added = e.add()
        #expect(added.from.isEmpty && added.collection.name == "collection-2")
        #expect(added.collection.fields.map(\.name) == ["title", "body"])
        e.remove(added.id)
        #expect(!e.isChanged)
        e.items.move(fromOffsets: [1], toOffset: 0)
        #expect(e.isChanged)
    }

    @Test func savingFromAnotherSourceSaysWhatItWrites() {
        let e = CollectionsEditor()
        e.reset(info())
        #expect(e.sourceNote == nil)
        e.reset(info(source: "inferred"))
        #expect(e.sourceNote?.contains("new omasiv.yml") == true)
    }

    @Test func aFieldsSummaryNamesItsTypeAndRequired() {
        #expect(SchemaFieldRows.summary(SchemaField(name: "t", type: "list", of: "select")) == "List of choice")
        #expect(SchemaFieldRows.summary(SchemaField(name: "t", type: "string", required: true)) == "Text, one line · required")
    }
}

struct DragHandleTests {
    @Test func aTokenMovesARowOnlyWithinItsList() {
        let list = UUID()
        let token = DragToken.token(list, 2)
        #expect(DragToken.index(token, in: list) == 2)
        #expect(DragToken.index(token, in: UUID()) == nil)
        var items = ["a", "b", "c", "d"]
        DragToken.move(&items, from: 3, to: 0)
        #expect(items == ["d", "a", "b", "c"])
        DragToken.move(&items, from: 0, to: 2)
        #expect(items == ["a", "b", "d", "c"])
        DragToken.move(&items, from: 9, to: 0)
        #expect(items == ["a", "b", "d", "c"])
    }
}

@MainActor
struct ReorderDragTests {
    @Test func theLineIsOnTheSideTheRowLandsOn() {
        let list = UUID()
        let from = ReorderDrag.Spot(list: list, index: 2)
        #expect(ReorderDrag.edge(source: from, list: list, index: 4) == .bottom)
        #expect(ReorderDrag.edge(source: from, list: list, index: 0) == .top)
        #expect(ReorderDrag.edge(source: from, list: list, index: 2) == nil)
        #expect(ReorderDrag.edge(source: from, list: UUID(), index: 0) == nil)
        #expect(ReorderDrag.edge(source: nil, list: list, index: 0) == nil)
    }
}

struct ListViewTests {
    @Test func aViewWithNothingSetIsEmpty() {
        #expect(SchemaListView().isEmpty)
        #expect(!SchemaListView(fields: ["title"]).isEmpty)
        #expect(!SchemaListView(defaultOrder: SchemaListDefault(sort: "date", order: "desc")).isEmpty)
    }
}

@MainActor
struct CollectionEditorReloadTests {
    @Test func aCollectionReadAgainKeepsItsIdentity() {
        let e = CollectionsEditor()
        let first = CollectionSchemaInfo(
            source: "omasiv.yml", opened: "[]", collections: [SchemaCollection(name: "posts")], media: [])
        e.reset(first)
        let id = e.items[0].id
        e.items[0].collection.label = "Posts"
        e.add()
        // The save published both; the site now has them.
        e.reset(
            CollectionSchemaInfo(
                source: "omasiv.yml", opened: "[]",
                collections: [SchemaCollection(name: "posts", label: "Posts"), SchemaCollection(name: "collection")],
                media: []))
        #expect(e.index(of: id) == 0)
        #expect(e.items[1].from == "collection")
        #expect(!e.isChanged)
    }
}

struct CollectionIconTests {
    @Test func everyIconTheCoreOffersHasItsOwnSymbol() {
        // schema.Icons, in the core.
        let names = [
            "doc", "pen", "folder", "briefcase", "note", "clock", "library", "link", "person", "calendar", "book", "media",
            "code", "quote", "tag", "feed", "site",
        ]
        let symbols = names.map(CollectionIcon.symbol)
        #expect(Set(symbols).count == names.count)
        #expect(CollectionIcon.symbol("pen") == "pencil" && CollectionIcon.title("pen") == "Writing")
        #expect(CollectionIcon.symbol("rocket") == CollectionIcon.fallback && CollectionIcon.title("rocket") == "Rocket")
    }
}
