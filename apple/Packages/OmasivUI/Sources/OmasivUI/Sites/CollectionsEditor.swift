import Foundation
import Observation
import OmasivKit

/// The collections being edited, shared by the Collections page and each collection's page (ADR 0201). The core saves
/// the whole list, so a save from either page saves every change.
@MainActor @Observable
final class CollectionsEditor {
    struct Item: Identifiable, Equatable {
        var id = UUID()
        /// The name the collection had when opened; "" for one added here.
        var from: String
        var collection: SchemaCollection
    }

    private(set) var info: CollectionSchemaInfo?
    var items: [Item] = []
    private var opened: [CollectionEdit] = []
    /// A save or publish is running.
    var busy = false
    /// Why the last load or save failed, shown on the list and on each collection's page.
    var problem: String?

    var edits: [CollectionEdit] { items.map { CollectionEdit(from: $0.from, collection: $0.collection) } }
    var isChanged: Bool { info != nil && edits != opened }

    /// Starts again from what the site has. A collection read again keeps its identity, matched by its name, so a page
    /// open on it stays open after a save.
    func reset(_ info: CollectionSchemaInfo) {
        self.info = info
        let ids = Dictionary(items.map { ($0.collection.name, $0.id) }, uniquingKeysWith: { first, _ in first })
        items = info.collections.map { c in
            var item = Item(from: c.name, collection: c)
            if let id = ids[c.name] { item.id = id }
            return item
        }
        opened = edits
    }

    /// Adds a collection with a title and a body, and returns it.
    @discardableResult
    func add() -> Item {
        var n = 1
        var name = "collection"
        let taken = Set(items.map(\.collection.name))
        while taken.contains(name) {
            n += 1
            name = "collection-\(n)"
        }
        let item = Item(
            from: "",
            collection: SchemaCollection(
                name: name, label: "", path: "content/\(name)",
                fields: [
                    SchemaField(name: "title", label: "Title", type: "string", required: true),
                    SchemaField(name: "body", label: "Body", type: "markdown"),
                ]))
        items.append(item)
        return item
    }

    func remove(_ id: Item.ID) { items.removeAll { $0.id == id } }

    func index(of id: Item.ID) -> Int? { items.firstIndex { $0.id == id } }

    /// Where the collections come from, when it is not omasiv.yml: what saving does then.
    var sourceNote: String? {
        switch info?.source {
        case ".pages.yml":
            "This site's collections come from .pages.yml. Saving writes them to omasiv.yml, which then takes precedence; .pages.yml is left as it is."
        case "decap":
            "This site's collections come from its Decap config. Saving writes them to omasiv.yml, which then takes precedence; the Decap config is left as it is."
        case "inferred":
            "These collections were worked out from the site's files. Saving writes them to a new omasiv.yml."
        default: nil
        }
    }

    /// The field types, with the words the editor shows.
    static let types: [(String, String)] = [
        ("string", "Text, one line"), ("text", "Text, several lines"), ("markdown", "Markdown"), ("number", "Number"),
        ("boolean", "Switch"), ("date", "Date"), ("datetime", "Date and time"), ("select", "Choice"), ("list", "List"),
        ("image", "Picture"), ("object", "Group of fields"), ("relation", "Another entry"), ("ref", "Data file record"),
        ("raw", "Raw YAML"),
    ]

    static func typeWord(_ type: String) -> String { types.first { $0.0 == type }?.1 ?? type }
}
