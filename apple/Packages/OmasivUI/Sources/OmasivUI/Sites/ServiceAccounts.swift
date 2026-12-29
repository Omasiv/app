import Foundation
import OmasivKit
import OmasivSync

extension Service {
    /// Whether Bluesky's servers can read the app's file on omasiv.com. Without it no sign-in works, so Bluesky is not
    /// shown (ADR 0129). The file is live, and Bluesky's server accepted it on 2026-12-29.
    static let blueskyIsReady = true

    /// The services the settings show.
    static var shown: [Service] { allCases.filter { $0 != .bluesky || blueskyIsReady || hasDevelopmentSignIn } }

    /// A debug build signs in to Bluesky without the file (ADR 0156).
    static var hasDevelopmentSignIn: Bool {
        #if DEBUG
            true
        #else
            false
        #endif
    }
}

/// One service's accounts as the settings show them: what each is used for, and what can be done with it (ADR 0128).
struct ServiceAccounts: Equatable {
    struct Row: Identifiable, Equatable {
        let account: SyncedServiceAccount
        let service: Service
        /// Nil until the sites have been read, and for a storage, which no site can choose yet.
        let uses: String?
        /// When this device signed in, for a sign-in that ends.
        let note: String?
        /// What needs the user's attention.
        let badge: String?
        let editTitle: String
        let removeTitle: String
        /// What the confirmation says before removing the account.
        let removeMessage: String

        var id: UUID { account.id }
    }

    let rows: [Row]

    /// - Parameters:
    ///   - uses: the names of the sites that use each account. Nil until they have been read.
    ///   - present: the accounts whose secret this device has.
    ///   - shared: the accounts whose removal reaches the user's other devices.
    ///   - sessionEnds: when each Bluesky sign-in on this device ends.
    init(
        service: Service, accounts: [SyncedServiceAccount], uses: [UUID: [String]]?, present: Set<UUID>,
        shared: Set<UUID>, sessionEnds: [UUID: Date], now: Date = Date(), locale: Locale = .current
    ) {
        rows = accounts.filter { $0.service == service.rawValue }.map { account in
            let isHere = present.contains(account.id)
            let sites = uses.map { $0[account.id] ?? [] }
            let end = isHere ? sessionEnds[account.id] : nil
            return Row(
                account: account, service: service,
                uses: service == .storage ? nil : sites.map(Self.usesText),
                note: end.map {
                    let start = $0.addingTimeInterval(-Service.blueskySessionLength)
                    return "Signed in \(start.formatted(.dateTime.day().month(.wide).locale(locale)))"
                },
                badge: Self.badge(service, isHere: isHere, hasEnded: end.map { $0 <= now } ?? false),
                editTitle: Self.editTitle(service, isHere: isHere),
                removeTitle: service.usesBrowser ? "Sign out" : "Remove",
                removeMessage: Self.removeMessage(service, sites: sites, shared: shared.contains(account.id)))
        }
    }

    /// The sites that name each account, by their names.
    static func uses(
        of accounts: [SyncedServiceAccount], in sites: [(name: String, services: SiteServices)]
    ) -> [UUID: [String]] {
        var found: [UUID: [String]] = [:]
        for account in accounts {
            found[account.id] = sites.filter { names($0.services, account) }.map(\.name)
        }
        return found
    }

    private static func names(_ site: SiteServices, _ account: SyncedServiceAccount) -> Bool {
        switch Service(rawValue: account.service) {
        case .bluesky: site.bluesky.contains(account.identity)
        case .fediverse: site.fediverse.lowercased() == account.identity.lowercased()
        case .micropub: site.micropub == account.identity
        case .devto: site.devto.lowercased() == account.identity.lowercased()
        case .storage, nil: false
        }
    }

    private static func usesText(_ sites: [String]) -> String {
        sites.isEmpty ? "Not used by any site yet" : "Used by \(sites.joined(separator: ", "))"
    }

    private static func badge(_ service: Service, isHere: Bool, hasEnded: Bool) -> String? {
        if !isHere { return service == .bluesky ? "Not signed in on this device" : "Not on this device" }
        return hasEnded ? "Sign in again" : nil
    }

    private static func editTitle(_ service: Service, isHere: Bool) -> String {
        switch service {
        case .bluesky, .fediverse: isHere ? "Sign in again" : "Sign in"
        case .storage: "Edit"
        case .micropub: "Replace token"
        case .devto: "Replace key"
        }
    }

    private static func removeMessage(_ service: Service, sites: [String]?, shared: Bool) -> String {
        let after = shared ? " Your other devices lose it too." : ""
        if service == .storage { return "The files in the storage stay as they are.\(after)" }
        let what =
            switch sites?.count {
            case nil: "A site that uses this account can't post with it until you choose another."
            case 0: "No site uses this account."
            case 1: "\(sites![0]) uses this account. It can't post with it until you choose another."
            default:
                "\(SiteNames.joined(sites!)) use this account. They can't post with it until you choose another."
            }
        return "\(what)\(after) Sites that aren't on this device are not listed."
    }
}
