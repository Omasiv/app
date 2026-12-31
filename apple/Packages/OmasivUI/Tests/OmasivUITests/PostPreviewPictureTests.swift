import Foundation
import Testing

@testable import OmasivUI

/// A post names a picture as its page does, which the preview has to find in the site's media.
@Suite("Pictures in a post's preview")
struct PostPreviewPictureTests {
    private let shelf = MediaShelf(
        [asset("public/images/shot.png", url: "/images/shot.png"), asset("public/images/a b.jpg", url: "/images/a%20b.jpg")],
        targets: [])
    private let media = URL(string: "omasiv-site-media://site/")!

    private func pictures(_ markdown: String, page: URL? = nil) -> [CopyPicture] {
        let shelf = shelf
        let media = media
        return SavedCopy.segments(markdown, page: page) { address in
            shelf.file(at: address, from: "src/content/notes/one.md").map { media.appending(path: $0.path) }
        }.compactMap { if case .picture(let picture) = $0 { picture } else { nil } }
    }

    @Test(arguments: [nil, URL(string: "https://example.com/notes/one/")])
    func aPictureOfTheSiteIsShown(page: URL?) {
        let found = pictures("Words.\n\n![A shot](/images/shot.png)\n", page: page)
        #expect(found.map(\.url) == [media.appending(path: "public/images/shot.png")])
        #expect(found.first?.name == "A shot")
        #expect(found.first?.address == "/images/shot.png")
    }

    @Test func anAddressWithASpaceIsFound() {
        #expect(pictures("![](</images/a b.jpg>)").map(\.url) == [media.appending(path: "public/images/a b.jpg")])
    }

    @Test func otherPicturesStayAsTheyWere() {
        let web = pictures("![](https://example.com/c.png)\n\n![](/images/none.png)", page: URL(string: "https://x.dev/p/"))
        #expect(web.map(\.url.absoluteString) == ["https://example.com/c.png", "https://x.dev/images/none.png"])
        #expect(web.allSatisfy { $0.address == nil })
        #expect(pictures("![Alt](/images/none.png)").isEmpty)
    }

    @Test func theAddressesInTheTextAreTheSitesOwn() {
        #expect(
            SavedCopy.siteAddresses("![](/images/shot.png) [![](b.png)](https://x.dev) ![](https://x.dev/c.png) [d](/d.png)")
                == ["/images/shot.png", "b.png"])
    }
}
