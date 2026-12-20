import OmasivKit
import SwiftUI

/// A feed's icon from its site, or its letter until there is one (ADR 0152).
struct FeedBadge: View {
    let feed: ReaderSource
    let size: CGFloat

    @Environment(\.colorScheme) private var scheme

    private var url: URL? { SavedRow.webURL(feed.icon) }
    private var shape: RoundedRectangle { RoundedRectangle(cornerRadius: size > 24 ? 7 : size * 0.25) }

    var body: some View {
        Group {
            if let url, let icon = FeedIcons.shared[url] {
                Image(decorative: icon.image, scale: 1)
                    .resizable()
                    .interpolation(.high)
                    .scaledToFit()
                    .frame(width: size, height: size)
                    .background(icon.tone.tile(in: scheme))
                    .clipShape(shape)
            } else {
                SiteBadge(name: ReaderModel.name(feed), size: size)
            }
        }
        .accessibilityHidden(true)
        .task(id: url) { if let url { await FeedIcons.shared.load(url) } }
    }
}

/// How an icon's picture stands out from the page. Many are only lines on nothing.
enum IconTone: Equatable {
    /// It fills its square, or has colours that show on any page.
    case any
    case light
    case dark

    /// What goes behind the icon. Nothing, unless it would be lost on the page.
    func tile(in scheme: ColorScheme) -> Color {
        switch (self, scheme) {
        case (.dark, .dark): .white
        case (.light, .light): Color(white: 0.15)
        default: .clear
        }
    }

    init(_ image: CGImage) {
        let side = 32
        var pixels = [UInt8](repeating: 0, count: side * side * 4)
        pixels.withUnsafeMutableBytes { bytes in
            let canvas = CGContext(
                data: bytes.baseAddress, width: side, height: side, bitsPerComponent: 8, bytesPerRow: side * 4,
                space: CGColorSpaceCreateDeviceRGB(), bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue)
            canvas?.draw(image, in: CGRect(x: 0, y: 0, width: side, height: side))
        }
        // The colours are multiplied by the alpha already, so the sum counts each pixel by how much of it shows.
        var (cover, light) = (0.0, 0.0)
        for pixel in stride(from: 0, to: pixels.count, by: 4) {
            cover += Double(pixels[pixel + 3])
            light +=
                0.299 * Double(pixels[pixel]) + 0.587 * Double(pixels[pixel + 1]) + 0.114 * Double(pixels[pixel + 2])
        }
        let share = cover / Double(side * side * 255)
        // A round or rounded icon has a ground of its own.
        guard share > 0, share < 0.7 else {
            self = .any
            return
        }
        let level = light / cover
        self = level < 0.35 ? .dark : level > 0.75 ? .light : .any
    }
}

/// The icons that were shown, so that a row has its icon at once, and a site without one is asked once.
@MainActor
@Observable
final class FeedIcons {
    static let shared = FeedIcons(pictures: .shared)

    struct Icon {
        let image: CGImage
        let tone: IconTone
    }

    private var found: [URL: Icon] = [:]
    @ObservationIgnored private var asked: Set<URL> = []
    @ObservationIgnored private let pictures: CopyPictures

    init(pictures: CopyPictures) { self.pictures = pictures }

    subscript(url: URL) -> Icon? { found[url] }

    func load(_ url: URL) async {
        guard asked.insert(url).inserted else { return }
        // Not the row's own task: the row can leave the screen first.
        let result = await Task { [pictures] in try await pictures.thumbnail(url) }.result
        switch result {
        // One that is a pixel or two is not an icon.
        case .success(let image):
            if min(image.width, image.height) > 2 { found[url] = Icon(image: image, tone: IconTone(image)) }
        // The site has none.
        case .failure(is CopyPictures.Failure): break
        // It could not be reached, so a later row asks again.
        case .failure: asked.remove(url)
        }
    }
}
