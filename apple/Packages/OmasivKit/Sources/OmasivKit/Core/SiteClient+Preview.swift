import Foundation
import OmasivCore

/// The live preview (ADR 0267).
extension SiteClient {
    /// The folder the site's generator runs in: a copy of the site, with its installed packages.
    public nonisolated func previewFolder(for site: Site) -> URL {
        dataDir
            .appendingPathComponent(SiteClient.shellFolder, isDirectory: true)
            .appendingPathComponent("preview", isDirectory: true)
            .appendingPathComponent(site.id.uuidString, isDirectory: true)
    }

    /// Brings the preview's folder up to date with the site and the open post's draft, and says how to serve it. Only what
    /// changed is written. A single file has no collection; no post at all has no path either.
    public func preparePreview(_ site: Site, collection: String, path: String) async throws -> PreviewPlan {
        let folder = previewFolder(for: site).path
        return try await onSite(site) { dir, user, token in
            try CoreReply.value(
                PreviewPlan.self,
                from: BridgePreviewPrepare(dir, site.branch, site.prefix, user, token, folder, collection, path))
        }
    }
}
