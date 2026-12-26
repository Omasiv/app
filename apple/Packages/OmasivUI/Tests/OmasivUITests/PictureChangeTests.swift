import Foundation
import ImageIO
import OmasivKit
import Testing
import UniformTypeIdentifiers

@testable import OmasivUI

@Suite("Replacing and converting a site's picture")
struct PictureChangeTests {
    private func use(_ path: String, draft: String = "") -> MediaUsage { MediaUsage(collection: "posts", path: path, draft: draft) }

    private func file(_ path: String, uses: [MediaUsage]) -> MediaAsset {
        MediaAsset(
            id: "repo:\(path)", source: "repo", target: "images", path: path, key: "", url: "/x", kind: "image", size: 1,
            sizeKnown: true, onBranch: true, drafts: [], usage: uses, altSet: false, alt: "", focalSet: false, focalX: 0,
            focalY: 0, metaBase: "", metaOwner: "")
    }

    @Test func aPictureIsConvertedToAnyOtherFormat() {
        #expect(PictureChange.formats(for: asset("a.png")) == [.webp, .avif, .jpeg])
        #expect(PictureChange.formats(for: asset("a.jpeg")) == [.webp, .avif, .png])
        #expect(PictureChange.formats(for: asset("a.svg")).isEmpty && PictureChange.formats(for: asset("a.gif")).isEmpty)
        #expect(PictureChange.Format.jpeg.ending == ".jpg" && PictureChange.Format.webp.ending == ".webp")
    }

    @Test func onlyAPublishedPictureInTheRepositoryIsChanged() {
        #expect(PictureChange.canReplace(asset("a.svg")))
        #expect(!PictureChange.canReplace(asset("a.pdf", kind: "pdf")))
        #expect(!PictureChange.canReplace(asset("a.png", onBranch: false)))
        #expect(!PictureChange.canReplace(asset(key: "a.png")) && PictureChange.formats(for: asset(key: "a.png")).isEmpty)
    }

    @Test func aReplacementOfAnotherFormatIsMadeIntoTheOldOnes() {
        #expect(PictureChange.refusal(of: "JPEG", for: asset("a.png")) == nil)
        #expect(PictureChange.refusal(of: "PNG", for: asset("a.gif")) != nil)
        #expect(PictureChange.refusal(of: "GIF", for: asset("a.gif")) == nil)
        #expect(PictureChange.refusal(of: "SVG", for: asset("a.png")) != nil)
        #expect(PictureChange.replaceMessage(asset("a.png"), new: "JPEG").hasPrefix("The new picture is made into a PNG file"))
        #expect(PictureChange.replaceMessage(asset("a.jpeg"), new: "JPEG").hasPrefix("It takes"))
    }

    @Test func thePersonIsToldWhichPostsChange() {
        let used = file("a.png", uses: [use("posts/a.md"), use("posts/b.md"), use("posts/c.md", draft: "posts/c")])
        let lines = PictureChange.convertMessage(used, isIncomplete: false)
        #expect(lines[0] == "2 posts get a draft that uses the new file.")
        #expect(lines[1] == "1 post already has a draft and keeps the old file.")
        #expect(PictureChange.convertMessage(asset("a.png"), isIncomplete: true).prefix(2) == ["No post uses it.", "Some posts couldn't be read."])
        let ref = MediaRef(url: "/a.webp", path: "images/a.webp", key: "", width: 1, height: 1, warnings: [])
        let done = PictureChange.convertedMessage(
            MediaConvertResult(ref: ref, entries: [use("posts/a.md")], skipped: [use("posts/c.md")]))
        #expect(done[0] == "a.webp is on the published site.")
        #expect(done[1] == "1 post has a draft that uses it. Publish it to finish.")
        #expect(done[2].hasSuffix("already had a draft: c."))
    }

    @Test func theFormatIsReadFromTheBytes() throws {
        let space = CGColorSpaceCreateDeviceRGB()
        let context = try #require(
            CGContext(
                data: nil, width: 2, height: 2, bitsPerComponent: 8, bytesPerRow: 0, space: space,
                bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue))
        let out = NSMutableData()
        let target = try #require(CGImageDestinationCreateWithData(out, UTType.png.identifier as CFString, 1, nil))
        CGImageDestinationAddImage(target, try #require(context.makeImage()), nil)
        #expect(CGImageDestinationFinalize(target))
        #expect(NotePictures.kind(out as Data) == "PNG" && NotePictures.image(out as Data)?.width == 2)
        #expect(NotePictures.kind(Data("<?xml version=\"1.0\"?>\n<svg xmlns=\"x\"/>".utf8)) == "SVG")
        #expect(NotePictures.kind(Data("text".utf8)).isEmpty)
    }
}
