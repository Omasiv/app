import Foundation
import ImageIO
import OmasivKit
import SwiftUI

/// The sites' icons, kept on this device only, one file per site (ADR 0193). The site badge shows a site's icon when it
/// has one, else its initial.
@MainActor @Observable
final class SiteIconStore {
    private let folder: URL
    private var images: [UUID: CGImage] = [:]

    init(folder: URL) {
        self.folder = folder
        let files = (try? FileManager.default.contentsOfDirectory(at: folder, includingPropertiesForKeys: nil)) ?? []
        for file in files {
            if let id = UUID(uuidString: file.lastPathComponent), let data = try? Data(contentsOf: file),
                let image = Self.image(from: data)
            {
                images[id] = image
            }
        }
    }

    func image(for id: UUID) -> CGImage? { images[id] }

    /// Keeps an icon for a site, in place of the one it had. Data the system cannot draw is refused.
    func keep(_ data: Data, for id: UUID) throws {
        guard let image = Self.image(from: data) else {
            throw OmasivError(code: "invalid", message: "That icon can't be shown.")
        }
        try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
        try data.write(to: file(for: id), options: .atomic)
        images[id] = image
    }

    func remove(for id: UUID) {
        try? FileManager.default.removeItem(at: file(for: id))
        images[id] = nil
    }

    private func file(for id: UUID) -> URL { folder.appendingPathComponent(id.uuidString) }

    /// The first icon, best first as the core lists them, that is not too large and can be drawn (ADR 0194).
    nonisolated static func firstSmall(_ icons: [SiteIcon]) -> Data? {
        for icon in icons where !icon.tooLarge {
            if let data = Data(base64Encoded: icon.data), image(from: data) != nil { return data }
        }
        return nil
    }

    /// The icon's first image, or nil when the system cannot draw it.
    nonisolated static func image(from data: Data) -> CGImage? {
        guard let source = CGImageSourceCreateWithData(data as CFData, nil), CGImageSourceGetCount(source) > 0 else {
            return nil
        }
        // An .ico holds several sizes: the largest draws best.
        var best: CGImage?
        for index in 0..<CGImageSourceGetCount(source) {
            if let image = CGImageSourceCreateImageAtIndex(source, index, nil), image.width > (best?.width ?? 0) {
                best = image
            }
        }
        return best
    }
}
