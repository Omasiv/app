import Foundation

/// A signed-in account on this device or another one. It holds no secret: the token is in the keychain. A host can have
/// several accounts (ADR 0125).
public struct SyncedAccount: Codable, Equatable, Hashable, Identifiable, Sendable {
    /// Derived from the host and the username, so it is not kept in the record.
    public let id: UUID
    /// The git host the account is for, e.g. "github.com".
    public let host: String
    /// "github", "gitlab" or "token".
    public var provider: String
    public let username: String
    /// The name the user gave the account. It starts as "username@host".
    public var label: String
    /// The name and email for commits made with this account. "" leaves them to the app.
    public var authorName: String
    public var authorEmail: String
    public var updatedAt: Date
    /// True once the account has been removed. The record is kept so the removal reaches the other devices.
    public var removed: Bool

    private enum CodingKeys: String, CodingKey {
        case host, provider, username, label, authorName, authorEmail, updatedAt, removed
    }

    public init(
        host: String, provider: String, username: String, label: String? = nil, authorName: String = "",
        authorEmail: String = "", updatedAt: Date, removed: Bool = false
    ) {
        self.id = AccountIdentity.id(host: host, username: username)
        self.host = host
        self.provider = provider
        self.username = username
        self.label = label ?? "\(username)@\(host)"
        self.authorName = authorName
        self.authorEmail = authorEmail
        self.updatedAt = updatedAt
        self.removed = removed
    }

    /// Records written before accounts had a label or an author decode with the defaults.
    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.init(
            host: try c.decode(String.self, forKey: .host),
            provider: try c.decode(String.self, forKey: .provider),
            username: try c.decode(String.self, forKey: .username),
            label: try c.decodeIfPresent(String.self, forKey: .label),
            authorName: try c.decodeIfPresent(String.self, forKey: .authorName) ?? "",
            authorEmail: try c.decodeIfPresent(String.self, forKey: .authorEmail) ?? "",
            updatedAt: try c.decode(Date.self, forKey: .updatedAt),
            removed: try c.decode(Bool.self, forKey: .removed))
    }
}

/// A site on this device or another one. Each device clones the site for itself.
public struct SyncedSite: Codable, Equatable, Identifiable, Sendable {
    public internal(set) var id: UUID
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
    /// The project's name on the host, for display: its id may not say what it is.
    public var deployProjectName: String?
    /// The deploy token the site uses, when one was chosen (ADR 0126).
    public var deployTokenID: UUID?
    /// The account the site signs in with, when one was chosen (ADR 0125).
    public var accountID: UUID?
    /// True once the site has been removed. The record is kept so the removal reaches the other devices.
    public var removed: Bool

    public static let defaultBranch = "main"
    public static let defaultPrefix = "omasiv"

    public init(
        id: UUID, name: String, url: String, liveURL: String? = nil, branch: String = defaultBranch,
        prefix: String = defaultPrefix, deployHost: String? = nil, deployProject: String? = nil,
        accountID: UUID? = nil, updatedAt: Date, removed: Bool = false
    ) {
        self.id = id
        self.name = name
        self.url = url
        self.liveURL = liveURL
        self.branch = branch
        self.prefix = prefix
        self.deployHost = deployHost
        self.deployProject = deployProject
        self.accountID = accountID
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
        deployProjectName = try c.decodeIfPresent(String.self, forKey: .deployProjectName)
        deployTokenID = try c.decodeIfPresent(UUID.self, forKey: .deployTokenID)
        accountID = try c.decodeIfPresent(UUID.self, forKey: .accountID)
        updatedAt = try c.decode(Date.self, forKey: .updatedAt)
        removed = try c.decode(Bool.self, forKey: .removed)
    }

    /// The git host, in lower case. "" when the address has none.
    var host: String { URL(string: url)?.host?.lowercased() ?? "" }

    private static func orDefault(_ value: String?, _ fallback: String) -> String {
        guard let value, !value.trimmingCharacters(in: .whitespaces).isEmpty else { return fallback }
        return value
    }
}

/// What the user has on their devices: the accounts and the sites. Merging two states never loses a change: for each
/// record the later update wins, so changes made on two devices both survive.
public struct DeviceState: Codable, Equatable, Sendable {
    /// One record per account ID, sorted by ID.
    public private(set) var accounts: [SyncedAccount]
    /// One record per site ID, sorted by ID.
    public private(set) var sites: [SyncedSite]
    /// One record per deploy token ID, sorted by ID.
    public private(set) var deployTokens: [SyncedDeployToken]
    /// One record per service account ID, sorted by ID.
    public private(set) var services: [SyncedServiceAccount]
    /// Where the Library and the Reader are kept, at most one record for each.
    public private(set) var repositories: [SyncedRepository]
    /// One record per pinned collection, sorted by ID.
    public private(set) var pins: [SyncedPin]

    public init(
        accounts: [SyncedAccount] = [], sites: [SyncedSite] = [], deployTokens: [SyncedDeployToken] = [],
        services: [SyncedServiceAccount] = [], repositories: [SyncedRepository] = [], pins: [SyncedPin] = []
    ) {
        self.accounts = Self.normalized(accounts, key: \.id)
        self.sites = Self.normalized(sites, key: \.id)
        self.deployTokens = Self.normalized(deployTokens, key: \.id)
        self.services = Self.normalized(services, key: \.id)
        self.repositories = Self.normalized(repositories, key: \.id)
        self.pins = Self.normalized(pins, key: \.id)
    }

    /// A list written before deploy tokens, services, repositories or pins had records has none.
    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.init(
            accounts: try c.decode([SyncedAccount].self, forKey: .accounts),
            sites: try c.decode([SyncedSite].self, forKey: .sites),
            deployTokens: try c.decodeIfPresent([SyncedDeployToken].self, forKey: .deployTokens) ?? [],
            services: try c.decodeIfPresent([SyncedServiceAccount].self, forKey: .services) ?? [],
            repositories: try c.decodeIfPresent([SyncedRepository].self, forKey: .repositories) ?? [],
            pins: try c.decodeIfPresent([SyncedPin].self, forKey: .pins) ?? [])
    }

    /// The accounts that are still signed in, sorted by host, then username.
    public var activeAccounts: [SyncedAccount] {
        accounts.filter { !$0.removed }.sorted {
            ($0.host.lowercased(), $0.username.lowercased()) < ($1.host.lowercased(), $1.username.lowercased())
        }
    }

    /// The account a site signs in with (ADR 0125): the one it names, or the only one on its host. With several to choose
    /// from it is none until the user chooses. A site keeps an account that is signed out, so it never moves to another
    /// by itself. An account is never used for a host that is not its own.
    public func accountID(for site: SyncedSite) -> UUID? {
        let host = site.host
        let onHost = accounts.filter { $0.host.lowercased() == host }
        if let named = site.accountID { return onHost.contains { $0.id == named } ? named : nil }
        let active = onHost.filter { !$0.removed }
        return active.count == 1 ? active[0].id : nil
    }

    /// Gives an account to the sites on its host that name none, so that adding another account there does not change
    /// what they use.
    public func namingAccounts(on host: String, as id: UUID, now: Date) -> DeviceState {
        var result = self
        for var site in activeSites where site.accountID == nil && site.host == host.lowercased() {
            site.accountID = id
            site.updatedAt = now
            result.upsert(site)
        }
        return result
    }

    /// The deploy tokens that have not been removed, sorted by host, then label.
    public var activeDeployTokens: [SyncedDeployToken] {
        deployTokens.filter { !$0.removed }.sorted {
            ($0.host, $0.label.lowercased(), $0.id.uuidString) < ($1.host, $1.label.lowercased(), $1.id.uuidString)
        }
    }

    /// The deploy token a site uses (ADR 0126), by the rules of `accountID(for:)`: the one it names, or the only one for
    /// its deploy host. A site keeps a token that was removed, and a token is never used for another host.
    public func deployTokenID(for site: SyncedSite) -> UUID? {
        guard let host = site.deployHost else { return nil }
        let onHost = deployTokens.filter { $0.host == host }
        if let named = site.deployTokenID { return onHost.contains { $0.id == named } ? named : nil }
        let active = onHost.filter { !$0.removed }
        return active.count == 1 ? active[0].id : nil
    }

    /// Gives a deploy token to the sites on its host that name none, as `namingAccounts` does for an account.
    public func namingDeployTokens(on host: String, as id: UUID, now: Date) -> DeviceState {
        var result = self
        for var site in activeSites where site.deployTokenID == nil && site.deployHost == host {
            site.deployTokenID = id
            site.updatedAt = now
            result.upsert(site)
        }
        return result
    }

    /// The service accounts that have not been removed, sorted by service, then label.
    public var activeServices: [SyncedServiceAccount] {
        services.filter { !$0.removed }.sorted {
            ($0.service, $0.label.lowercased(), $0.id.uuidString)
                < ($1.service, $1.label.lowercased(), $1.id.uuidString)
        }
    }

    /// The sites that are still on the list, sorted by name (case-insensitive).
    public var activeSites: [SyncedSite] {
        sites.filter { !$0.removed }.sorted { $0.name.localizedCaseInsensitiveCompare($1.name) == .orderedAscending }
    }

    /// The collections that are pinned, in the order they were pinned.
    public var activePins: [SyncedPin] {
        pins.filter { !$0.removed }.sorted { ($0.pinnedAt, $0.id) < ($1.pinnedAt, $1.id) }
    }

    /// Records a change to a pin, newer than anything already here.
    public mutating func upsert(_ pin: SyncedPin) {
        pins = Self.normalized(pins.filter { $0.id != pin.id } + [pin], key: \.id)
    }

    /// Records a change to an account, newer than anything already here.
    public mutating func upsert(_ account: SyncedAccount) {
        accounts = Self.normalized(accounts.filter { $0.id != account.id } + [account], key: \.id)
    }

    /// Records a change to a deploy token, newer than anything already here.
    public mutating func upsert(_ token: SyncedDeployToken) {
        deployTokens = Self.normalized(deployTokens.filter { $0.id != token.id } + [token], key: \.id)
    }

    /// Records a change to a service account, newer than anything already here.
    public mutating func upsert(_ account: SyncedServiceAccount) {
        services = Self.normalized(services.filter { $0.id != account.id } + [account], key: \.id)
    }

    /// Records where the Library or the Reader is kept, newer than anything already here.
    public mutating func upsert(_ repository: SyncedRepository) {
        repositories = Self.normalized(repositories.filter { $0.id != repository.id } + [repository], key: \.id)
    }

    /// Records a change to a site, newer than anything already here.
    public mutating func upsert(_ site: SyncedSite) {
        sites = Self.normalized(sites.filter { $0.id != site.id } + [site], key: \.id)
    }

    /// Writes down the account and the deploy token each site uses, for the sites that name none: the ones `other` names
    /// for the same site, or the only ones on its hosts here. Call it on both sides before a merge, which can bring a host
    /// a second one, or a list an older build saved without them. The update time stays as it is, so this never wins over
    /// a change the user made (ADR 0125, 0126).
    func namingChoices(knownTo other: DeviceState) -> DeviceState {
        let known = Dictionary(other.sites.map { ($0.id, $0) }, uniquingKeysWith: { first, _ in first })
        var result = self
        for site in activeSites {
            let theirs = known[site.id]
            var named = site
            named.accountID = site.accountID ?? theirs?.accountID ?? accountID(for: site)
            if let theirs, theirs.deployHost == site.deployHost {
                named.deployTokenID = site.deployTokenID ?? theirs.deployTokenID
                if theirs.deployProject == site.deployProject {
                    named.deployProjectName = site.deployProjectName ?? theirs.deployProjectName
                }
            }
            named.deployTokenID = named.deployTokenID ?? deployTokenID(for: site)
            if named != site { result.upsert(named) }
        }
        return result
    }

    /// Merges what two devices have, keeping the account and the deploy token each one's sites use.
    public static func mergedKeepingChoices(_ a: DeviceState, _ b: DeviceState) -> DeviceState {
        merged(a.namingChoices(knownTo: b), b.namingChoices(knownTo: a))
    }

    /// Merges two states. Commutative, associative and idempotent, so the order devices sync in does not matter.
    public static func merged(_ a: DeviceState, _ b: DeviceState) -> DeviceState {
        DeviceState(
            accounts: pickLatest(a.accounts + b.accounts, key: \.id, precedes: accountPrecedes),
            sites: pickLatest(a.sites + b.sites, key: \.id, precedes: sitePrecedes),
            deployTokens: pickLatest(a.deployTokens + b.deployTokens, key: \.id, precedes: deployTokenPrecedes),
            services: pickLatest(a.services + b.services, key: \.id, precedes: servicePrecedes),
            repositories: pickLatest(a.repositories + b.repositories, key: \.id, precedes: repositoryPrecedes),
            pins: pickLatest(a.pins + b.pins, key: \.id, precedes: pinPrecedes))
    }

    // MARK: - Ordering

    /// The record that wins for a key: the later update. Equal times are broken by fields, so every device picks the same one.
    private static func accountPrecedes(_ x: SyncedAccount, _ y: SyncedAccount) -> Bool {
        (x.updatedAt, x.removed ? 1 : 0, rest(of: x)) < (y.updatedAt, y.removed ? 1 : 0, rest(of: y))
    }

    private static func sitePrecedes(_ x: SyncedSite, _ y: SyncedSite) -> Bool {
        (x.updatedAt, x.removed ? 1 : 0, rest(of: x)) < (y.updatedAt, y.removed ? 1 : 0, rest(of: y))
    }

    private static func deployTokenPrecedes(_ x: SyncedDeployToken, _ y: SyncedDeployToken) -> Bool {
        (x.updatedAt, x.removed ? 1 : 0, rest(of: x)) < (y.updatedAt, y.removed ? 1 : 0, rest(of: y))
    }

    private static func servicePrecedes(_ x: SyncedServiceAccount, _ y: SyncedServiceAccount) -> Bool {
        (x.updatedAt, x.removed ? 1 : 0, rest(of: x)) < (y.updatedAt, y.removed ? 1 : 0, rest(of: y))
    }

    private static func repositoryPrecedes(_ x: SyncedRepository, _ y: SyncedRepository) -> Bool {
        (x.updatedAt, rest(of: x)) < (y.updatedAt, rest(of: y))
    }

    private static func pinPrecedes(_ x: SyncedPin, _ y: SyncedPin) -> Bool {
        (x.updatedAt, x.removed ? 1 : 0, x.pinnedAt, rest(of: x))
            < (y.updatedAt, y.removed ? 1 : 0, y.pinnedAt, rest(of: y))
    }

    /// Every other field in a fixed order, so records that differ in any of them have one order on every device.
    private static func rest(of a: SyncedAccount) -> String {
        [a.provider, a.username, a.host, a.label, a.authorName, a.authorEmail].joined(separator: "\u{1}")
    }

    private static func rest(of t: SyncedDeployToken) -> String {
        ([t.host, t.label, t.accountID] + t.accounts.flatMap { [$0.id, $0.name] }).joined(separator: "\u{1}")
    }

    private static func rest(of a: SyncedServiceAccount) -> String {
        [a.service, a.identity, a.label, a.address, a.region].joined(separator: "\u{1}")
    }

    private static func rest(of r: SyncedRepository) -> String {
        [r.url, r.branch, r.accountID?.uuidString ?? ""].joined(separator: "\u{1}")
    }

    private static func rest(of p: SyncedPin) -> String {
        [p.pin.label, p.pin.icon].joined(separator: "\u{1}")
    }

    private static func rest(of s: SyncedSite) -> String {
        [
            s.name, s.url, s.liveURL ?? "", s.branch, s.prefix, s.deployHost ?? "", s.deployProject ?? "",
            s.accountID?.uuidString ?? "", s.deployTokenID?.uuidString ?? "", s.deployProjectName ?? "",
        ].joined(separator: "\u{1}")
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
