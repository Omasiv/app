import Foundation

/// An account on one of the services a site can use, as the user's devices share it (ADR 0128): Bluesky, the fediverse,
/// an object storage, Micropub or dev.to. Its secret is in the keychain, never here.
public struct SyncedServiceAccount: Codable, Equatable, Identifiable, Sendable {
    public let id: UUID
    /// The service's id, e.g. "devto".
    public let service: String
    /// What the service calls the account: a DID, a full fediverse name, an endpoint or a username. "" for a storage.
    public let identity: String
    public var label: String
    /// The server or the endpoint. "" when the service has only one.
    public var address: String
    /// An object storage's region. "" otherwise.
    public var region: String
    public var updatedAt: Date
    /// True once the account has been removed. The record is kept so the removal reaches the other devices.
    public var removed: Bool

    public init(
        id: UUID, service: String, identity: String, label: String, address: String = "", region: String = "",
        updatedAt: Date, removed: Bool = false
    ) {
        self.id = id
        self.service = service
        self.identity = identity
        self.label = label
        self.address = address
        self.region = region
        self.updatedAt = updatedAt
        self.removed = removed
    }

    /// The namespace of the ids below. A fixed random UUID, chosen once: changing it changes every id.
    private static let namespace = UUID(uuidString: "9C3E5D10-7B42-4F68-8A1D-E60B27F9C453")!

    /// The id of an account its service names, so that every device makes the same record for it. A storage has no such
    /// name and takes a random id.
    public static func id(service: String, identity: String) -> UUID {
        SiteIdentity.uuidV5(namespace: namespace, name: Data("\(service)\n\(identity)".utf8))
    }
}
