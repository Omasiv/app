import Foundation
import OmasivKit
import OmasivSync

/// The feed of everyone that an account of the user follows (ADR 0157). The feed is in the Reader's repository, and names the account.
/// The sign-in stays with the accounts.
enum Following {
    /// What to follow for an account. Nil when its service has nobody to follow.
    static func feed(of account: SyncedServiceAccount) -> ReaderCandidate? {
        switch Service(rawValue: account.service) {
        case .bluesky:
            return ReaderCandidate(
                kind: ReaderSource.blueskyFollowing, url: "at://\(account.identity)", title: account.label)
        case .fediverse:
            guard let name = account.identity.split(separator: "@").first else { return nil }
            return ReaderCandidate(
                kind: ReaderSource.fediverseFollowing, url: "\(account.address)/@\(name)", title: account.label)
        default: return nil
        }
    }

    static func account(of feed: ReaderSource, in accounts: [SyncedServiceAccount]) -> SyncedServiceAccount? {
        accounts.first {
            guard let wanted = Self.feed(of: $0) else { return false }
            return wanted.kind == feed.kind && wanted.url == feed.url
        }
    }

    static func service(of feed: ReaderSource) -> Service {
        feed.kind == ReaderSource.blueskyFollowing ? .bluesky : .fediverse
    }

    /// Where the people are: Bluesky, or the server.
    static func place(_ feed: ReaderSource) -> String {
        service(of: feed) == .bluesky ? "Bluesky" : URL(string: feed.url)?.host() ?? "Fediverse"
    }
}

extension AppModel {
    /// The accounts whose feed can be added and is not there yet.
    var followingToAdd: [(account: SyncedServiceAccount, feed: ReaderCandidate)] {
        services.compactMap { account in
            guard let service = Service(rawValue: account.service), Service.shown.contains(service),
                let feed = Following.feed(of: account),
                !reader.following.contains(where: { $0.kind == feed.kind && $0.url == feed.url })
            else { return nil }
            return (account, feed)
        }
    }

    /// The form that signs in to a feed's account. Nil when this build can't sign in there.
    func signInForm(for feed: ReaderSource) -> SettingsForm? {
        let service = Following.service(of: feed)
        guard Service.shown.contains(service) else { return nil }
        return Following.account(of: feed, in: services).map { .editService($0.id) } ?? .addService(service)
    }

    /// Asks for new posts with the feed's account, and keeps the session when the service renewed it.
    /// - Returns: false when the user has to sign in first.
    func refreshFollowing(_ feed: ReaderSource) async throws -> Bool {
        guard let account = Following.account(of: feed, in: services), let service = Service(rawValue: account.service)
        else { return false }
        let key = service.secretKey(account.id)
        guard let saved = try await credentials.load(key: key) else { return false }
        let got = try await reader.keeper.refreshFollowing(
            feed.id, account: service == .bluesky ? saved.username : account.address, secret: saved.token)
        if !got.secret.isEmpty, got.secret != saved.token || got.account != saved.username {
            // The user can have signed in again or out since.
            if try await credentials.load(key: key) == saved {
                var renewed = saved
                (renewed.username, renewed.token) = (got.account, got.secret)
                try await credentials.save(renewed, key: key)
            }
        }
        return !got.signIn
    }
}
