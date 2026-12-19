import Foundation

/// An account a deploy token reads on its host.
public struct DeployAccountRef: Codable, Equatable, Sendable {
    public let id: String
    public let name: String

    public init(id: String, name: String) {
        self.id = id
        self.name = name
    }
}

/// One deploy host's token as the user's devices share it (ADR 0126). The token itself is in the keychain, never here.
public struct SyncedDeployToken: Codable, Equatable, Identifiable, Sendable {
    public let id: UUID
    /// The host's id, e.g. "netlify".
    public let host: String
    public var label: String
    /// The accounts the token reads. Empty until the host has been asked, as for a token saved before this record.
    public var accounts: [DeployAccountRef]
    /// The account ID the user typed, for a Cloudflare token that cannot list its accounts. "" when there is none.
    public var accountID: String
    public var updatedAt: Date
    /// True once the token has been removed. The record is kept so the removal reaches the other devices.
    public var removed: Bool

    public init(
        id: UUID = UUID(), host: String, label: String, accounts: [DeployAccountRef] = [], accountID: String = "",
        updatedAt: Date, removed: Bool = false
    ) {
        self.id = id
        self.host = host
        self.label = label
        self.accounts = accounts
        self.accountID = accountID
        self.updatedAt = updatedAt
        self.removed = removed
    }

    /// The namespace of the ids below. A fixed random UUID, chosen once: changing it changes every id.
    private static let namespace = UUID(uuidString: "4E1B7A52-93D6-4C0F-A7E8-2D5F60C318B9")!

    /// The id of the token a host had while it could have only one. It comes from the host, so that every device makes
    /// the same record for it.
    public static func legacyID(host: String) -> UUID {
        SiteIdentity.uuidV5(namespace: namespace, name: Data(host.utf8))
    }
}
