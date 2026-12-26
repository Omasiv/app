import Foundation
import OmasivKit
import Observation

/// A site's media library on this device, for its page (ADR 0224).
@MainActor
@Observable
final class SiteMedia {
    let site: Site
    private let model: AppModel
    private(set) var shelf: MediaShelf?
    /// Targets that are not listed, or not whole, in words.
    private(set) var notes: [String] = []
    /// Some posts could not be read, so a file that looks unused may not be.
    private(set) var isUsageIncomplete = false
    /// Why the library could not be read. The last one read stays.
    private(set) var loadProblem: String?
    /// Why adding, deleting or a save did not work.
    var problem: String?
    /// Whether the site's clone is on this device.
    private(set) var cloned = true
    /// The name of the file being added.
    private(set) var adding: String?
    private(set) var isDeleting = false
    /// The files' pictures, kept in this device's cache.
    @ObservationIgnored private(set) lazy var pictures = makeStore()

    @ObservationIgnored private var targets: [SchemaMedia] = []
    @ObservationIgnored private var storage: [MediaS3Identity] = []
    @ObservationIgnored private var loading: Task<Void, Never>?
    @ObservationIgnored private var loadAgain = false
    @ObservationIgnored private var saving: Task<Void, Never>?

    init(model: AppModel, site: Site) {
        self.model = model
        self.site = site
    }

    private var author: (name: String, email: String) { SitePostView.author(of: site, in: model) }

    func file(_ id: String) -> MediaAsset? { shelf?.files.first { $0.id == id } }

    /// Reads the library. Asked for while it reads, it reads once more, and returns when that is done.
    func load() async {
        if let loading {
            loadAgain = true
            await loading.value
            return
        }
        let task = Task {
            repeat {
                loadAgain = false
                await read()
            } while loadAgain
            loading = nil
        }
        loading = task
        await task.value
    }

    private func read() async {
        cloned = model.client.hasClone(site)
        guard cloned else { return }
        do {
            targets = try await model.client.mediaSettings(site).media
            storage = await model.storageIdentities(for: targets)
            let page = try await model.client.mediaLibrary(site, storage: storage)
            shelf = MediaShelf(page.assets, targets: targets)
            notes = MediaShelf.notes(page.statuses, ready: Set(storage.map(\.target)))
            isUsageIncomplete = page.incomplete
            loadProblem = nil
        } catch {
            loadProblem = AppModel.describe(error)
        }
    }

    /// Adds a file to the published site and gives its id, or nil when it could not be added.
    func add(_ data: Data, name: String, to place: MediaShelf.Place) async -> String? {
        guard adding == nil, let (target, folder) = shelf?.destination(place) else { return nil }
        adding = name
        defer { adding = nil }
        do {
            let isAttachment = MediaShelf.isAttachment(name)
            // A photo in HEIC becomes a JPEG, as in a note. What the system cannot read is left to the core.
            let prepared =
                isAttachment ? data : await Task.detached { NotePictures.prepared(data) ?? data }.value
            let ref = try await model.client.addMedia(
                site, storage: storage, data: prepared, name: name, target: target.name, folder: folder,
                isAttachment: isAttachment, author: author)
            await load()
            return ref.key.isEmpty ? "repo:\(ref.path)" : "s3:\(target.name):\(ref.key)"
        } catch {
            problem = AppModel.describe(error)
            return nil
        }
    }

    enum Deletion: Equatable {
        case deleted, failed
        /// Not deleted: posts use the file, or, with nil, it is not known which do. The person is asked again.
        case refused([MediaUsage]?)
    }

    /// Deletes a file from the published site. `force` when the person has seen which posts use it.
    func delete(_ file: MediaAsset, force: Bool) async -> Deletion {
        guard !isDeleting else { return .failed }
        isDeleting = true
        defer { isDeleting = false }
        do {
            try await model.client.deleteMedia(
                site, storage: storage, path: file.path, target: file.target, key: file.key, force: force,
                author: author)
            await load()
            return .deleted
        } catch let error as OmasivError where error.code == "inUse" || error.code == "usageUnknown" {
            return .refused(error.mediaInUse)
        } catch {
            problem = AppModel.describe(error)
            return .failed
        }
    }

    /// Puts a new picture in a file's place on the published site.
    func replace(_ file: MediaAsset, with data: Data) async throws {
        try await model.client.replaceMedia(site, path: file.path, data: data, author: author)
        await pictures.forget(pictureURL(file))
        await load()
    }

    /// Adds a copy of a picture in another format, with its alt text, and drafts the posts that use the picture.
    func convert(_ file: MediaAsset, to format: PictureChange.Format) async throws -> MediaConvertResult {
        let result = try await model.client.convertMedia(site, path: file.path, to: format.ending, author: author)
        await load()
        if !file.alt.isEmpty { saveAlt("repo:\(result.ref.path)", file.alt) }
        return result
    }

    /// Saves an edited picture. A copy gets the original's alt text.
    func saveEdit(
        of file: MediaAsset, _ edit: MediaEdit, as how: SiteClient.MediaEditSave
    ) async throws -> MediaConvertResult {
        let result = try await model.client.saveMediaEdit(
            site, storage: storage, asset: file, edit: edit, as: how, author: author)
        if how == .replace { await pictures.forget(pictureURL(file)) }
        await load()
        if how != .replace, !file.alt.isEmpty {
            saveAlt(file.key.isEmpty ? "repo:\(result.ref.path)" : "s3:\(file.target):\(result.ref.key)", file.alt)
        }
        return result
    }

    /// A file's own bytes, not the picture made for the screen.
    func original(_ file: MediaAsset) async throws -> Data {
        try await bytes((path: file.path, target: file.target, key: file.key))
    }

    /// Saves a file's alt text as a draft, one save after the other, each on what the last one left.
    func saveAlt(_ id: String, _ text: String) {
        let text = text.trimmed
        let before = saving
        saving = Task {
            await before?.value
            guard let file = file(id), file.alt != text else { return }
            do {
                try await model.client.saveMediaAlt(site, file, alt: text, author: author)
            } catch {
                problem = AppModel.describe(error)
            }
            await load()
        }
    }

    // MARK: Pictures

    /// The store's name for a file's picture. A file whose size changed is another picture.
    func pictureURL(_ file: MediaAsset) -> URL { Self.pictureURL(file, site: site.id) }

    nonisolated static let scheme = "omasiv-site-media"

    nonisolated static func pictureURL(_ file: MediaAsset, site: UUID) -> URL {
        var parts = URLComponents()
        parts.scheme = scheme
        parts.host = site.uuidString
        parts.queryItems = [
            URLQueryItem(name: "path", value: file.path), URLQueryItem(name: "target", value: file.target),
            URLQueryItem(name: "key", value: file.key), URLQueryItem(name: "size", value: "\(file.size)"),
        ]
        return parts.url ?? URL(filePath: "/")
    }

    /// The file a picture's name is for.
    nonisolated static func source(_ url: URL) -> (path: String, target: String, key: String)? {
        guard url.scheme == scheme, let items = URLComponents(url: url, resolvingAgainstBaseURL: false)?.queryItems
        else { return nil }
        func value(_ name: String) -> String { items.first { $0.name == name }?.value ?? "" }
        return (value("path"), value("target"), value("key"))
    }

    private func makeStore() -> CopyPictures {
        let turns = Turns(3)
        return CopyPictures(
            folder: URL.cachesDirectory.appending(path: "omasiv-site-media", directoryHint: .isDirectory)
        ) { [weak self] request in
            guard let url = request.url, let source = Self.source(url) else { throw CopyPictures.Failure.refused }
            guard let media = self else { throw CopyPictures.Failure.refused }
            let data = try await turns.run { try await media.bytes(source) }
            let file = FileManager.default.temporaryDirectory.appending(path: UUID().uuidString)
            try data.write(to: file)
            let ok = HTTPURLResponse(url: url, statusCode: 200, httpVersion: nil, headerFields: nil) ?? URLResponse()
            return (file, ok)
        }
    }

    private func bytes(_ source: (path: String, target: String, key: String)) async throws -> Data {
        try await model.client.mediaFile(
            site, storage: storage, path: source.path, target: source.target, key: source.key)
    }
}

/// Lets a few pieces of work run at a time, in order. A grid asks for all the pictures on the screen at once, and each
/// can be a download that holds a thread.
actor Turns {
    private var free: Int
    private var waiting: [CheckedContinuation<Void, Never>] = []

    init(_ count: Int) { free = count }

    func run<T: Sendable>(_ work: @Sendable () async throws -> T) async throws -> T {
        if free > 0 { free -= 1 } else { await withCheckedContinuation { waiting.append($0) } }
        defer { if waiting.isEmpty { free += 1 } else { waiting.removeFirst().resume() } }
        // One that scrolled away while it waited gives its turn on.
        try Task.checkCancellation()
        return try await work()
    }
}
