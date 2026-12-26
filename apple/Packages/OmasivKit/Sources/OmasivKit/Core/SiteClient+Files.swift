import Foundation
import OmasivCore

extension SiteFile: Hashable, Identifiable {
    public var id: String { name }
    public func hash(into hasher: inout Hasher) { hasher.combine(name) }
    /// What the file is called in a list.
    public var title: String { label.isEmpty ? name : label }
}

extension SiteFileContent {
    /// The file's fields, as a collection's are.
    public var definitions: [FieldDefinition] {
        (try? JSONDecoder().decode([FieldDefinition].self, from: Data(fields.utf8))) ?? []
    }
}

/// The site's single files: a page such as About, and data and config files (ADR 0248).
extension SiteClient {
    public func siteFiles(_ site: Site) async throws -> [SiteFile] {
        try await onSite(site) { dir, user, token in
            try CoreReply.value([SiteFile].self, from: BridgeSiteFiles(dir, site.branch, site.prefix, user, token))
        }
    }

    /// Opens a file: its draft's version when it has one.
    public func siteFile(_ site: Site, name: String) async throws -> SiteFileContent {
        try await onSite(site) { dir, user, token in
            try CoreReply.value(SiteFileContent.self, from: BridgeSiteFile(dir, site.branch, site.prefix, user, token, name))
        }
    }

    /// Saves an edit to a file in its draft, as `saveEntry` does for an entry.
    public func saveSiteFile(
        _ site: Site, name: String, base: String, fieldsJSON: String, deleteJSON: String = "", body: String?,
        author: (name: String, email: String)
    ) async throws -> Saved {
        let saved = try await onSite(site) { dir, user, token in
            try CoreReply.value(
                Saved.self,
                from: BridgeSaveSiteFile(
                    dir, site.branch, site.prefix, user, token, name, base, fieldsJSON, deleteJSON, body ?? "", body != nil,
                    author.name, author.email))
        }
        Self.draftsChanged(site.id)
        return saved
    }
}
