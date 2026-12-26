import Foundation

/// A pinned collection on the user's devices (ADR 0245). The label and the icon are as last read on any of them.
public struct SyncedPin: Codable, Equatable, Identifiable, Sendable {
    public var pin: CollectionPin
    /// When it was pinned, which is its place in the list.
    public var pinnedAt: Date
    public var updatedAt: Date
    /// True once it has been unpinned. The record is kept so that this reaches the other devices.
    public var removed: Bool

    public var id: String { pin.id }

    public init(pin: CollectionPin, pinnedAt: Date, updatedAt: Date, removed: Bool = false) {
        self.pin = pin
        self.pinnedAt = pinnedAt
        self.updatedAt = updatedAt
        self.removed = removed
    }
}

extension CollectionPin {
    /// The same collection has the same id on every device: a site's id comes from its repository (ADR 0109).
    public var id: String { "\(siteID.uuidString)/\(collection)" }
}
