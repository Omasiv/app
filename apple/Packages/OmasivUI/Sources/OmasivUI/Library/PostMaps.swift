import Foundation
import OmasivKit

/// A new post that starts from an idea on a map (ADR 0251). The idea becomes the post once its file is made.
struct IdeaDraft: Hashable {
    /// Each start is one post, also when the same idea is started again.
    var id = UUID()
    let mapID: String
    /// The idea's key on the map.
    let key: String
    let title: String
    let siteID: UUID
    let collection: String
}

/// A map as a post that is on it sees it: the post's note there, and what it is connected to.
struct PostMap: Equatable, Identifiable {
    struct Item: Equatable, Identifiable {
        let id: String
        let title: String
        /// Why they are connected.
        let why: String
        /// What it is, or that it is gone.
        let mark: String
        /// What it opens; nil for a tag and for something that is gone.
        let target: MapItem.Target?
    }

    let id: String
    let title: String
    let note: String
    let items: [Item]

    /// Nil when the map does not have the item.
    init?(_ view: MapView, showing key: String) {
        let picture = MapPicture(view)
        guard let own = picture.nodes[key] else { return nil }
        id = view.id
        title = view.title.trimmed.isEmpty ? MapRow.untitled : view.title.trimmed
        note = own.note
        items = (picture.connections[key] ?? []).compactMap { connection in
            picture.nodes[connection.id].map {
                Item(
                    id: $0.id, title: $0.title, why: connection.reasons.joined(separator: " · "),
                    mark: $0.isMissing ? "Deleted" : $0.kind.title, target: $0.target)
            }
        }
    }
}

extension MapItem {
    /// The key a post has on every map.
    static func key(site: UUID, path: String) -> String { "entry:\(site.uuidString):\(path)" }
}

/// Something from the Library or a site to read beside the post being written.
struct MapItemPage: Equatable {
    let text: String
    /// The page its own relative links start from; nil for the Library's.
    var page: URL?
}

extension AppModel {
    /// The maps that have an item, in the order the maps are listed. One that can't be read is left out, so it does not
    /// hide the others; the Library's page says what is wrong with it.
    func maps(showing key: String) async -> [PostMap] {
        if repositories[.library] == nil { await readRepository(.library) }
        guard repositories[.library]?.isSet == true, let list = try? await mapKeeper.maps() else { return [] }
        var found: [PostMap] = []
        for map in list.maps {
            if let view = try? await mapKeeper.map(map.id), let shown = PostMap(view, showing: key) { found.append(shown) }
        }
        return found
    }

    /// Makes the idea the post that was just made from it: the idea's note, lines and place stay, and it gets the post's
    /// title.
    func turn(_ idea: IdeaDraft, into path: String, title: String) async throws {
        let session = MapSession(idea.mapID, keeper: mapKeeper)
        try await session.open()
        let key = MapItem.key(site: idea.siteID, path: path)
        var isThere = false
        _ = try await session.edit { picture in
            isThere = picture.nodes[idea.key] != nil
            return isThere ? [.draft(idea.key, as: key, title: title)] : []
        }
        guard isThere else {
            throw OmasivError(code: "notFound", message: "The idea is no longer on the map.")
        }
        await mapsChanged()
        // A map that is open under the post reads itself again, and finds the post.
        savedRevision += 1
    }

    /// Reads what an item on a map shows, as text to read. A web address opens in the browser and has none.
    func page(of place: LibraryPlace) async throws -> MapItemPage {
        switch place {
        case .note(let id):
            let note = try await noteKeeper.note(id)
            return MapItemPage(text: Self.titled(note.title.trimmed.isEmpty ? NoteRow.untitled : note.title, note.body))
        case .link(let id):
            let item = try await savedItem(id)
            let quotes = item.highlightList.map { highlight in
                "> " + highlight.text.replacing("\n", with: "\n> ")
                    + (highlight.note.trimmed.isEmpty ? "" : "\n\n" + highlight.note)
            }
            let parts = [item.note] + quotes + [item.copyText]
            return MapItemPage(
                text: Self.titled(
                    item.title.isEmpty ? item.url : item.title,
                    parts.filter { !$0.trimmed.isEmpty }.joined(separator: "\n\n")),
                page: SavedRow.webURL(item.url))
        case .post(let siteID, let path, _):
            guard let site = sites.first(where: { $0.id.uuidString == siteID }) else {
                throw OmasivError(code: "notFound", message: "Its site is no longer on this device.")
            }
            return MapItemPage(text: SitePostView.withTitle(try await client.entry(site, path: path)))
        case .map, .picture, .draft:
            throw OmasivError(code: "invalid", message: "This can't be read here.")
        }
    }

    private static func titled(_ title: String, _ text: String) -> String { "# \(title)\n\n\(text)" }
}
