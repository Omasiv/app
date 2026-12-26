import CryptoKit
import Foundation
import ImageIO
import UniformTypeIdentifiers

/// The pictures of saved copies. One is asked of its site when a copy that shows it is opened, and is kept in this device's
/// cache, never in the Library (ADR 0133).
actor CopyPictures {
    struct Picture: Sendable {
        let image: CGImage
        /// The picture as the site sent it.
        let file: URL
    }

    enum Failure: Error { case notAPicture, tooLarge, refused }

    typealias Download = @Sendable (URLRequest) async throws -> (URL, URLResponse)

    static let shared = CopyPictures(
        folder: URL.cachesDirectory.appending(path: "omasiv-copy-pictures", directoryHint: .isDirectory))

    private let folder: URL
    private let limit: Int
    private let download: Download
    /// The proportions of what was shown, so that the space is right when it comes back on the screen.
    private var shapes: [URL: CGSize] = [:]

    static let largestFile = 30_000_000
    /// Wider than any column, and small enough to hold many.
    static let largestSide = 2048
    static let thumbnailSide = 240
    /// What a tall picture may take, and the longest side that the screen can draw.
    static let mostPixels = 12_000_000
    static let longestSide = 16_000

    init(folder: URL, limit: Int = 300_000_000, download: @escaping Download = CopyPictures.fromTheWeb) {
        self.folder = folder
        self.limit = limit
        self.download = download
    }

    func shape(_ url: URL) -> CGSize? { shapes[url] }

    func picture(_ url: URL) async throws -> Picture {
        let file = folder.appending(path: Self.name(url))
        if let image = Self.read(file) {
            // The oldest go first when the cache is full, so one that is used is made new.
            try? FileManager.default.setAttributes([.modificationDate: Date()], ofItemAtPath: file.path)
            return found(image, file, url)
        }
        let (temporary, response) = try await download(Self.request(url))
        defer { try? FileManager.default.removeItem(at: temporary) }
        if let status = (response as? HTTPURLResponse)?.statusCode, !(200..<300).contains(status) {
            throw Failure.refused
        }
        guard Self.size(temporary) <= Self.largestFile else { throw Failure.tooLarge }
        guard let image = Self.read(temporary) else { throw Failure.notAPicture }
        try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
        try? FileManager.default.removeItem(at: file)
        try FileManager.default.copyItem(at: temporary, to: file)
        trim(keeping: file)
        return found(image, file, url)
    }

    /// Drops the kept copy of a picture that has changed where it is from.
    func forget(_ url: URL) { try? FileManager.default.removeItem(at: folder.appending(path: Self.name(url))) }

    /// A picture for a row of a list.
    func thumbnail(_ url: URL) async throws -> CGImage {
        let file = folder.appending(path: Self.name(url))
        if let image = Self.read(file, side: Self.thumbnailSide) { return image }
        let found = try await picture(url)
        return Self.read(found.file, side: Self.thumbnailSide) ?? found.image
    }

    /// A copy of a picture's file with the ending its kind has, for the system's viewer.
    func preview(_ picture: Picture, name: String) throws -> URL {
        let source = CGImageSourceCreateWithURL(picture.file as CFURL, nil)
        let type =
            Self.isPDF(picture.file) ? .pdf : source.flatMap(CGImageSourceGetType).flatMap { UTType($0 as String) } ?? .png
        let folder = FileManager.default.temporaryDirectory.appending(path: "omasiv-preview")
        try? FileManager.default.removeItem(at: folder)
        try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
        let words = name.filter { $0.isLetter || $0.isNumber || $0 == " " }.prefix(60)
        let file = folder.appending(path: words.isEmpty ? "Picture" : String(words))
            .appendingPathExtension(for: type)
        try FileManager.default.copyItem(at: picture.file, to: file)
        return file
    }

    private func found(_ image: CGImage, _ file: URL, _ url: URL) -> Picture {
        shapes[url] = CGSize(width: image.width, height: image.height)
        return Picture(image: image, file: file)
    }

    private func trim(keeping file: URL) {
        let keys: Set<URLResourceKey> = [.fileSizeKey, .contentModificationDateKey]
        let files =
            (try? FileManager.default.contentsOfDirectory(at: folder, includingPropertiesForKeys: Array(keys))) ?? []
        var kept = files.compactMap { file -> (url: URL, size: Int, used: Date)? in
            guard let values = try? file.resourceValues(forKeys: keys) else { return nil }
            return (file, values.fileSize ?? 0, values.contentModificationDate ?? .distantPast)
        }.sorted { $0.used < $1.used }
        var total = kept.reduce(0) { $0 + $1.size }
        while total > limit, let oldest = kept.first {
            kept.removeFirst()
            guard oldest.url.lastPathComponent != file.lastPathComponent else { continue }
            try? FileManager.default.removeItem(at: oldest.url)
            total -= oldest.size
        }
    }

    /// Asks over a secure connection, with nothing that says who asks or from which page.
    static func request(_ url: URL) -> URLRequest {
        var address = URLComponents(url: url, resolvingAgainstBaseURL: true)
        if address?.scheme?.lowercased() == "http" { address?.scheme = "https" }
        var request = URLRequest(url: address?.url ?? url, timeoutInterval: 30)
        request.httpShouldHandleCookies = false
        // What the core says when it reads a page for its copy.
        request.setValue("Mozilla/5.0 (compatible; reader)", forHTTPHeaderField: "User-Agent")
        return request
    }

    private static let session: URLSession = {
        let configuration = URLSessionConfiguration.ephemeral
        configuration.httpCookieAcceptPolicy = .never
        configuration.httpShouldSetCookies = false
        configuration.urlCredentialStorage = nil
        configuration.urlCache = nil
        configuration.timeoutIntervalForResource = 60
        return URLSession(configuration: configuration)
    }()

    static let fromTheWeb: Download = { try await session.download(for: $0) }

    private static func name(_ url: URL) -> String {
        SHA256.hash(data: Data(url.absoluteString.utf8)).map { String(format: "%02x", $0) }.joined()
    }

    private static func size(_ file: URL) -> Int {
        (try? file.resourceValues(forKeys: [.fileSizeKey]))?.fileSize ?? 0
    }

    private static func isPDF(_ file: URL) -> Bool {
        guard let handle = try? FileHandle(forReadingFrom: file) else { return false }
        defer { try? handle.close() }
        return (try? handle.read(upToCount: 5)) == Data("%PDF-".utf8)
    }

    /// A PDF's first page on white, or nil for one that is locked, damaged or empty (ADR 0243).
    private static func firstPage(_ file: URL, side: Int) -> CGImage? {
        guard let document = CGPDFDocument(file as CFURL), document.isUnlocked, let page = document.page(at: 1) else {
            return nil
        }
        let box = page.getBoxRect(.cropBox)
        let isTurned = page.rotationAngle % 180 != 0
        let size = isTurned ? CGSize(width: box.height, height: box.width) : box.size
        guard size.width >= 1, size.height >= 1 else { return nil }
        let scale = CGFloat(side) / max(size.width, size.height)
        let (width, height) = (max(1, Int(size.width * scale)), max(1, Int(size.height * scale)))
        guard
            let context = CGContext(
                data: nil, width: width, height: height, bitsPerComponent: 8, bytesPerRow: 0,
                space: CGColorSpace(name: CGColorSpace.sRGB)!, bitmapInfo: CGImageAlphaInfo.noneSkipLast.rawValue)
        else { return nil }
        context.setFillColor(CGColor(red: 1, green: 1, blue: 1, alpha: 1))
        context.fill(CGRect(x: 0, y: 0, width: width, height: height))
        context.interpolationQuality = .high
        // The page's own transform only makes a page smaller, so a small one is scaled here.
        context.scaleBy(x: scale, y: scale)
        context.concatenate(
            page.getDrawingTransform(.cropBox, rect: CGRect(origin: .zero, size: size), rotate: 0, preserveAspectRatio: true))
        context.drawPDFPage(page)
        return context.makeImage()
    }

    /// An icon file has the same picture in several sizes, and the first can be the smallest.
    private static func largest(_ source: CGImageSource) -> Int {
        guard CGImageSourceGetType(source) as String? == UTType.ico.identifier else { return 0 }
        func width(_ index: Int) -> Int {
            let values = CGImageSourceCopyPropertiesAtIndex(source, index, nil) as? [CFString: Any]
            return values?[kCGImagePropertyPixelWidth] as? Int ?? 0
        }
        return (0..<CGImageSourceGetCount(source)).max { width($0) < width($1) } ?? 0
    }

    /// The longest side to read a picture at. A tall one, such as a long comic, keeps its width, or it could not be read.
    static func side(width: Int, height: Int, limit: Int) -> Int {
        guard width > 0, height > width else { return limit }
        let (width, height) = (Double(width), Double(height))
        let scale = min(
            1, Double(limit) / width, Double(longestSide) / height, (Double(mostPixels) / (width * height)).squareRoot()
        )
        return max(limit, Int(height * scale))
    }

    private static func side(_ source: CGImageSource, _ index: Int, limit: Int) -> Int {
        let values = CGImageSourceCopyPropertiesAtIndex(source, index, nil) as? [CFString: Any]
        let size = (
            values?[kCGImagePropertyPixelWidth] as? Int ?? 0, values?[kCGImagePropertyPixelHeight] as? Int ?? 0
        )
        // From 5 on, the picture lies on its side in the file.
        let isTurned = (values?[kCGImagePropertyOrientation] as? Int ?? 1) >= 5
        return side(width: isTurned ? size.1 : size.0, height: isTurned ? size.0 : size.1, limit: limit)
    }

    /// Reads a picture at the size it is shown, so that a huge one does not fill the memory.
    private static func read(_ file: URL, side: Int = largestSide) -> CGImage? {
        if isPDF(file) { return firstPage(file, side: side) }
        guard let source = CGImageSourceCreateWithURL(file as CFURL, nil) else { return nil }
        let index = largest(source)
        return CGImageSourceCreateThumbnailAtIndex(
            source, index,
            [
                kCGImageSourceCreateThumbnailFromImageAlways: true, kCGImageSourceCreateThumbnailWithTransform: true,
                kCGImageSourceThumbnailMaxPixelSize: Self.side(source, index, limit: side),
                kCGImageSourceShouldCacheImmediately: true,
            ] as CFDictionary)
    }
}
