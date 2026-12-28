import Foundation
import OmasivKit
import OmasivSync

extension AppModel: OutboxHost {
    var sharesOutbox: Bool { iCloudSync }

    var outboxSites: [Site] { sites.filter(client.hasClone) }

    func outboxSignIn(dest: String, account name: String) async -> (address: String, secret: String)? {
        guard let d = CrossPostDestination(rawValue: dest), let account = crossPostAccount(d, identity: name),
            let secret = await serviceSecret(account)
        else { return nil }
        switch d {
        case .bluesky: return (secret.username, secret.token)
        case .fediverse: return (account.address, secret.token)
        case .micropub: return (account.address.isEmpty ? account.identity : account.address, secret.token)
        case .devto: return ("", secret.token)
        }
    }

    func outboxUsing(dest: String, account name: String, _ call: @MainActor () async throws -> Void) async throws {
        let account = CrossPostDestination(rawValue: dest).flatMap { crossPostAccount($0, identity: name) }
        try await accountQueue.using(account?.id, call)
    }

    func outboxSent(_ job: OutboxJob, _ sent: OutboxSent) async {
        if job.dest == CrossPostDestination.bluesky.rawValue,
            let account = crossPostAccount(.bluesky, identity: job.account)
        {
            await keepBlueskySession(account, metadata: sent.metadata, credentials: sent.credentials)
        }
        guard let now = sent.jobs.first, now.state == "posted", let site = sites.first(where: { $0.id.uuidString == job.site })
        else { return }
        record(
            .publish, .crossPost, site: site, ok: true, message: job.title, dest: job.dest,
            address: now.address?.absoluteString)
    }

    /// Saves the links of a site's posts. Its open posts are held meanwhile, and read again with the links in them.
    func outboxSaveLinks(_ site: Site) async throws {
        let linked = try await usingBluesky { signIn in
            let linked = try await holdingPosts(of: site) {
                try await self.client.outboxSaveLinks(
                    site, session: signIn?.session ?? ("", ""), author: SitePostView.author(of: site, in: self))
            }
            if let account = signIn?.account {
                await keepBlueskySession(account, metadata: linked.metadata, credentials: linked.credentials)
            }
            return linked
        }
        for path in linked.records {
            recordsWaiting[Self.recordKey(site, path)] = "The record could not be written."
        }
        if linked.saved > 0 { siteSyncs[site.id, default: SiteSync()].syncedAt = Date() }
    }

    func outboxStarted() { Task { await notifications.askIfNeeded(for: .crossPosts) } }

    func outboxEnded(_ run: OutboxRun) async { await notifications.tell(run) }
}
