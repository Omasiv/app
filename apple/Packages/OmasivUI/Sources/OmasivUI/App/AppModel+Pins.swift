import Foundation
import OmasivKit
import OmasivSync

/// Pinned collections, on this device only (ADR 0244).
extension AppModel {
    /// The pins whose sites are on this device, with the site.
    var pinnedCollections: [(pin: CollectionPin, site: Site)] {
        collectionPins.compactMap { pin in sites.first { $0.id == pin.siteID }.map { (pin, $0) } }
    }

    func isPinned(_ pin: CollectionPin) -> Bool {
        collectionPins.contains { $0.siteID == pin.siteID && $0.collection == pin.collection }
    }

    /// Pins a collection after the others, or takes its pin away.
    func togglePin(_ pin: CollectionPin) {
        let others = collectionPins.filter { $0.siteID != pin.siteID || $0.collection != pin.collection }
        setPins(others.count == collectionPins.count ? others + [pin] : others)
    }

    /// Brings a site's pins up to date with its collections, which were just read: a pin of one that is gone goes.
    func updatePins(of site: UUID, with collections: [OmasivKit.Collection]) {
        setPins(
            collectionPins.compactMap { pin in
                guard pin.siteID == site else { return pin }
                return collections.first { $0.name == pin.collection }.map { CollectionPin($0, site: site) }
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
