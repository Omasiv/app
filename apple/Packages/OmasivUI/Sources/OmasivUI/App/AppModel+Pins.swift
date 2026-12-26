import Foundation
import OmasivKit
import OmasivSync

/// Pinned collections (ADR 0244), the same on every device that syncs (ADR 0245).
extension AppModel {
    /// The pins whose sites are on this device, with the site.
    var pinnedCollections: [(pin: CollectionPin, site: Site)] {
        collectionPins.compactMap { pin in sites.first { $0.id == pin.siteID }.map { (pin, $0) } }
    }

    func isPinned(_ pin: CollectionPin) -> Bool {
        collectionPins.contains { $0.id == pin.id }
    }

    /// A site's collections with the pinned ones first, in the order they were pinned (ADR 0246). The rest keep theirs.
    func pinnedFirst(_ collections: [OmasivKit.Collection], of site: UUID) -> [OmasivKit.Collection] {
        let pinned = collectionPins.filter { $0.siteID == site }.compactMap { pin in
            collections.first { $0.name == pin.collection }
        }
        return pinned + collections.filter { c in !pinned.contains { $0.name == c.name } }
    }

    /// Pins a collection after the others, or takes its pin away.
    func togglePin(_ pin: CollectionPin) {
        let here = state.activePins.filter { $0.id == pin.id }
        let now = Date()
        keepPins(here.isEmpty ? [SyncedPin(pin: pin, pinnedAt: now, updatedAt: now)] : unpinned(here))
    }

    /// The same pins, taken away. The records stay, so that the other devices take them away too.
    func unpinned(_ pins: [SyncedPin]) -> [SyncedPin] {
        pins.map { SyncedPin(pin: $0.pin, pinnedAt: $0.pinnedAt, updatedAt: Date(), removed: true) }
    }

    /// Brings the labels and icons of a site's pins up to date with its collections, which were just read. A pin of one
    /// that is not there stays: this device's copy of the site may be older than the one it was pinned in (ADR 0245).
    func updatePins(of site: UUID, with collections: [OmasivKit.Collection]) {
        keepPins(
            state.activePins.compactMap { old in
                guard old.pin.siteID == site, let now = collections.first(where: { $0.name == old.pin.collection })
                else { return nil }
                let pin = CollectionPin(now, site: site)
                return pin == old.pin ? nil : SyncedPin(pin: pin, pinnedAt: old.pinnedAt, updatedAt: Date())
            })
    }
}

extension CollectionPin {
    init(_ collection: OmasivKit.Collection, site: UUID) {
        self.init(
            siteID: site, collection: collection.name,
            label: collection.label.isEmpty ? collection.name : collection.label, icon: collection.icon)
    }
}
