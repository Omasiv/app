import Foundation

/// Where the user keeps their Library or their Reader (ADR 0131). It is a suggestion for the user's other devices: each one
/// asks before it downloads the repository.
public struct SyncedRepository: Codable, Equatable, Identifiable, Sendable {
    /// "library" or "reader".
    public let id: String
    public var url: String
    public var branch: String
    /// The git account to sign in with. Nil for a repository that needs none.
    public var accountID: UUID?
    public var updatedAt: Date

    public init(id: String, url: String, branch: String, accountID: UUID? = nil, updatedAt: Date) {
        self.id = id
        self.url = url
        self.branch = branch
        self.accountID = accountID
        self.updatedAt = updatedAt
    }
}
