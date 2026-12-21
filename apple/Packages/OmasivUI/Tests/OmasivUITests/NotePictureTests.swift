import CoreGraphics
import Foundation
import ImageIO
import OmasivKit
import Testing
import UniformTypeIdentifiers

@testable import OmasivUI

/// A small picture of a kind.
func picture(_ type: UTType) throws -> Data {
    let context = try #require(
        CGContext(
            data: nil, width: 4, height: 4, bitsPerComponent: 8, bytesPerRow: 0,
            space: CGColorSpaceCreateDeviceRGB(), bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue))
    context.setFillColor(red: 1, green: 0, blue: 0, alpha: 1)
    context.fill(CGRect(x: 0, y: 0, width: 4, height: 4))
    let image = try #require(context.makeImage())
    let out = NSMutableData()
    let target = try #require(CGImageDestinationCreateWithData(out, type.identifier as CFString, 1, nil))
    CGImageDestinationAddImage(target, image, nil)
    #expect(CGImageDestinationFinalize(target))
    return out as Data
}

@Suite("Pictures in notes")
struct NotePictureTests {
    private let name = "0123456789abcdef0123456789abcdef.png"

    @Test func aNotesPictureIsInTheLibrary() {
        let note = URL(string: "pictures/\(name)", relativeTo: LibraryPlace.base(isScratchpad: false))!
        let pad = URL(string: "notes/pictures/\(name)", relativeTo: LibraryPlace.base(isScratchpad: true))!
        #expect(NotePictures.link(note) == "pictures/\(name)" && NotePictures.link(pad) == "pictures/\(name)")
        #expect(NotePictures.markdown(link: "pictures/\(name)", isScratchpad: false) == "![](pictures/\(name))")
        #expect(NotePictures.markdown(link: "pictures/\(name)", isScratchpad: true) == "![](notes/pictures/\(name))")
    }

    @Test(arguments: [
        "omasiv-library:///notes/pictures/x.png", "omasiv-library:///README.md", "https://a.example/notes/pictures/0123456789abcdef0123456789abcdef.png",
        "omasiv-library:///notes/pictures/../saved/0123456789abcdef0123456789abcdef.png",
    ])
    func otherAddressesAreNot(_ address: String) {
        #expect(NotePictures.link(URL(string: address)!) == nil)
    }

    @Test func thePreviewShowsIt() {
        let segments = SavedCopy.segments("Look:\n\n![](pictures/\(name))\n", page: LibraryPlace.base(isScratchpad: false))
        let pictures = segments.compactMap { if case .picture(let p) = $0 { p } else { nil } }
        #expect(pictures.map(\.url.absoluteString) == ["omasiv-library:///notes/pictures/\(name)"])
    }

    @Test func aPhotoThatIsNotKeptAsItIsBecomesAJPEG() throws {
        let tiff = try picture(.tiff)
        let png = try picture(.png)
        let made = try #require(NotePictures.prepared(tiff))
        #expect(made.starts(with: [0xFF, 0xD8, 0xFF]))
        #expect(NotePictures.prepared(png) == png, "a PNG is kept as it is")
        #expect(NotePictures.prepared(Data("hello".utf8)) == nil)
    }
}

@Suite("A picture's placeholder")
struct NotePicturePlaceholderTests {
    @Test func theNoteKeepsThePictureOrLosesThePlaceholder() {
        let mark = NotePictures.placeholder("ab12cd")
        #expect(mark == "![Adding picture ab12cd…]()")
        #expect(NotePictures.placeholder() != NotePictures.placeholder(), "each is its own")
        #expect(NotePictures.swap(mark, with: "![](pictures/x.png)", in: "a\n\n\(mark)\n") == "a\n\n![](pictures/x.png)\n")
        #expect(NotePictures.swap(mark, with: "", in: "a\n\n\(mark)\nb") == "a\n\nb")
        #expect(NotePictures.swap(mark, with: "x", in: "a") == "a")
    }
}

@Suite("The Library's media")
@MainActor
struct LibraryMediaTests {
    @Test func addingAndDeletingAPictureKeepsTheListCurrent() async throws {
        let notes = FakeNotes()
        var device = Device()
        device.notes = notes
        let model = await device.launch()
        let png = try picture(.png)
        let link = try #require(try await model.addLibraryPicture(png))
        #expect(model.libraryPictures?.map(\.link) == [link])
        try await model.deleteLibraryPictures([link], unlink: false)
        #expect(model.libraryPictures?.isEmpty == true)
        #expect(await notes.deleted.map(\.0) == [[link]])
        await #expect(throws: OmasivError.self) { _ = try await model.addLibraryPicture(Data("hello".utf8)) }
        #expect(AppModel.pictureURL(link).absoluteString == "omasiv-library:///notes/\(link)")
    }
}

@Suite("Deleting pictures")
struct PicturesToDeleteTests {
    private let used = LibraryPicture(link: "pictures/a.png", added: "", usedBy: [LibraryPictureUse(id: "n", title: "Trip")])
    private let spare = LibraryPicture(link: "pictures/b.png", added: "", usedBy: [])

    @Test func theQuestionSaysWhenNotesLoseTheirLines() {
        let one = PicturesToDelete([spare.link], in: [used, spare])
        #expect(one.usedCount == 0 && one.title == "Delete this picture?")
        #expect(one.message == "It stays in the Library's history.")
        let both = PicturesToDelete([used.link, spare.link], in: [used, spare])
        #expect(both.usedCount == 1 && both.title == "Delete 2 pictures? Notes use 1 of them.")
        #expect(both.message.hasPrefix("Their lines are taken out of the notes"))
        #expect(PicturesToDelete([used.link], in: [used]).title == "Delete a picture that notes use?")
    }
}
