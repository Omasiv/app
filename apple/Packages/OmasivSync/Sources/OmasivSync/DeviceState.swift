import Foundation

/// A signed-in account on this device or another one. It holds no secret: the token is in the synchronizable keychain.
public struct SyncedAccount: Codable, Equatable, Sendable {
    /// The git host the account is for, e.g. "github.com". One record per host.
    public var host: String
    /// "github", "gitlab" or "token".
    public var provider: String
    public var username: String
    public var updatedAt: Date
    /// True once the account has been removed. The record is kept so the removal reaches the other devices.
    public var removed: Bool

    public init(host: String, provider: String, username: String, updatedAt: Date, removed: Bool = false) {
        self.host = host
        self.provider = provider
        self.username = username
        self.updatedAt = updatedAt
        self.removed = removed
    }
}

/// A site on this device or another one. Each device clones the site for itself.
public struct SyncedSite: Codable, Equatable, Identifiable, Sendable {
    public let id: UUID
    public var name: String
    public var url: String
    /// The public address of the deployed site, when the user gave one (http or https).
    public var liveURL: String?
    public var updatedAt: Date
    /// The branch the site publishes from.
    public var branch: String
    /// The drafts folder prefix.
    public var prefix: String
    /// The deploy host (a DeployHost raw value), when set. The host's token is kept in the keychain, not here.
    public var deployHost: String?
    /// The project on the deploy host, when set.
    public var deployProject: String?
    /// True once the site has been removed. The record is kept so the removal reaches the other devices.
    public var removed: Bool

    public static let defaultBranch = "main"
    public static let defaultPrefix = "omasiv"

    public init(
        id: UUID, name: String, url: String, liveURL: String? = nil, branch: String = defaultBranch,
        prefix: String = defaultPrefix, deployHost: String? = nil, deployProject: String? = nil,
        updatedAt: Date, removed: Bool = false
    ) {
        self.id = id
        self.name = name
        self.url = url
        self.liveURL = liveURL
        self.branch = branch
        self.prefix = prefix
        self.deployHost = deployHost
        self.deployProject = deployProject
        self.updatedAt = updatedAt
        self.removed = removed
    }

    /// Records written before the branch and prefix were kept decode with the defaults.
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
        updatedAt = try c.decode(Date.self, forKey: .updatedAt)
        removed = try c.decode(Bool.self, forKey: .removed)
    }

    private static func orDefault(_ value: String?, _ fallback: String) -> String {
        guard let value, !value.trimmingCharacters(in: .whitespaces).isEmpty else { return fallback }
        return value
    }
}

/// What the user has on their devices: the accounts and the sites. Merging two states never loses a change: for each
/// record the later update wins, so changes made on two devices both survive.
public struct DeviceState: Codable, Equatable, Sendable {
    /// One record per host, sorted by host.
    public private(set) var accounts: [SyncedAccount]
    /// One record per site ID, sorted by ID.
    public private(set) var sites: [SyncedSite]

    public init(accounts: [SyncedAccount] = [], sites: [SyncedSite] = []) {
        self.accounts = Self.normalized(accounts, key: \.host)
        self.sites = Self.normalized(sites, key: \.id)
    }

    /// The accounts that are still signed in, sorted by host.
    public var activeAccounts: [SyncedAccount] { accounts.filter { !$0.removed } }

    /// The sites that are still on the list, sorted by name (case-insensitive).
    public var activeSites: [SyncedSite] {
        sites.filter { !$0.removed }.sorted { $0.name.localizedCaseInsensitiveCompare($1.name) == .orderedAscending }
    }

    /// Records a change to an account, newer than anything already here.
    public mutating func upsert(_ account: SyncedAccount) {
        accounts = Self.normalized(accounts.filter { $0.host != account.host } + [account], key: \.host)
    }

    /// Records a change to a site, newer than anything already here.
    public mutating func upsert(_ site: SyncedSite) {
        sites = Self.normalized(sites.filter { $0.id != site.id } + [site], key: \.id)
    }

    /// Merges two states. Commutative, associative and idempotent, so the order devices sync in does not matter.
    public static func merged(_ a: DeviceState, _ b: DeviceState) -> DeviceState {
        DeviceState(
            accounts: pickLatest(a.accounts + b.accounts, key: \.host, precedes: accountPrecedes),
            sites: pickLatest(a.sites + b.sites, key: \.id, precedes: sitePrecedes))
    }

    // MARK: - Ordering

    /// The record that wins for a key: the later update. Equal times are broken by fields, so every device picks the same one.
    private static func accountPrecedes(_ x: SyncedAccount, _ y: SyncedAccount) -> Bool {
        (x.updatedAt, x.removed ? 1 : 0, x.provider, x.username) < (
            y.updatedAt, y.removed ? 1 : 0, y.provider, y.username
        )
    }

    private static func sitePrecedes(_ x: SyncedSite, _ y: SyncedSite) -> Bool {
        (x.updatedAt, x.removed ? 1 : 0, x.name, x.url, x.liveURL ?? "", x.branch + "\u{1}" + x.prefix)
            < (y.updatedAt, y.removed ? 1 : 0, y.name, y.url, y.liveURL ?? "", y.branch + "\u{1}" + y.prefix)
    }

    private static func pickLatest<T, K: Hashable>(
        _ items: [T], key: KeyPath<T, K>, precedes: (T, T) -> Bool
    ) -> [T] {
        var best: [K: T] = [:]
        for item in items {
            let k = item[keyPath: key]
            if let current = best[k], !precedes(current, item) { continue }
            best[k] = item
        }
        return best.keys.sorted { "\($0)" < "\($1)" }.map { best[$0]! }
    }

    private static func normalized<T, K: Hashable>(_ items: [T], key: KeyPath<T, K>) -> [T] {
        var seen: [K: T] = [:]
        for item in items { seen[item[keyPath: key]] = item }
        return seen.keys.sorted { "\($0)" < "\($1)" }.map { seen[$0]! }
    }
}

/// Address rules shared by the app: a live address is an http or https URL with a host.
public enum LiveAddress {
    public static func isValid(_ address: String) -> Bool {
        guard let url = URL(string: address.trimmingCharacters(in: .whitespacesAndNewlines)),
            let scheme = url.scheme?.lowercased(), scheme == "http" || scheme == "https",
            let host = url.host, !host.isEmpty
        else { return false }
        return true
    }
}
