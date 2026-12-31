import CoreGraphics
import Foundation
import ImageIO
import UniformTypeIdentifiers

/// Pictures for a reply, made as small as each network wants them (ADR 0278).
enum ReplyPictures {
    /// The core refuses larger ones (`postmedia.MaxBlueskyImage`, `postmedia.MaxFediverseImage`).
    static func limit(_ dest: CrossPostDestination) -> Int { dest == .bluesky ? 1_000_000 : 8 << 20 }

    private static let sides = [2048, 1600, 1200, 800]

    /// The picture as it is sent, or nil when it is not one. It is always drawn again, so that where and when a photo was taken
    /// does not go out with it. Only a GIF that moves stays as it is, and only the fediverse shows those.
    static func prepared(_ data: Data, for dest: CrossPostDestination) -> Data? {
        guard let source = CGImageSourceCreateWithData(data as CFData, nil) else { return nil }
        let limit = limit(dest)
        if dest == .fediverse, CGImageSourceGetType(source) as String? == UTType.gif.identifier,
            CGImageSourceGetCount(source) > 1, data.count <= limit
        {
            return data
        }
        for side in sides {
            guard let image = drawn(source, side: side) else { return nil }
            if isClear(image), let png = encoded(image, .png, quality: 1), png.count <= limit { return png }
            guard let solid = onWhite(image) else { return nil }
            for quality in [0.85, 0.7, 0.5] {
                if let jpeg = encoded(solid, .jpeg, quality: quality), jpeg.count <= limit { return jpeg }
            }
        }
        return nil
    }

    /// Upright, and no larger than it was.
    private static func drawn(_ source: CGImageSource, side: Int) -> CGImage? {
        CGImageSourceCreateThumbnailAtIndex(
            source, 0,
            [
                kCGImageSourceCreateThumbnailFromImageAlways: true, kCGImageSourceCreateThumbnailWithTransform: true,
                kCGImageSourceThumbnailMaxPixelSize: side,
            ] as CFDictionary)
    }

    private static func isClear(_ image: CGImage) -> Bool {
        ![.none, .noneSkipFirst, .noneSkipLast].contains(image.alphaInfo)
    }

    /// A JPEG has no clear parts, and they would turn black.
    private static func onWhite(_ image: CGImage) -> CGImage? {
        guard isClear(image) else { return image }
        guard let space = CGColorSpace(name: CGColorSpace.sRGB),
            let context = CGContext(
                data: nil, width: image.width, height: image.height, bitsPerComponent: 8, bytesPerRow: 0, space: space,
                bitmapInfo: CGImageAlphaInfo.noneSkipLast.rawValue)
        else { return nil }
        let box = CGRect(x: 0, y: 0, width: image.width, height: image.height)
        context.setFillColor(CGColor(red: 1, green: 1, blue: 1, alpha: 1))
        context.fill(box)
        context.draw(image, in: box)
        return context.makeImage()
    }

    private static func encoded(_ image: CGImage, _ type: UTType, quality: Double) -> Data? {
        let out = NSMutableData()
        guard let target = CGImageDestinationCreateWithData(out, type.identifier as CFString, 1, nil) else { return nil }
        CGImageDestinationAddImage(target, image, [kCGImageDestinationLossyCompressionQuality: quality] as CFDictionary)
        return CGImageDestinationFinalize(target) ? out as Data : nil
    }
}
