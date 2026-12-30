import OmasivKit
import SwiftUI

/// Where a finished text is from, when it is a post of one of the user's sites.
struct PostSource {
    let media: SiteMedia
    /// The post's file, which a picture's address can start from.
    let path: String

    /// The media store's name for a picture, by its address in the post; nil when the site's media has none that can be drawn.
    @MainActor var files: (@Sendable (String) -> URL?)? {
        guard let shelf = media.shelf else { return nil }
        let (site, path) = (media.site.id, path)
        return { address in
            shelf.file(at: address, from: path).flatMap {
                MediaShelf.canDraw($0) ? SiteMedia.pictureURL($0, site: site) : nil
            }
        }
    }
}

/// A site's post as a finished page. Its own pictures are read from the site's media, also those that only a draft has:
/// their addresses, such as "/images/a.png", lead nowhere outside the site.
struct SitePostPreview: View {
    let model: AppModel
    let site: Site?
    let path: String
    let text: String
    var page: URL?
    /// The site's media, when the page has it already.
    var media: SiteMedia?
    @State private var own: SiteMedia?

    private var source: PostSource? { (media ?? own).map { PostSource(media: $0, path: path) } }

    var body: some View {
        NotePreview(
            note: NoteContent(body: text), isScratchpad: false, page: page, reading: model.appearance.reading,
            onOpen: { _ in }, site: source)
        .task(id: text) { await load() }
    }

    /// Reads the site's media when the text has a picture that is not known yet, such as one just added.
    private func load() async {
        let addresses = SavedCopy.siteAddresses(text)
        guard let site, !addresses.isEmpty else { return }
        if media == nil, own == nil { own = SiteMedia(model: model, site: site) }
        guard let source else { return }
        let shelf = source.media.shelf
        guard shelf == nil || addresses.contains(where: { shelf?.file(at: $0, from: path) == nil }) else { return }
        await source.media.load()
    }
}
