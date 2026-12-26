import Foundation
import OmasivKit
import UniformTypeIdentifiers

/// A site's media files as folders to browse (ADR 0224). A media folder or bucket is a target; with several, the first
/// level is the targets themselves.
struct MediaShelf: Equatable {
    enum Filter: String, CaseIterable, Identifiable {
        case all, images, documents, unused

        var id: Self { self }
        var title: String { self == .all ? "All Files" : rawValue.capitalized }
    }

    /// Where the page is: a target, "" for the first level, and the folders inside it.
    struct Place: Hashable {
        var target = ""
        var folders: [String] = []
    }

    struct Folder: Equatable, Identifiable {
        let name: String
        let place: Place
        /// The files in it, also those in its own folders.
        let count: Int
        var id: Place { place }
    }

    struct Crumb: Equatable, Identifiable {
        let title: String
        let place: Place
        var id: Place { place }
    }

    let targets: [SchemaMedia]
    /// Every file but the hidden ones, such as .gitkeep.
    let files: [MediaAsset]

    init(_ assets: [MediaAsset], targets: [SchemaMedia]) {
        // A target that only a draft of the settings renames still shows its files.
        let missing = Set(assets.map(\.target)).subtracting(targets.map(\.name)).sorted()
        self.targets = targets + missing.map { SchemaMedia(name: $0) }
        files = assets.filter { !Self.name($0).hasPrefix(".") }
    }

    private var hasSeveral: Bool { targets.count > 1 }

    // MARK: Browsing

    /// The place with its target said: with one target, the first level is that target's own.
    private func resolved(_ place: Place) -> Place {
        place.target.isEmpty && !hasSeveral ? Place(target: targets.first?.name ?? "") : place
    }

    func folders(in place: Place, filter: Filter = .all) -> [Folder] {
        // A filter's files are one list, whatever folder they are in.
        guard filter == .all else { return [] }
        let place = resolved(place)
        guard !place.target.isEmpty else {
            return targets.map { target in
                Folder(
                    name: target.name, place: Place(target: target.name),
                    count: files.count { $0.target == target.name })
            }
        }
        var counts: [String: Int] = [:]
        for file in files where isIn(place, file) {
            let rest = folderPath(file).dropFirst(place.folders.count)
            if let next = rest.first { counts[next, default: 0] += 1 }
        }
        return counts.keys.sorted { $0.localizedStandardCompare($1) == .orderedAscending }.map {
            Folder(name: $0, place: Place(target: place.target, folders: place.folders + [$0]), count: counts[$0] ?? 0)
        }
    }

    func files(in place: Place, filter: Filter = .all) -> [MediaAsset] {
        let place = resolved(place)
        let found = files.filter { file in
            switch filter {
            case .all: !place.target.isEmpty && file.target == place.target && folderPath(file) == place.folders
            case .images: isIn(place, file) && Self.isImage(file)
            case .documents: isIn(place, file) && !Self.isImage(file)
            case .unused: isIn(place, file) && file.usage.isEmpty
            }
        }
        return found.sorted { Self.name($0).localizedStandardCompare(Self.name($1)) == .orderedAscending }
    }

    /// The way back up, ending with where the page is. Empty at the first level.
    func crumbs(_ place: Place) -> [Crumb] {
        var out = hasSeveral && !place.target.isEmpty ? [Crumb(title: place.target, place: Place(target: place.target))] : []
        for i in place.folders.indices {
            out.append(
                Crumb(
                    title: place.folders[i],
                    place: Place(target: place.target, folders: Array(place.folders[...i]))))
        }
        return out.isEmpty ? [] : [Crumb(title: "All", place: Place())] + out
    }

    /// The nearest place at or above `place` that still has something in it, so that a deleted folder is not shown empty.
    func nearest(_ place: Place) -> Place {
        guard targets.contains(where: { $0.name == place.target }) else { return Place() }
        var place = place
        while !place.folders.isEmpty, !files.contains(where: { isIn(place, $0) }) { place.folders.removeLast() }
        return place
    }

    func place(of file: MediaAsset) -> Place { Place(target: file.target, folders: folderPath(file)) }

    private func isIn(_ place: Place, _ file: MediaAsset) -> Bool {
        place.target.isEmpty || (file.target == place.target && folderPath(file).starts(with: place.folders))
    }

    /// The folders a file is in, below its target's own.
    private func folderPath(_ file: MediaAsset) -> [String] {
        let target = targets.first { $0.name == file.target }
        let root = file.key.isEmpty ? target?.input ?? "" : Self.fixedPrefix(target?.s3?.prefix ?? "")
        let parts = (file.key.isEmpty ? file.path : file.key).split(separator: "/").map(String.init)
        let base = root.split(separator: "/").map(String.init)
        return Array(parts.dropLast().dropFirst(parts.starts(with: base) ? base.count : 0))
    }

    /// The part of a bucket's folder before {year} or {month}: the core lists everything under it.
    private static func fixedPrefix(_ prefix: String) -> String {
        guard let brace = prefix.firstIndex(of: "{") else { return prefix }
        return String(prefix[..<brace])
    }

    // MARK: Adding

    /// Where a file added at `place` goes: the open target, or the site's first. In a bucket whose folder is made from the
    /// date, the date decides the folder.
    func destination(_ place: Place) -> (target: SchemaMedia, folder: String)? {
        let place = resolved(place)
        guard let target = targets.first(where: { $0.name == place.target }) ?? targets.first else { return nil }
        let isDated = target.storage == "s3" && target.s3?.prefix.contains("{") == true
        return (target, isDated || place.target.isEmpty ? "" : place.folders.joined(separator: "/"))
    }

    /// "public/images/2026", or a bucket's name and folder.
    static func describe(_ target: SchemaMedia, folder: String) -> String {
        let root = target.storage == "s3" ? target.name : target.input
        return folder.isEmpty ? root : "\(root)/\(folder)"
    }

    /// What the system's file picker offers for them.
    static let attachmentTypes: [UTType] = [.pdf, .plainText, .commaSeparatedText, .zip]

    /// The kinds the core stores as they are; anything else has to be a picture.
    static func isAttachment(_ name: String) -> Bool {
        ["pdf", "txt", "csv", "zip"].contains((name as NSString).pathExtension.lowercased())
    }

    // MARK: Words

    static func name(_ file: MediaAsset) -> String {
        ((file.key.isEmpty ? file.path : file.key) as NSString).lastPathComponent
    }

    static func isImage(_ file: MediaAsset) -> Bool { file.kind == "image" }

    /// Whether the system can draw it. It has no reader for SVG.
    static func canDraw(_ file: MediaAsset) -> Bool { (isImage(file) && format(file) != "SVG") || isPDF(file) }

    /// Drawn as its first page (ADR 0243).
    static func isPDF(_ file: MediaAsset) -> Bool { format(file) == "PDF" }

    static func format(_ file: MediaAsset) -> String {
        let ending = (name(file) as NSString).pathExtension.uppercased()
        return ending == "JPG" ? "JPEG" : ending
    }

    /// "JPEG · 240 KB · cdn". The target is said when there are several.
    func facts(_ file: MediaAsset) -> String {
        var parts = [Self.format(file)]
        if file.sizeKnown { parts.append(file.size.formatted(.byteCount(style: .file))) }
        if hasSeveral { parts.append(file.target) }
        return parts.filter { !$0.isEmpty }.joined(separator: " · ")
    }

    /// A post's own name, from its path.
    static func postName(_ use: MediaUsage) -> String {
        let path = use.path as NSString
        let name = (path.lastPathComponent as NSString).deletingPathExtension
        let folder = (path.deletingLastPathComponent as NSString).lastPathComponent
        return name == "index" && !folder.isEmpty ? folder : name
    }

    /// What deleting a file does. `uses` are the posts that use it, or nil when they could not be read.
    static func deleteMessage(_ file: MediaAsset, uses: [MediaUsage]?) -> String {
        let after =
            file.source == "s3"
            ? "It is deleted from the storage at once and can't be brought back."
            : "It leaves the published site at once, and stays in the site's history."
        guard let uses else { return "The posts that use it couldn't be read. \(after)" }
        guard !uses.isEmpty else { return "No post uses it, but a page or the theme might. \(after)" }
        let names = uses.map(postName)
        let shown = names.prefix(5).joined(separator: ", ")
        let more = names.count > 5 ? " and \(names.count - 5) more" : ""
        return "\(names.count == 1 ? "This post loses" : "These posts lose") it: \(shown)\(more). \(after)"
    }

    /// What the page says about targets that could not be listed whole. `ready` are the targets this device has keys for.
    static func notes(_ statuses: [MediaTargetStatus], ready: Set<String>) -> [String] {
        statuses.filter { !$0.complete }.map { status in
            ready.contains(status.target)
                ? "\(status.target): \(status.reason)"
                : "\(status.target): no storage account with keys on this device has its endpoint. Add one under Settings › Services."
        }
    }
}
