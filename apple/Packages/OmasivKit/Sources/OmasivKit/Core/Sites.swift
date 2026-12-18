import Foundation

/// A site the user has added: a repository cloned on this device. The list is the shell's own (ADR 0095); the core
/// has no list of sites.
public struct Site: Codable, Identifiable, Hashable, Sendable {
    public let id: UUID
    public var name: String
    public var url: String
    /// The public address of the deployed site, when given (http or https). Optional, so older records still decode.
    public var liveURL: String?

    public init(id: UUID = UUID(), name: String, url: String, liveURL: String? = nil) {
        self.id = id
        self.name = name
        self.url = url
        self.liveURL = liveURL
    }

    /// The git host, e.g. "github.com". "" when the URL has none.
    public var host: String { URL(string: url)?.host ?? "" }
}

/// Reads and writes the site list as one JSON file in the data directory.
public struct SiteStore: Sendable {
    public let file: URL

    public init(file: URL) {
        self.file = file
    }

    /// The sites in the file, or none when there is no file yet.
    public func load() throws -> [Site] {
        guard FileManager.default.fileExists(atPath: file.path) else { return [] }
        return try JSONDecoder().decode([Site].self, from: Data(contentsOf: file))
    }

    /// Writes the whole list, replacing the file atomically.
    public func save(_ sites: [Site]) throws {
        try FileManager.default.createDirectory(at: file.deletingLastPathComponent(), withIntermediateDirectories: true)
        try JSONEncoder().encode(sites).write(to: file, options: .atomic)
    }
}
