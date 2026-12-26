import CoreGraphics
import Foundation
import ImageIO
import OmasivKit
import SwiftUI

/// What an edited picture becomes (ADR 0235). The screen draws it from `PictureGeometry`, and the core makes the file from
/// `wire`, in the same order: turn, flip, crop, size, frame, background.
struct PictureEdit: Equatable {
    /// Quarter turns clockwise, 0 to 3.
    var turns = 0
    var flipH = false
    var flipV = false
    /// The part that stays, in fractions of the turned picture. Nil is all of it.
    var crop: CGRect?
    var shape = CropShape.free
    /// The width after cropping; nil keeps it.
    var width: Int?
    var frame = FrameSize.original
    /// Percents of the frame's shorter side, up to 40.
    var padding = 0
    /// Percents of the shorter side of the frame and of the picture, up to 50.
    var frameCorners = 0
    var pictureCorners = 0
    var fill = PictureFill.none
    var format: PictureChange.Format
    var quality = ownQuality
    var isLossless = false

    /// High for a picture that keeps its format, so that an edit costs little; lower for a new format, which is for size.
    static let ownQuality = 92
    static let newQuality = 80

    init(format: PictureChange.Format) { self.format = format }

    var hasFrame: Bool { frame != .original || padding > 0 || frameCorners > 0 || pictureCorners > 0 }

    /// Turns what is on the screen clockwise, with its crop.
    mutating func turn(_ natural: PixelSize) {
        if let width {
            let cut = PictureGeometry(natural, self).cut
            self.width = max(1, Int((cut.height * CGFloat(width) / cut.width).rounded()))
        }
        // The core turns before it flips, and one flip reverses the direction of a turn made before it.
        turns = (turns + (flipH != flipV ? 3 : 1)) % 4
        if let c = crop { crop = CGRect(x: 1 - c.maxY, y: c.minX, width: c.height, height: c.width) }
        if ![.free, .original, .square].contains(shape) { shape = .free }
    }

    mutating func flip(horizontally: Bool) {
        if horizontally { flipH.toggle() } else { flipV.toggle() }
        guard let c = crop else { return }
        crop = CGRect(
            x: horizontally ? 1 - c.maxX : c.minX, y: horizontally ? c.minY : 1 - c.maxY, width: c.width, height: c.height)
    }

    /// Crops to the largest box of a shape, in the middle. Free leaves the box as it is.
    mutating func choose(_ shape: CropShape, _ natural: PixelSize) {
        self.shape = shape
        if shape == .original { crop = nil }
        guard let ratio = shape.ratio, let aspect = cropAspect(natural), ratio > 0 else { return }
        let size = aspect >= 1 ? CGSize(width: 1, height: 1 / aspect) : CGSize(width: aspect, height: 1)
        crop = CGRect(x: (1 - size.width) / 2, y: (1 - size.height) / 2, width: size.width, height: size.height)
    }

    /// The crop box's width over its height in fractions, which the shape keeps. Nil when it is free.
    func cropAspect(_ natural: PixelSize) -> CGFloat? {
        if shape == .original { return 1 }
        let turned = natural.turned(turns)
        return shape.ratio.map { $0 * CGFloat(turned.height) / CGFloat(turned.width) }
    }

    mutating func choose(_ fill: PictureFill) {
        // Behind a whole photo nothing of it would show. Only at first: the person may take the padding away again.
        if self.fill == .none, fill != .none, !hasFrame { padding = 8 }
        self.fill = fill
    }

    /// - Parameter own: the picture's format before the edit.
    mutating func choose(_ format: PictureChange.Format, own: PictureChange.Format) {
        self.format = format
        quality = format == own ? Self.ownQuality : Self.newQuality
        if !format.canBeLossless { isLossless = false }
    }

    /// "1600 × 900 · 240 KB"; the pixels alone while the bytes are not known.
    static func sizeText(_ size: PixelSize, bytes: Int64?, locale: Locale = .current) -> String {
        guard let bytes else { return size.text }
        return "\(size.text) · \(bytes.formatted(.byteCount(style: .file).locale(locale)))"
    }

    /// The edit as the core takes it.
    func wire(_ natural: PixelSize) -> MediaEdit {
        let g = PictureGeometry(natural, self)
        let gradient = fill.gradient
        let isResized = width.map { CGFloat($0) < g.cut.width } ?? false
        return MediaEdit(
            rotate: Int64(turns * 90), flipH: flipH, flipV: flipV, cropSet: crop != nil,
            crop: MediaRect(x: Int64(g.cut.minX), y: Int64(g.cut.minY), w: Int64(g.cut.width), h: Int64(g.cut.height)),
            width: isResized ? Int64(width ?? 0) : 0, height: 0,
            canvasW: hasFrame ? Int64(g.out.width) : 0, canvasH: hasFrame ? Int64(g.out.height) : 0,
            inset: Int64(padding), outerRadius: Int64(frameCorners), innerRadius: Int64(pictureCorners),
            background: fill.colour ?? "", gradientSet: gradient != nil,
            gradient: gradient ?? MediaGradient(kind: "", angle: 0, stops: [], center: "", colors: []),
            format: format.rawValue.lowercased(), quality: format == .png || isLossless ? 0 : Int64(quality),
            lossless: isLossless)
    }
}

extension PictureChange.Format {
    var canBeLossless: Bool { self == .webp || self == .avif }
}

struct PixelSize: Equatable, Sendable {
    let width: Int
    let height: Int

    func turned(_ turns: Int) -> PixelSize { turns % 2 == 0 ? self : PixelSize(width: height, height: width) }
    var text: String { "\(width) × \(height)" }
}

/// The sizes of each step, in the picture's pixels, rounded as the core rounds them.
struct PictureGeometry: Equatable {
    let turned: PixelSize
    /// The part of the turned picture that stays.
    let cut: CGRect
    /// The picture after its size is set, and as it is inside the frame.
    let sized: PixelSize
    let box: PixelSize
    /// The whole result.
    let out: PixelSize

    /// The core's limit for a side of a frame.
    static let longestFrame = 8000

    init(_ natural: PixelSize, _ edit: PictureEdit) {
        turned = natural.turned(edit.turns)
        let (tw, th) = (CGFloat(turned.width), CGFloat(turned.height))
        if let c = edit.crop {
            let x = min((c.minX * tw).rounded(), tw - 1)
            let y = min((c.minY * th).rounded(), th - 1)
            cut = CGRect(
                x: x, y: y, width: min(max(1, (c.width * tw).rounded()), tw - x),
                height: min(max(1, (c.height * th).rounded()), th - y))
        } else {
            cut = CGRect(x: 0, y: 0, width: tw, height: th)
        }
        let (cw, ch) = (Int(cut.width), Int(cut.height))
        if let width = edit.width, width < cw {
            sized = PixelSize(width: width, height: max(1, ch * width / cw))
        } else {
            sized = PixelSize(width: cw, height: ch)
        }
        guard edit.hasFrame else {
            (box, out) = (sized, sized)
            return
        }
        let frame = edit.frame.size ?? Self.fitted(sized, in: PixelSize(width: Self.longestFrame, height: Self.longestFrame))
        let margin = min(frame.width, frame.height) * edit.padding / 100
        box = Self.fitted(
            sized, in: PixelSize(width: max(1, frame.width - 2 * margin), height: max(1, frame.height - 2 * margin)))
        out = frame
    }

    var sizeAfterCrop: PixelSize { PixelSize(width: Int(cut.width), height: Int(cut.height)) }

    /// Made smaller to fit, never larger.
    private static func fitted(_ size: PixelSize, in room: PixelSize) -> PixelSize {
        guard size.width > room.width || size.height > room.height else { return size }
        let scale = min(Double(room.width) / Double(size.width), Double(room.height) / Double(size.height))
        return PixelSize(
            width: max(1, Int(Double(size.width) * scale)), height: max(1, Int(Double(size.height) * scale)))
    }
}

enum CropShape: String, CaseIterable, Identifiable {
    case free = "Free"
    case original = "Original"
    case square = "Square"
    case fourThree = "4:3"
    case threeTwo = "3:2"
    case sixteenNine = "16:9"
    case fourFive = "4:5"
    case nineSixteen = "9:16"
    case linkCard = "Link card"

    var id: Self { self }

    /// Width over height. Nil for a free crop, and for the picture's own shape.
    var ratio: CGFloat? {
        switch self {
        case .free, .original: nil
        case .square: 1
        case .fourThree: 4 / 3
        case .threeTwo: 3 / 2
        case .sixteenNine: 16 / 9
        case .fourFive: 4 / 5
        case .nineSixteen: 9 / 16
        case .linkCard: 1200 / 630
        }
    }
}

enum FrameSize: String, CaseIterable, Identifiable {
    case original = "Original"
    case square = "Square"
    case linkCard = "Link card"
    case wide = "Wide"
    case portrait = "Portrait"
    case story = "Story"
    case banner = "Banner"

    var id: Self { self }

    /// Nil is as large as the picture.
    var size: PixelSize? {
        switch self {
        case .original: nil
        case .square: PixelSize(width: 1200, height: 1200)
        case .linkCard: PixelSize(width: 1200, height: 630)
        case .wide: PixelSize(width: 1920, height: 1080)
        case .portrait: PixelSize(width: 1080, height: 1350)
        case .story: PixelSize(width: 1080, height: 1920)
        case .banner: PixelSize(width: 1500, height: 500)
        }
    }
}

/// Moving and resizing the crop box. Everything is in fractions of the picture.
enum CropBox {
    enum Grip: Equatable {
        case inside
        case corner(isRight: Bool, isBottom: Bool)
    }

    static let whole = CGRect(x: 0, y: 0, width: 1, height: 1)

    static func moved(_ box: CGRect, by d: CGSize) -> CGRect {
        CGRect(
            x: min(max(0, box.minX + d.width), 1 - box.width), y: min(max(0, box.minY + d.height), 1 - box.height),
            width: box.width, height: box.height)
    }

    /// The box with one corner at `point` and the opposite one where it was.
    /// - Parameter aspect: width over height, for a shape that is kept.
    static func resized(
        _ box: CGRect, isRight: Bool, isBottom: Bool, to point: CGPoint, aspect: CGFloat?, least: CGSize
    ) -> CGRect {
        let fixed = CGPoint(x: isRight ? box.minX : box.maxX, y: isBottom ? box.minY : box.maxY)
        let room = CGSize(width: isRight ? 1 - fixed.x : fixed.x, height: isBottom ? 1 - fixed.y : fixed.y)
        var width = max(isRight ? point.x - fixed.x : fixed.x - point.x, least.width)
        var height = max(isBottom ? point.y - fixed.y : fixed.y - point.y, least.height)
        if let aspect {
            width = min(max(width, height * aspect), room.width, room.height * aspect)
            height = width / aspect
        } else {
            (width, height) = (min(width, room.width), min(height, room.height))
        }
        return CGRect(
            x: isRight ? fixed.x : fixed.x - width, y: isBottom ? fixed.y : fixed.y - height, width: width, height: height)
    }

    /// The box made larger or smaller about its middle, for someone who can't drag it.
    static func scaled(_ box: CGRect, by factor: CGFloat) -> CGRect {
        let factor = min(factor, 1 / box.width, 1 / box.height)
        let size = CGSize(width: max(0.05, box.width * factor), height: max(0.05, box.height * factor))
        let new = CGRect(x: box.midX - size.width / 2, y: box.midY - size.height / 2, width: size.width, height: size.height)
        return moved(new, by: .zero)
    }
}

/// A picture that was read to be edited: one for the screen, and the size of the original.
struct EditablePicture: @unchecked Sendable {
    let image: CGImage
    let size: PixelSize

    /// The core's limit.
    static let mostPixels = 40_000_000

    static func read(_ data: Data) throws -> EditablePicture {
        guard let source = CGImageSourceCreateWithData(data as CFData, nil),
            let facts = CGImageSourceCopyPropertiesAtIndex(source, 0, nil) as? [CFString: Any],
            let width = facts[kCGImagePropertyPixelWidth] as? Int, let height = facts[kCGImagePropertyPixelHeight] as? Int
        else { throw problem("This picture can't be read.") }
        // The core turns only a JPEG upright.
        let isJPEG = NotePictures.kind(data) == "JPEG"
        guard isJPEG || CGImageSourceGetCount(source) <= 1 else { throw problem("A moving picture can't be edited.") }
        guard width * height <= mostPixels else {
            throw problem("This picture is \(width) × \(height) pixels, which is too large to edit here.")
        }
        let options: [CFString: Any] = [
            kCGImageSourceCreateThumbnailFromImageAlways: true, kCGImageSourceCreateThumbnailWithTransform: isJPEG,
            kCGImageSourceThumbnailMaxPixelSize: 2400,
        ]
        guard let image = CGImageSourceCreateThumbnailAtIndex(source, 0, options as CFDictionary) else {
            throw problem("This picture can't be read.")
        }
        let isOnItsSide = isJPEG && (facts[kCGImagePropertyOrientation] as? Int ?? 1) >= 5
        return EditablePicture(image: image, size: PixelSize(width: width, height: height).turned(isOnItsSide ? 1 : 0))
    }

    private static func problem(_ text: String) -> OmasivError { OmasivError(code: "picture", message: text) }
}
