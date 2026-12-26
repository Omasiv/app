import Foundation
import OmasivKit

/// A site's sync, as its button shows it (ADR 0220).
struct SiteSync: Equatable {
    /// The drafts with saves that are not on the host.
    var unsent = 0
    /// The host has something this device does not.
    var incoming = false
    var isWorking = false
    /// Set for a moment after a sync that worked.
    var justSynced = false
    var problem: String?
    /// The files changed on two devices, to choose a version of before the drafts can go.
    var clashes: [DraftDetail] = []
    /// When a sync last changed what this device has; open posts are read again.
    var syncedAt: Date?

    var glance: SyncGlance {
        SyncGlance(
            pending: unsent, incoming: incoming, isWorking: isWorking, justSynced: justSynced, failed: problem != nil,
            hasConflicts: !clashes.isEmpty, noun: "draft")
    }

    /// With nothing to do the button would only take room (ADR 0177).
    var showsButton: Bool {
        unsent > 0 || incoming || isWorking || justSynced || problem != nil || !clashes.isEmpty
    }
}

/// A post open for editing. The page owns it; this only finds it.
struct OpenPost {
    let siteID: UUID
    weak var draft: PostDraft?
}

extension AppModel {
    /// Counts the drafts with saves that are not on the host. Reads this device's copy.
    func readUnsent(_ site: Site) async {
        guard let names = try? await client.unpushedDrafts(site) else { return }
        siteSyncs[site.id, default: SiteSync()].unsent = names.count
    }

    /// Asks the host whether it has something new, without fetching. Offline or signed out, it stays quiet.
    func checkSiteIncoming(_ site: Site) async {
        guard let incoming = try? await client.incoming(site) else { return }
        siteSyncs[site.id, default: SiteSync()].incoming = incoming
    }

    /// Notes a post open for editing, so that a sync takes what is typed in it.
    func postOpened(_ draft: PostDraft, of site: Site) {
        openPosts.removeAll { $0.draft == nil || $0.draft === draft }
        openPosts.append(OpenPost(siteID: site.id, draft: draft))
    }

    /// Fetches the site and sends its drafts. Files changed on two devices are left in `clashes`, and nothing is sent,
    /// unless choices has a version for each.
    func syncSite(_ site: Site, choices: [String: [String: VersionChoice]] = [:]) async {
        guard !fetching.contains(site.id) else { return }
        fetching.insert(site.id)
        var sync = siteSyncs[site.id] ?? SiteSync()
        sync.isWorking = true
        sync.justSynced = false
        sync.problem = nil
        siteSyncs[site.id] = sync
        defer { fetching.remove(site.id) }

        for post in openPosts where post.siteID == site.id { await post.draft?.settle() }
        do {
            try await client.sync(site, choices: choices, author: SitePostView.author(of: site, in: self))
            sync.clashes = []
            sync.incoming = false
            sync.justSynced = true
            sync.syncedAt = Date()
            record(.sync, .sync, site: site, ok: true, message: "Synced \(site.name)")
        } catch {
            if let clashes = (error as? OmasivError)?.versionsToChoose {
                sync.clashes = clashes
            } else {
                sync.problem = Self.syncProblem(error)
                record(.sync, .sync, site: site, ok: false, message: Self.syncProblem(error))
            }
        }
        sync.isWorking = false
        // A save during the sync is still to send.
        if let names = try? await client.unpushedDrafts(site) { sync.unsent = names.count }
        siteSyncs[site.id] = sync
        guard sync.justSynced else { return }
        Task {
            try? await Task.sleep(for: .seconds(1.5))
            siteSyncs[site.id]?.justSynced = false
        }
    }

    nonisolated static func syncProblem(_ error: Error) -> String {
        if let code = (error as? OmasivError)?.code, code == "stale" || code == "rejected" {
            return "The site changed on the host during the sync. Sync again."
        }
        return describe(error)
    }
}
