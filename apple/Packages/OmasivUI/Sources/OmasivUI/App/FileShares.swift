import Foundation
import Observation
import OmasivInbox
import OmasivKit

/// What the files from other apps need from the app to get to their site.
@MainActor
protocol FileShareHost: AnyObject {
    /// The sites that can take files on this device.
    var sitesForFiles: [Site] { get }
    func hasNetworkNow() async -> Bool
    /// Adds a file to the published site.
    func addShared(_ data: Data, name: String, to site: Site) async throws
}

/// The files that other apps shared to a site, until they are there (ADR 0262).
@MainActor
@Observable
final class FileShares {
    private(set) var waiting: [SharedFiles] = []
    /// The share that is being added now.
    private(set) var sending: UUID?
    @ObservationIgnored weak var host: (any FileShareHost)?
    @ObservationIgnored private let inbox: FileInbox?
    @ObservationIgnored private var isSending = false

    init(inbox: FileInbox?) { self.inbox = inbox }

    /// Tells the share extension which sites there are.
    func offerSites() {
        guard let inbox, let host else { return }
        try? inbox.offer(host.sitesForFiles.map { SharedSite(id: $0.id, name: $0.name) })
    }

    private func read() { waiting = inbox?.all() ?? [] }

    /// Adds what waits to its sites. A file stays until it is there, so a failure or a quit loses nothing.
    func send() async {
        guard let inbox, let host, !isSending else { return }
        isSending = true
        defer { isSending = false }
        inbox.removeLeftovers()
        read()
        guard !waiting.isEmpty, await host.hasNetworkNow() else { return }
        var tried: Set<UUID> = []
        // More may come in while a file is being added.
        while let share = inbox.all().first(where: { !tried.contains($0.id) }) {
            tried.insert(share.id)
            sending = share.id
            let problem = await send(share, with: host, from: inbox)
            try? inbox.setProblem(problem, of: share.id)
            sending = nil
            read()
        }
    }

    /// Goes on after a file that fails, and gives the last reason.
    private func send(_ share: SharedFiles, with host: any FileShareHost, from inbox: FileInbox) async -> String? {
        guard let site = host.sitesForFiles.first(where: { $0.id == share.site.id }) else {
            return "This site is not on this device any more."
        }
        var problem: String?
        for name in share.files {
            // The user may have removed it meanwhile.
            guard inbox.all().contains(where: { $0.id == share.id }) else { return nil }
            do {
                try await host.addShared(try inbox.data(name, of: share), name: name, to: site)
                try inbox.remove(name, of: share.id)
            } catch {
                problem = "\(name): \(AppModel.describe(error))"
            }
            read()
        }
        return problem
    }

    func remove(_ id: UUID) {
        try? inbox?.remove(id)
        read()
    }

    /// What waits for one site, or for all.
    func waiting(for site: UUID?) -> [SharedFiles] { waiting.filter { site == nil || $0.site.id == site } }
}

extension AppModel: FileShareHost {
    var sitesForFiles: [Site] { sites.filter { client.hasClone($0) } }

    func hasNetworkNow() async -> Bool { await isOnline() }

    /// It goes to the site's first media folder or bucket, as a file added at the top of its Media page does.
    func addShared(_ data: Data, name: String, to site: Site) async throws {
        let targets = try await client.mediaSettings(site).media
        guard let (target, folder) = MediaShelf([], targets: targets).destination(MediaShelf.Place()) else {
            throw OmasivError(
                code: "invalid", message: "This site has no media folder. Set one up in Settings › Media.")
        }
        let storage = await storageIdentities(for: [target])
        _ = try await addMedia(data, name: name, to: site, storage: storage, target: target, folder: folder)
    }

    /// Adds a file to a site's media, straight to the published site. A photo in HEIC becomes a JPEG, as in a note. What the
    /// system cannot read is left to the core.
    func addMedia(
        _ data: Data, name: String, to site: Site, storage: [MediaS3Identity], target: SchemaMedia, folder: String
    ) async throws -> MediaRef {
        let isAttachment = MediaShelf.isAttachment(name)
        let prepared = isAttachment ? data : await Task.detached { NotePictures.forSite(data) }.value
        return try await client.addMedia(
            site, storage: storage, data: prepared, name: name, target: target.name, folder: folder,
            isAttachment: isAttachment, author: SitePostView.author(of: site, in: self))
    }

    /// Sends what other apps shared to the sites, and goes on for a while when the user leaves the app.
    func sendSharedFiles() async {
        fileShares.offerSites()
        await Self.finishingInBackground { await self.fileShares.send() }
    }
}
