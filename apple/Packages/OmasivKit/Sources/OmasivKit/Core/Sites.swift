import Foundation

/// A site the user has added: a repository cloned on this device. The list is the shell's own (ADR 0095); the core
/// has no list of sites.
public struct Site: Codable, Identifiable, Hashable, Sendable {
    public let id: UUID
    public var name: String
    public var url: String
    /// The public address of the deployed site, when given (http or https). Optional, so older records still decode.
    public var liveURL: String?
    /// The branch the site publishes from. Records from before the branch was asked for publish from `defaultBranch`.
    public var branch: String
    /// The folder that holds drafts: each draft is a branch under `<prefix>/drafts/` (ADR 0043).
    public var prefix: String
    /// The host the site deploys to (a `DeployHost` raw value), when the user set one. Optional, so older records decode.
    public var deployHost: String?
    /// The project on that host, as the core takes it: the `id` of a `DeployProject`.
    public var deployProject: String?
    /// The project's name, for display.
    public var deployProjectName: String?
    /// The deploy token the site uses (ADR 0126). Nil when it has none, or the user has yet to choose one.
    public var deployTokenID: UUID?
    /// The account the site signs in with (ADR 0125). Nil when it has none, or the user has yet to choose one.
    public var accountID: UUID?

    public static let defaultBranch = "main"
    public static let defaultPrefix = "omasiv"

    public init(
        id: UUID = UUID(), name: String, url: String, liveURL: String? = nil,
        branch: String = defaultBranch, prefix: String = defaultPrefix,
        deployHost: String? = nil, deployProject: String? = nil, deployProjectName: String? = nil,
        deployTokenID: UUID? = nil, accountID: UUID? = nil
    ) {
        self.id = id
        self.name = name
        self.url = url
        self.liveURL = liveURL
        self.branch = branch
        self.prefix = prefix
        self.deployHost = deployHost
        self.deployProject = deployProject
        self.deployProjectName = deployProjectName
        self.deployTokenID = deployTokenID
        self.accountID = accountID
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id = try c.decode(UUID.self, forKey: .id)
        name = try c.decode(String.self, forKey: .name)
        url = try c.decode(String.self, forKey: .url)
        liveURL = try c.decodeIfPresent(String.self, forKey: .liveURL)
        branch = Self.orDefault(try c.decodeIfPresent(String.self, forKey: .branch), Self.defaultBranch)
        prefix = Self.orDefault(try c.decodeIfPresent(String.self, forKey: .prefix), Self.defaultPrefix)
        deployHost = try c.decodeIfPresent(String.self, forKey: .deployHost)
        deployProject = try c.decodeIfPresent(String.self, forKey: .deployProject)
        deployProjectName = try c.decodeIfPresent(String.self, forKey: .deployProjectName)
        deployTokenID = try c.decodeIfPresent(UUID.self, forKey: .deployTokenID)
        accountID = try c.decodeIfPresent(UUID.self, forKey: .accountID)
    }

    private static func orDefault(_ value: String?, _ fallback: String) -> String {
        guard let value, !value.trimmingCharacters(in: .whitespaces).isEmpty else { return fallback }
        return value
    }

    /// The git host in lower case, e.g. "github.com". "" when the URL has none.
    public var host: String { URL(string: url)?.host?.lowercased() ?? "" }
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
