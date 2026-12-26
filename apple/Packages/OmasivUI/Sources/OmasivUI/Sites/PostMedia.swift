import Foundation
import OmasivKit
import Observation

/// A picture or a file chosen for a post: the address a page uses, and its alt text or its link's words (ADR 0227, 0243).
struct PictureChoice: Equatable {
    let url: String
    let alt: String
}

/// Why a picture in the site's media can't be used in a post.
enum PictureBar: Equatable {
    /// Only another post's draft has it, or this post's draft deletes it: this post would go live without it.
    case otherDraft
    /// It is in a bucket with no public address, which a page can't read.
    case noAddress

    var title: String { self == .otherDraft ? "In another draft" : "No public address" }
}

/// The site's media as one open post uses it: what can be chosen, and adding to the post's draft (ADR 0227).
@MainActor
@Observable
final class PostMedia {
    let media: SiteMedia
    let draft: PostDraft
    private let model: AppModel
    /// The post's draft, which can hold pictures that are not on the site yet.
    private(set) var draftName = ""

    init(model: AppModel, site: Site, draft: PostDraft) {
        self.model = model
        self.draft = draft
        media = SiteMedia(model: model, site: site)
    }

    /// The site's pictures as folders; nil until they are read.
    var shelf: MediaShelf? { media.shelf?.pictures }

    /// The files a post can offer to download, as folders.
    var files: MediaShelf? { media.shelf?.attachments }

    func load() async {
        if !draft.path.isEmpty, let drafts = try? await model.client.drafts(media.site) {
            draftName = drafts.first { $0.touched.contains(draft.path) }?.name ?? ""
        }
        await media.load()
    }

    /// The picture a post's address is for; nil for another website's, or one that is not in the site's media.
    func file(at address: String) -> MediaAsset? { media.shelf?.file(at: address, from: draft.path) }

    /// Adds a picture, or a file to download, to the post's draft with the post (ADR 0189), and gives its address.
    func add(_ data: Data, name: String, target: String = "", folder: String = "") async throws -> PictureChoice {
        let (site, client, draft) = (media.site, model.client, draft)
        let author = SitePostView.author(of: site, in: model)
        // A photo in HEIC becomes a JPEG, as in a note. What the system cannot read is left to the core.
        let isAttachment = MediaShelf.isAttachment(name)
        let prepared = isAttachment ? data : await Task.detached { NotePictures.forSite(data) }.value
        let storage = await model.storageIdentities(for: try await client.mediaSettings(site).media)
        var url = ""
        try await draft.write { path, base in
            let added = try await client.addPicture(
                site, storage: storage, target: target, folder: folder, collection: draft.entry.ref.collection, path: path,
                siteFile: draft.file?.name ?? "", base: base, data: prepared, name: name, isAttachment: isAttachment, author: author)
            url = added.ref.url
            return added.rev
        }
        return PictureChoice(url: url, alt: PostPictures.alt(fromName: name))
    }
}

extension MediaShelf {
    /// The shelf with its pictures only.
    var pictures: MediaShelf { MediaShelf(files.filter(Self.isImage), targets: targets) }

    /// The shelf with only the files a page links to, such as a PDF.
    var attachments: MediaShelf { MediaShelf(files.filter { Self.isAttachment(Self.name($0)) }, targets: targets) }

    /// Every file whose name has the words, by name, whatever folder it is in.
    func search(_ words: String) -> [MediaAsset] {
        files.filter { Self.name($0).localizedStandardContains(words.trimmed) }
            .sorted { Self.name($0).localizedStandardCompare(Self.name($1)) == .orderedAscending }
    }

    /// Why a file can't be used in a post whose draft is `draft`; nil when it can.
    func bar(_ file: MediaAsset, draft: String) -> PictureBar? {
        if file.source == "s3" {
            let target = targets.first { $0.name == file.target }
            return target?.s3?.publicUrl.isEmpty == false ? nil : .noAddress
        }
        let own = draft.isEmpty ? nil : file.drafts.first { $0.name == draft }
        if let own { return own.deleted ? .otherDraft : nil }
        return file.onBranch ? nil : .otherDraft
    }

    /// The file an address in a post is for, found as the core finds one: by its page address, by its path in the site,
    /// under static/ or public/, or beside the post.
    func file(at address: String, from post: String) -> MediaAsset? {
        let address = address.trimmed
        guard !address.isEmpty else { return nil }
        let plain = address.removingPercentEncoding ?? address
        if let found = files.first(where: { $0.url == address || $0.url.removingPercentEncoding == plain }) { return found }
        guard !plain.contains("://"), !plain.hasPrefix("//") else { return nil }
        let fromRoot = Self.joined([], plain)
        let beside = Self.joined(post.split(separator: "/").dropLast().map(String.init), plain)
        for path in [fromRoot, "static/" + fromRoot, "public/" + fromRoot, beside] {
            if let found = files.first(where: { !$0.path.isEmpty && $0.path == path }) { return found }
        }
        return nil
    }

    /// A path below some folders, with "." and ".." followed.
    private static func joined(_ folders: [String], _ path: String) -> String {
        var out = folders
        for part in path.split(separator: "/") where part != "." {
            if part == ".." { _ = out.popLast() } else { out.append(String(part)) }
        }
        return out.joined(separator: "/")
    }
}
