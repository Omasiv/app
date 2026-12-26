import Foundation
import ImageIO
import OmasivKit
import UniformTypeIdentifiers

/// Pictures in notes (ADR 0166). A picture is kept in the Library beside the notes, and a note links to it relatively, so
/// any Markdown editor shows it.
enum NotePictures {
    /// The kinds the Library keeps as they are. Anything else that is a picture, such as a photo in HEIC, becomes a JPEG.
    private static let kept: [UTType] = [.png, .jpeg, .gif, .webP]

    /// The picture as the Library keeps it, or nil when it is not one.
    static func prepared(_ data: Data) -> Data? {
        guard let source = CGImageSourceCreateWithData(data as CFData, nil), let type = CGImageSourceGetType(source)
        else { return nil }
        if let kind = UTType(type as String), kept.contains(where: kind.conforms(to:)) { return data }
        // The photo's turn is kept by drawing it upright.
        let options: [CFString: Any] = [
            kCGImageSourceCreateThumbnailFromImageAlways: true, kCGImageSourceCreateThumbnailWithTransform: true,
            kCGImageSourceThumbnailMaxPixelSize: 4096,
        ]
        guard let image = CGImageSourceCreateThumbnailAtIndex(source, 0, options as CFDictionary) else { return nil }
        let out = NSMutableData()
        guard let target = CGImageDestinationCreateWithData(out, UTType.jpeg.identifier as CFString, 1, nil) else {
            return nil
        }
        CGImageDestinationAddImage(target, image, [kCGImageDestinationLossyCompressionQuality: 0.85] as CFDictionary)
        return CGImageDestinationFinalize(target) ? out as Data : nil
    }

    /// The picture as a site keeps it: an AVIF stays one, which a note would not keep, and what the system cannot read is
    /// left to the core.
    static func forSite(_ data: Data) -> Data { kind(data) == "AVIF" ? data : prepared(data) ?? data }

    /// A picture's format from its bytes, as `MediaShelf.format` names one: "JPEG", "WEBP", "SVG". Empty for anything else.
    static func kind(_ data: Data) -> String {
        if let source = CGImageSourceCreateWithData(data as CFData, nil),
            let type = CGImageSourceGetType(source).flatMap({ UTType($0 as String) })
        {
            if type.conforms(to: .jpeg) { return "JPEG" }
            return type.preferredFilenameExtension?.uppercased() ?? ""
        }
        return String(decoding: data.prefix(1024), as: UTF8.self).contains("<svg") ? "SVG" : ""
    }

    /// The picture at a size for the screen.
    static func image(_ data: Data) -> CGImage? {
        guard let source = CGImageSourceCreateWithData(data as CFData, nil) else { return nil }
        return CGImageSourceCreateThumbnailAtIndex(
            source, 0,
            [
                kCGImageSourceCreateThumbnailFromImageAlways: true, kCGImageSourceCreateThumbnailWithTransform: true,
                kCGImageSourceThumbnailMaxPixelSize: 800,
            ] as CFDictionary)
    }

    /// The line a note gets for a picture. The scratchpad is at the Library's root, and a note is in `notes/`.
    /// The line that holds a picture's place while it is kept. Its link is empty, so no editor shows a broken picture. The
    /// tag tells it apart from any other, also one left in a note before.
    static func placeholder(_ tag: String = String(UUID().uuidString.prefix(6)).lowercased()) -> String {
        "![Adding picture \(tag)…]()"
    }

    /// Puts `line` in the place of `placeholder`, or takes the placeholder's line away when `line` is empty.
    static func swap(_ placeholder: String, with line: String, in body: String) -> String {
        guard let range = body.range(of: placeholder) else { return body }
        var end = range.upperBound
        if line.isEmpty, end < body.endIndex, body[end] == "\n" { end = body.index(after: end) }
        return body.replacingCharacters(in: range.lowerBound..<end, with: line)
    }

    static func markdown(link: String, isScratchpad: Bool) -> String {
        "![](\(isScratchpad ? "notes/" : "")\(link))"
    }

    /// The core's link for a picture's address in a note, as `LibraryPlace.base` resolves it, or nil.
    static func link(_ url: URL) -> String? {
        guard url.scheme == LibraryPlace.root.scheme,
            let match = url.path.wholeMatch(of: /\/notes\/(pictures\/[0-9a-f]{32}\.(?:jpg|png|gif|webp|avif))/)
        else { return nil }
        return String(match.1)
    }

    /// The pictures of notes, read from the Library through the core rather than from the web.
    static func store(_ keeper: any NoteKeeper) -> CopyPictures {
        CopyPictures(
            folder: URL.cachesDirectory.appending(path: "omasiv-note-pictures", directoryHint: .isDirectory)
        ) { request in
            guard let url = request.url, let link = link(url) else { throw CopyPictures.Failure.refused }
            let file = try await keeper.pictureFile(link)
            // The store removes what it is given, and the core's file is kept.
            let copy = FileManager.default.temporaryDirectory.appending(path: UUID().uuidString)
            try FileManager.default.copyItem(at: file, to: copy)
            let ok = HTTPURLResponse(url: url, statusCode: 200, httpVersion: nil, headerFields: nil) ?? URLResponse()
            return (copy, ok)
        }
    }
}
