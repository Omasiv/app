import Foundation
import OmasivKit
import OmasivSync

/// How an account's sign-in stands on this device (ADR 0125).
enum SignInState: Equatable {
    case signedIn
    /// A token the user pasted. The host is not asked about it.
    case token
    /// The host no longer accepts the sign-in.
    case expired
    /// The account came from another device, and this one has no sign-in for it.
    case missing

    var title: String {
        switch self {
        case .signedIn: "Signed in"
        case .token: "Token"
        case .expired: "Sign-in expired"
        case .missing: "Needs sign-in"
        }
    }

    var needsAttention: Bool { self == .expired || self == .missing }
}

/// The git accounts as the settings show them: who is signed in, what each is used for, and who its commits are by.
struct GitAccounts: Equatable {
    struct Row: Identifiable, Equatable {
        let account: SyncedAccount
        let state: SignInState
        let avatar: URL?
        /// The sites that use the account.
        let uses: String
        /// The sites its identity covers. The default identity covers every site that has no other.
        let identityUses: String
        let commitsAs: String?
        let isDefault: Bool
        /// What the confirmation says before signing out.
        let signOutMessage: String

        var id: UUID { account.id }
    }

    let rows: [Row]

    /// - Parameters:
    ///   - present: the accounts this device has a sign-in for.
    ///   - checks: what the hosts said, for the accounts that were asked about.
    ///   - shared: the accounts whose sign-out reaches the user's other devices.
    init(
        accounts: [SyncedAccount], sites: [Site], present: Set<UUID>, checks: [UUID: AccountCheck], shared: Set<UUID>
    ) {
        let standard = Self.defaultAccount(accounts, sites: sites)?.id
        rows = accounts.map { account in
            let mine = sites.filter { $0.accountID == account.id }.map(\.name)
            let uses = mine.isEmpty ? "No sites" : mine.joined(separator: ", ")
            let isDefault = account.id == standard
            var avatar: URL?
            if case .working(let picture) = checks[account.id] { avatar = picture }
            return Row(
                account: account,
                state: Self.state(account, isPresent: present.contains(account.id), check: checks[account.id]),
                avatar: avatar, uses: uses,
                identityUses: isDefault ? Self.defaultUses(account, among: accounts, sites: sites) : uses,
                commitsAs: Self.commitsAs(account), isDefault: isDefault,
                signOutMessage: Self.signOutMessage(sites: mine, shared: shared.contains(account.id)))
        }
    }

    /// The account most sites use; on a tie, the first.
    static func defaultAccount(_ accounts: [SyncedAccount], sites: [Site]) -> SyncedAccount? {
        var best: (account: SyncedAccount, count: Int)?
        for account in accounts {
            let count = sites.count { $0.accountID == account.id }
            if best.map({ count > $0.count }) ?? true { best = (account, count) }
        }
        return best?.account
    }

    /// Two letters to show when there is no picture.
    static func initials(_ name: String) -> String {
        String(name.prefix { $0 != "@" }.prefix(2)).uppercased()
    }

    /// What to say when the user meant to renew one account and signed in to another.
    static func noteAfterSignIn(wanted: SyncedAccount, got: SyncedAccount) -> String? {
        wanted.id == got.id
            ? nil : "You signed in as \(got.username). \(wanted.username) still needs signing in."
    }

    private static func state(_ account: SyncedAccount, isPresent: Bool, check: AccountCheck?) -> SignInState {
        if !isPresent { return .missing }
        if check == .refused { return .expired }
        return SignInHost(rawValue: account.provider) == nil ? .token : .signedIn
    }

    private static func defaultUses(_ account: SyncedAccount, among accounts: [SyncedAccount], sites: [Site]) -> String
    {
        let others = sites.filter { $0.accountID != nil && $0.accountID != account.id }.map(\.name)
        if accounts.count > 1, !others.isEmpty { return "All sites except \(others.joined(separator: ", "))" }
        return sites.isEmpty ? "No sites" : "All sites"
    }

    private static func commitsAs(_ account: SyncedAccount) -> String? {
        let parts = [account.authorName, account.authorEmail.isEmpty ? "" : "<\(account.authorEmail)>"]
            .filter { !$0.isEmpty }
        return parts.isEmpty ? nil : "commits as \(parts.joined(separator: " "))"
    }

    private static func signOutMessage(sites: [String], shared: Bool) -> String {
        let after = shared ? " Your other devices are signed out too." : ""
        switch sites.count {
        case 0:
            return "You can sign in again later.\(after)"
        case 1:
            return
                "\(sites[0]) uses this account. It stays on this device, and signing in to it again reconnects it.\(after)"
        default:
            return
                "\(names(sites)) use this account. They stay on this device, and signing in to it again reconnects them.\(after)"
        }
    }

    /// "A and B", "A, B and C", "A, B and 2 more".
    private static func names(_ sites: [String]) -> String {
        sites.count <= 3
            ? "\(sites.dropLast().joined(separator: ", ")) and \(sites[sites.count - 1])"
            : "\(sites[0]), \(sites[1]) and \(sites.count - 2) more"
    }
}

/// Which accounts a site can use, and whether its settings ask (ADR 0125).
struct SiteAccountChoice {
    /// The accounts on the site's host.
    let options: [SyncedAccount]
    /// The site names an account that is no longer signed in.
    let signedOut: Bool
    /// True when there are several accounts to choose from, or the site's own is signed out.
    let isShown: Bool

    init(site: Site, accounts: [SyncedAccount]) {
        options = accounts.filter { $0.host.lowercased() == site.host }
        signedOut = site.accountID.map { id in !accounts.contains { $0.id == id } } ?? false
        isShown = options.count > 1 || signedOut
    }
}
