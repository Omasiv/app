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

/// The sync of every site, as the sites list's button shows it (ADR 0239).
struct SitesSync: Equatable {
    private let named: [(name: String, sync: SiteSync)]

    init(_ named: [(name: String, sync: SiteSync)]) { self.named = named }

    static func == (a: SitesSync, b: SitesSync) -> Bool {
        a.named.elementsEqual(b.named) { $0.name == $1.name && $0.sync == $1.sync }
    }

    private var failed: [String] { named.filter { $0.sync.problem != nil }.map(\.name) }
    private var clashing: [String] { named.filter { !$0.sync.clashes.isEmpty }.map(\.name) }

    var isClean: Bool { failed.isEmpty && clashing.isEmpty }

    func glance(isWorking: Bool, justSynced: Bool) -> SyncGlance {
        SyncGlance(
            pending: named.reduce(0) { $0 + $1.sync.unsent }, incoming: named.contains { $0.sync.incoming },
            isWorking: isWorking, justSynced: justSynced, failed: !failed.isEmpty, hasConflicts: !clashing.isEmpty,
            noun: "draft")
    }

    /// Each site that needs the user, on a line of its own. Nil when none does.
    var problem: String? {
        let lines = named.compactMap { name, sync in
            sync.problem.map { "\(name): \($0)" } ?? (sync.clashes.isEmpty ? nil : "\(name): changed on two devices")
        }
        return lines.isEmpty ? nil : lines.joined(separator: "\n")
    }

    /// How a sync ended, in the bubble's few words.
    var ending: String {
        if !failed.isEmpty { return "Couldn't sync " + Self.names(failed) }
        if !clashing.isEmpty { return "Choose versions for " + Self.names(clashing) }
        return "Updated just now"
    }

    private static func names(_ names: [String]) -> String { names.count == 1 ? names[0] : "\(names.count) sites" }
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

    /// The sites with a copy on this device. The others have nothing to sync until they are downloaded.
    private var downloaded: [Site] { sites.filter(client.hasClone) }

    var sitesSync: SitesSync { SitesSync(sites.map { ($0.name, siteSyncs[$0.id] ?? SiteSync()) }) }

    /// What waits on each site, for the sites list's button. A host is asked again after two minutes, as for the Library.
    func readSitesWaiting() async {
        for site in downloaded {
            await readUnsent(site)
            if let last = siteChecked[site.id], Date().timeIntervalSince(last) < 120 { continue }
            siteChecked[site.id] = Date()
            await checkSiteIncoming(site)
        }
    }

    /// Syncs the list of sites, then every downloaded site, then reads the counts and the deploys again (ADR 0239). One
    /// site's failure or clash does not stop the others; each keeps its own.
    func syncSites() async {
        guard !isSyncingSites else { return }
        isSyncingSites = true
        defer { isSyncingSites = false }
        await refresh()
        await withTaskGroup(of: Void.self) { group in
            for (index, site) in downloaded.enumerated() {
                // Three at a time, so that many sites do not fill the network and the memory.
                if index >= 3 { await group.next() }
                group.addTask { await self.syncSite(site) }
            }
        }
        await refreshHealth(includeDeploy: true)
    }

    /// Notes a post open for editing, so that a sync takes what is typed in it.
    func postOpened(_ draft: PostDraft, of site: Site) {
        openPosts.removeAll { $0.draft == nil || $0.draft === draft }
        openPosts.append(OpenPost(siteID: site.id, draft: draft))
    }

    /// Copies a site that came from another device to this one.
    func download(_ site: Site) async throws {
        try await client.clone(site)
        siteContents[site.id, default: 0] += 1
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
            siteContents[site.id, default: 0] += 1
            record(.sync, .sync, site: site, ok: true, message: "Synced \(site.name)")
            await outbox.releaseLinks(site.id)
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
