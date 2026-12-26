import CoreGraphics
import Foundation
import ImageIO
import OmasivKit
import SwiftUI
import Testing
import UniformTypeIdentifiers

@testable import OmasivUI

@MainActor
@Suite("Editing a site's picture")
struct PictureEditTests {
    private let natural = PixelSize(width: 400, height: 200)

    @Test func anUnchangedPictureIsSentWithNothingToDo() {
        let wire = PictureEdit(format: .jpeg).wire(natural)
        #expect(wire.rotate == 0 && !wire.cropSet && wire.width == 0 && wire.canvasW == 0 && !wire.gradientSet)
        #expect(wire.format == "jpeg" && wire.quality == 92 && wire.background.isEmpty)
    }

    @Test func turningTakesTheCropAndTheWidthAlong() {
        var edit = PictureEdit(format: .png)
        edit.crop = CGRect(x: 0, y: 0, width: 0.5, height: 1)
        edit.width = 100
        edit.turn(natural)
        // The left half is on top after a turn to the right.
        #expect(edit.turns == 1 && edit.crop == CGRect(x: 0, y: 0, width: 1, height: 0.5))
        let g = PictureGeometry(natural, edit)
        #expect(g.turned == PixelSize(width: 200, height: 400) && g.sized == PixelSize(width: 100, height: 100))
        for _ in 0..<3 { edit.turn(natural) }
        #expect(edit.turns == 0 && edit.crop == CGRect(x: 0, y: 0, width: 0.5, height: 1))

        var flipped = PictureEdit(format: .png)
        flipped.flip(horizontally: true)
        flipped.turn(natural)
        #expect(flipped.turns == 3, "a flip after the turn reverses it")
        flipped.crop = CGRect(x: 0, y: 0, width: 0.25, height: 1)
        flipped.flip(horizontally: true)
        #expect(flipped.crop?.minX == 0.75 && !flipped.flipH)
    }

    @Test func aShapeIsTheLargestBoxInTheMiddle() {
        var edit = PictureEdit(format: .png)
        edit.choose(.square, natural)
        #expect(edit.crop == CGRect(x: 0.25, y: 0, width: 0.5, height: 1))
        #expect(PictureGeometry(natural, edit).cut == CGRect(x: 100, y: 0, width: 200, height: 200))
        edit.choose(.original, natural)
        #expect(edit.crop == nil && edit.cropAspect(natural) == 1)
        for shape in CropShape.allCases {
            edit.choose(shape, natural)
            let cut = PictureGeometry(natural, edit).cut
            #expect(cut.maxX <= 400 && cut.maxY <= 200 && cut.width >= 1)
            if let ratio = shape.ratio { #expect(abs(cut.width / cut.height - ratio) < 0.02) }
        }
    }

    @Test func theCropBoxStaysInThePicture() {
        let box = CGRect(x: 0.25, y: 0.25, width: 0.5, height: 0.5)
        #expect(CropBox.moved(box, by: CGSize(width: 9, height: -9)) == CGRect(x: 0.5, y: 0, width: 0.5, height: 0.5))
        let least = CGSize(width: 0.1, height: 0.1)
        let free = CropBox.resized(box, isRight: true, isBottom: true, to: CGPoint(x: 2, y: 0.5), aspect: nil, least: least)
        #expect(free == CGRect(x: 0.25, y: 0.25, width: 0.75, height: 0.25))
        let kept = CropBox.resized(box, isRight: false, isBottom: false, to: CGPoint(x: -1, y: 0.2), aspect: 1, least: least)
        #expect(kept == CGRect(x: 0, y: 0, width: 0.75, height: 0.75))
        let small = CropBox.resized(box, isRight: true, isBottom: false, to: CGPoint(x: 0, y: 1), aspect: nil, least: least)
        #expect(abs(small.width - 0.1) < 1e-9 && abs(small.maxY - 0.75) < 1e-9)
        #expect(CropBox.scaled(box, by: 10) == CropBox.whole)
    }

    @Test func aFrameHoldsThePictureAndKeepsTheCoresLimit() {
        var edit = PictureEdit(format: .png)
        edit.frame = .square
        edit.padding = 10
        let g = PictureGeometry(natural, edit)
        #expect(g.out == PixelSize(width: 1200, height: 1200) && g.box == natural, "a small picture is not made larger")
        var huge = PictureEdit(format: .png)
        huge.pictureCorners = 5
        #expect(PictureGeometry(PixelSize(width: 10000, height: 4000), huge).out == PixelSize(width: 8000, height: 3200))
        #expect(huge.wire(natural).canvasW == 400)
    }

    @Test func aBackgroundShowsAtOnce() {
        var edit = PictureEdit(format: .webp)
        edit.choose(PictureFill.solid("#102030"))
        #expect(edit.padding == 8 && edit.wire(natural).background == "#102030")
        edit.padding = 0
        edit.frame = .wide
        for preset in PictureFill.presets { edit.choose(preset.fill) }
        #expect(edit.padding == 0 && edit.wire(natural).gradient.colors.count == 4 && edit.wire(natural).background.isEmpty)
        #expect(PictureFill.hex(PictureFill.color("#4f5bd5")) == "#4f5bd5")
    }

    @Test func aGradientsColoursAreChangedAddedAndTakenAway() {
        var fill = PictureFill.linear(angle: 90, [.init("#000000", 0), .init("#ffffff", 100)])
        fill.addStop()
        // It looks the same until the new colour is changed.
        #expect(fill.stops[2] == .init("#808080", 50))
        fill.recolour(2, "#ff0000")
        fill.move(2, to: 130)
        #expect(fill.stops[2] == .init("#ff0000", 100))
        fill.move(0, to: 100)
        fill.move(2, to: 10)
        #expect(PictureFill.sorted(fill.stops).map(\.colour) == ["#ff0000", "#000000", "#ffffff"])
        fill.removeStop(2)
        fill.removeStop(0)
        #expect(fill.stops.count == 2, "a gradient keeps two")
        for _ in 0..<12 { fill.addStop() }
        #expect(fill.stops.count == PictureFill.mostStops)
        fill.recolour(99, "#123456")
        #expect(!fill.colours.contains("#123456"))
    }

    @Test func eachKindOfFillReachesTheCore() {
        #expect(PictureFill.Kind.allCases.allSatisfy { $0.first.kind == $0 })
        #expect(Set(PictureFill.presets.map(\.id)).count == PictureFill.presets.count)
        var edit = PictureEdit(format: .png)
        edit.choose(.radial(.corner, [.init("#000000", 0), .init("#ffffff", 100)]))
        #expect(edit.wire(natural).gradient.center == "corner" && edit.wire(natural).gradientSet)
        edit.padding = 0
        edit.choose(PictureFill.Kind.mesh.first)
        edit.fill.recolour(3, "#010203")
        #expect(edit.wire(natural).gradient.colors.last == "#010203" && edit.fill.colourName(3) == "Bottom right")
        #expect(edit.padding == 0, "padding that was taken away stays away")
    }

    @Test func aNewFormatIsMadeSmaller() {
        var edit = PictureEdit(format: .jpeg)
        edit.choose(.webp, own: .jpeg)
        #expect(edit.quality == 80)
        edit.isLossless = true
        #expect(edit.wire(natural).lossless && edit.wire(natural).quality == 0)
        edit.choose(.jpeg, own: .jpeg)
        #expect(edit == PictureEdit(format: .jpeg))
    }

    /// Red on the left and blue on the right, turned and cropped as the core does it.
    @Test func theScreenShowsWhatTheCoreMakes() throws {
        let picture = EditablePicture(image: try halves(), size: PixelSize(width: 40, height: 20))
        var edit = PictureEdit(format: .png)
        edit.turn(picture.size)
        #expect(try colours(picture, edit) == ["red", "blue"], "the left is on top after a turn to the right")
        edit.flip(horizontally: false)
        #expect(try colours(picture, edit) == ["blue", "red"])
        edit.turn(picture.size)
        edit.turn(picture.size)
        #expect(try colours(picture, edit) == ["red", "blue"])
        edit.crop = CGRect(x: 0, y: 0, width: 1, height: 0.5)
        #expect(try colours(picture, edit) == ["red", "red"])
    }

    @Test func thePersonIsToldWhatEachWayToSaveDoes() {
        let used = asset("images/a.jpg", usedBy: ["posts/a.md", "posts/b.md"])
        let same = PictureChange.saveMessage(used, format: .jpeg, isIncomplete: false)
        #expect(same.contains("2 posts get a draft") && same.contains("at once"))
        #expect(PictureChange.saveMessage(used, format: .webp, isIncomplete: false).contains("keep its format, JPEG"))
        let object = asset(key: "a.png")
        #expect(PictureChange.editFormat(of: object) == .png)
        #expect(PictureChange.saveMessage(object, format: .png, isIncomplete: false) == "A copy keeps the original, and no post changes.")
        #expect(PictureChange.editFormat(of: asset("a.gif")) == nil && PictureChange.editFormat(of: asset("a.svg")) == nil)
        #expect(PictureChange.editFormat(of: asset("a.png", onBranch: false)) == nil)
    }

    @Test func aPictureIsReadUpright() throws {
        let data = NSMutableData()
        let target = try #require(CGImageDestinationCreateWithData(data, UTType.jpeg.identifier as CFString, 1, nil))
        CGImageDestinationAddImage(target, try halves(), [kCGImagePropertyOrientation: 6] as CFDictionary)
        #expect(CGImageDestinationFinalize(target))
        let read = try EditablePicture.read(data as Data)
        #expect(read.size == PixelSize(width: 20, height: 40) && read.image.width == 20)
        #expect(throws: OmasivError.self) { try EditablePicture.read(Data("text".utf8)) }
    }

    private func halves() throws -> CGImage {
        let context = try #require(
            CGContext(
                data: nil, width: 40, height: 20, bitsPerComponent: 8, bytesPerRow: 0, space: CGColorSpaceCreateDeviceRGB(),
                bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue))
        context.setFillColor(CGColor(red: 1, green: 0, blue: 0, alpha: 1))
        context.fill(CGRect(x: 0, y: 0, width: 20, height: 20))
        context.setFillColor(CGColor(red: 0, green: 0, blue: 1, alpha: 1))
        context.fill(CGRect(x: 20, y: 0, width: 20, height: 20))
        return try #require(context.makeImage())
    }

    /// The colours in the middle of the upper and of the lower half.
    private func colours(_ picture: EditablePicture, _ edit: PictureEdit) throws -> [String] {
        let painter = PicturePainter(picture: picture, edit: edit)
        let out = painter.geometry.out
        let renderer = ImageRenderer(
            content: Canvas { context, size in painter.draw(in: context, size: size) }
                .frame(width: CGFloat(out.width), height: CGFloat(out.height)))
        let image = try #require(renderer.cgImage)
        let (w, h) = (image.width, image.height)
        var bytes = [UInt8](repeating: 0, count: w * h * 4)
        let context = try #require(
            CGContext(
                data: &bytes, width: w, height: h, bitsPerComponent: 8, bytesPerRow: w * 4,
                space: CGColorSpaceCreateDeviceRGB(), bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue))
        context.draw(image, in: CGRect(x: 0, y: 0, width: w, height: h))
        return [h / 4, 3 * h / 4].map { y in
            let at = (y * w + w / 2) * 4
            return bytes[at] > bytes[at + 2] ? "red" : "blue"
        }
    }

    @Test func theSizeIsPixelsAndThenBytes() {
        let size = PixelSize(width: 1600, height: 900)
        #expect(PictureEdit.sizeText(size, bytes: nil) == "1600 × 900")
        #expect(PictureEdit.sizeText(size, bytes: 240_000, locale: Locale(identifier: "en_US")) == "1600 × 900 · 240 kB")
    }
}
