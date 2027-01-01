import Foundation
import OmasivInbox
import OmasivKit

/// A collection that a new post can go to, with its site's name.
public struct SystemCollection: Identifiable, Hashable, Sendable {
    public let id: String
    public let title: String
    public let site: String
}

/// What Spotlight and the Shortcuts app ask of the app (ADR 0283, 0284).
extension AppModel {
    // MARK: Finding

    /// Reads everything the system can find, from this device only. Nil when the sites could not be read.
    func systemItems() async -> SystemItems? {
        await untilLoaded()
        guard !stateUnreadable else { return nil }
        var found = SystemItems(items: sites.map(SystemItem.init))
        await readRepository(.library)
        switch repositories[.library]?.isSet {
        case true?:
            do { found.items += try await noteKeeper.notes(known: notes ?? []).notes.map(SystemItem.init) } catch {
                found.unread.append("note/")
            }
            do { found.items += try await savedKeeper.savedItems().map(SystemItem.init) } catch { found.unread.append("link/") }
            do { found.items += try await mapKeeper.maps().maps.map(SystemItem.init) } catch { found.unread.append("map/") }
        case false?: break
        case nil: found.unread += ["note/", "link/", "map/"]
        }
        for site in sites where client.hasClone(site) {
            do {
                found.items += SystemItem.posts(try await client.siteEntries(site), of: site)
            } catch {
                found.unread.append(SystemItem.postPrefix(site.id))
            }
        }
        return found
    }

    /// The items with every word in their title or detail; the first ones without words.
    public func systemItems(matching words: String) async -> [SystemItem] {
        let words = words.split(whereSeparator: \.isWhitespace)
        let all = await systemItems()?.items ?? []
        return Array(
            all.filter { item in
                words.allSatisfy { (item.title + " " + item.detail).localizedStandardContains($0) }
            }.prefix(50))
    }

    public func systemItems(_ ids: [String]) async -> [SystemItem] {
        let ids = Set(ids)
        return await systemItems()?.items.filter { ids.contains($0.id) } ?? []
    }

    /// The collections of the sites on this device.
    public func systemCollections() async -> [SystemCollection] {
        await untilLoaded()
        var found: [SystemCollection] = []
        for site in sites where client.hasClone(site) {
            for one in (try? await client.siteEntries(site)) ?? [] {
                let label = one.collection.label.isEmpty ? one.collection.name : one.collection.label
                found.append(SystemCollection(id: "\(site.id.uuidString)/\(one.collection.name)", title: label, site: site.name))
            }
        }
        return found
    }

    // MARK: Opening

    /// Goes to an item, by the id the system kept. One that is not known is ignored.
    public func open(systemItem id: String) {
        guard let choice = SystemItem.choice(id) else { return }
        go(to: .item(choice))
    }

    /// Starts a post in a collection.
    public func startPost(in collection: SystemCollection) {
        let parts = collection.id.split(separator: "/", maxSplits: 1).map(String.init)
        guard parts.count == 2, let site = UUID(uuidString: parts[0]) else { return }
        go(to: .newPost(site: site, collection: parts[1]))
    }

    private func go(to place: SystemPlace) {
        systemPlace = place
        SystemNotifier.bringWindowBack()
    }

    // MARK: Adding

    public enum Capture: Sendable { case scratchpad, note }
    /// Whether it is in the Library, or waits for one, for a network or for its page.
    public enum Captured: Sendable { case saved, waits }

    public func capture(_ text: String, as kind: Capture) async throws -> Captured {
        guard let item = SharedItem(kind == .note ? .note : .scratchpad, of: SharedContent(text: text)) else {
            throw OmasivError(code: "invalid", message: "There is no text to add.")
        }
        return try await capture(item)
    }

    public func capture(_ link: URL, note: String) async throws -> Captured {
        guard let item = SharedItem(.link, of: SharedContent(url: link), note: note) else {
            throw OmasivError(code: "invalid", message: "Enter a link that starts with https:// or http://.")
        }
        return try await capture(item)
    }

    /// The system gives a shortcut about 30 seconds. What takes longer goes on, or waits in the inbox.
    func capture(_ item: SharedItem, upTo limit: Duration = .seconds(20)) async throws -> Captured {
        let adding = try addToInbox(item)
        var isOver = false
        Task {
            await adding.value
            isOver = true
        }
        let end = ContinuousClock.now + limit
        func waits() -> Bool { shareInbox?.all().contains { $0.id == item.id } == true }
        // Another turn that was running already takes it too.
        while waits(), !isOver || isTakingItems, ContinuousClock.now < end { try await Task.sleep(for: .milliseconds(50)) }
        return waits() ? .waits : .saved
    }
}
