import CoreGraphics
import Foundation
import ImageIO
import OmasivKit
import Testing
import UniformTypeIdentifiers

@testable import OmasivUI

@Suite("Files and pictures that are added")
struct PickedFileTests {
    private func picture(_ type: UTType) throws -> Data {
        let context = try #require(
            CGContext(
                data: nil, width: 8, height: 4, bitsPerComponent: 8, bytesPerRow: 0, space: CGColorSpaceCreateDeviceRGB(),
                bitmapInfo: CGImageAlphaInfo.noneSkipLast.rawValue))
        let data = NSMutableData()
        let out = try #require(CGImageDestinationCreateWithData(data, type.identifier as CFString, 1, nil))
        CGImageDestinationAddImage(out, try #require(context.makeImage()), nil)
        #expect(CGImageDestinationFinalize(out))
        return data as Data
    }

    /// A page of 200 by 400 points whose top half is red.
    private func pdf(locked: Bool = false) throws -> Data {
        let data = NSMutableData()
        var box = CGRect(x: 0, y: 0, width: 200, height: 400)
        let options: [CFString: Any] = locked ? [kCGPDFContextUserPassword: "a", kCGPDFContextOwnerPassword: "b"] : [:]
        let consumer = try #require(CGDataConsumer(data: data as CFMutableData))
        let context = try #require(CGContext(consumer: consumer, mediaBox: &box, options as CFDictionary))
        context.beginPDFPage(nil)
        context.setFillColor(CGColor(srgbRed: 1, green: 0, blue: 0, alpha: 1))
        context.fill(CGRect(x: 0, y: 200, width: 200, height: 200))
        context.endPDFPage()
        context.closePDF()
        return data as Data
    }

    private func store(_ body: Data) -> CopyPictures {
        CopyPictures(folder: FileManager.default.temporaryDirectory.appending(path: UUID().uuidString)) { request in
            let file = FileManager.default.temporaryDirectory.appending(path: UUID().uuidString)
            try body.write(to: file)
            return (file, URLResponse(url: request.url!, mimeType: nil, expectedContentLength: 0, textEncodingName: nil))
        }
    }

    @Test func onlyAPictureTheAppCanWriteIsEditedFirst() throws {
        #expect(PickedFile(data: try picture(.png), name: "a.png").format == .png)
        #expect(PickedFile(data: try picture(.jpeg), name: "a.jpg").format == .jpeg)
        #expect(PickedFile(data: try picture(.gif), name: "a.gif").format == nil)
        #expect(PickedFile(data: Data("<svg/>".utf8), name: "a.svg").format == nil)
        let file = Data("%PDF-1.4".utf8)
        #expect(PickedFile(data: file, name: "a.pdf").format == nil && PickedFile(data: file, name: "a.pdf").data == file)
    }

    @Test func anEditedPictureIsNamedForItsFormat() {
        #expect(PickedFile.name("my.photo.png", ending: ".webp") == "my.photo.webp")
        #expect(PickedFile.name("picture", ending: ".jpg") == "picture.jpg")
    }

    @Test func anEditIsAppliedToAPictureThatIsNotOnTheSite() async throws {
        var edit = PictureEdit(format: .png)
        edit.turn(PixelSize(width: 8, height: 4))
        let made = try await SiteClient.applyMediaEdit(try picture(.png), edit.wire(PixelSize(width: 8, height: 4)))
        #expect(made.ending == ".png")
        #expect(try EditablePicture.read(made.data).size == PixelSize(width: 4, height: 8))
    }

    @Test func aPDFShowsItsFirstPage() async throws {
        let address = try #require(URL(string: "https://example.com/a.pdf"))
        let store = store(try pdf())
        let page = try await store.picture(address)
        #expect(page.image.width == 1024 && page.image.height == 2048, "in the page's own shape")
        // The page is the right way up: its first row is red and its last one white.
        let pixels = try #require(page.image.dataProvider?.data as Data?)
        #expect(Array(pixels.prefix(3)) == [255, 0, 0])
        #expect(Array(pixels[(page.image.bytesPerRow * 2047)...].prefix(3)) == [255, 255, 255])
        #expect(try await store.thumbnail(address).height == CopyPictures.thumbnailSide)
        #expect(try await store.preview(page, name: "a").pathExtension == "pdf", "the whole file opens")
    }

    @Test func aLockedPDFHasNoPicture() async throws {
        let store = store(try pdf(locked: true))
        await #expect(throws: CopyPictures.Failure.self) {
            _ = try await store.picture(URL(string: "https://example.com/b.pdf")!)
        }
    }

    @Test func aPostIsOfferedTheFilesAPageLinksTo() {
        let shelf = MediaShelf(
            [
                asset("public/images/a.png"), asset("public/images/guide.pdf", kind: "file"),
                asset("public/images/2026/data.CSV", kind: "file"), asset("public/images/movie.mp4", kind: "file"),
            ], targets: [SchemaMedia(name: "images", input: "public/images", output: "/images")])
        #expect(shelf.attachments.files.map(MediaShelf.name).sorted() == ["data.CSV", "guide.pdf"])
        #expect(shelf.attachments.folders(in: .init()).map(\.name) == ["2026"])
        #expect(MediaShelf.canDraw(asset("a.pdf", kind: "file")) && !MediaShelf.canDraw(asset("a.zip", kind: "file")))
    }
}
