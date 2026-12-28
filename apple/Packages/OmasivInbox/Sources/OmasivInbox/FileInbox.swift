import Foundation

/// A site that files can be shared to.
public struct SharedSite: Codable, Equatable, Identifiable, Sendable {
    public let id: UUID
    public let name: String

    public init(id: UUID, name: String) {
        self.id = id
        self.name = name
    }
}

/// Files from another app that are not on their site yet (ADR 0262).
public struct SharedFiles: Codable, Equatable, Identifiable, Sendable {
    public let id: UUID
    public let site: SharedSite
    public let shared: Date
    /// The names of the files that wait.
    public internal(set) var files: [String]
    /// Why the last try did not work.
    public internal(set) var problem: String?
}

/// A file that a site can't take.
public struct LeftOutFile: Equatable, Sendable {
    public enum Reason: Sendable { case kind, size, unreadable, tooMany }
    public let name: String
    public let reason: Reason
}

/// What was shared, copied and not given to a site yet.
public struct StagedFiles: Equatable, Sendable {
    let id: UUID
    public internal(set) var files: [String] = []
    public internal(set) var leftOut: [LeftOutFile] = []
}

/// The folder where the share extension leaves files for a site, one folder for each share (ADR 0262).
public struct FileInbox: Sendable {
    let folder: URL

    /// What the core takes at most (ADR 0055).
    public static let mostBytes = 20 << 20
    public static let mostFiles = 20

    public init(folder: URL) { self.folder = folder }

    /// The inbox in the folder that the app and its extensions share. Nil when this build has no such folder.
    public static func shared(_ bundle: Bundle = .main) -> FileInbox? {
        ShareInbox.group(bundle).map { FileInbox(folder: $0.appendingPathComponent("file-inbox", isDirectory: true)) }
    }

    // MARK: The sites

    private var siteList: URL { folder.appendingPathComponent("sites.json") }

    /// The sites that the app last offered.
    public func sites() -> [SharedSite] {
        (try? JSONDecoder().decode([SharedSite].self, from: Data(contentsOf: siteList))) ?? []
    }

    public func offer(_ sites: [SharedSite]) throws {
        guard sites != self.sites() else { return }
        try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
        try JSONEncoder().encode(sites).write(to: siteList, options: .atomic)
    }

    // MARK: What waits

    private func place(_ id: UUID) -> URL { folder.appendingPathComponent(id.uuidString, isDirectory: true) }
    func staging(_ id: UUID) -> URL { folder.appendingPathComponent("staging-\(id.uuidString)", isDirectory: true) }

    /// The shares that wait, oldest first. One that cannot be read is left where it is.
    public func all() -> [SharedFiles] {
        contents().filter { UUID(uuidString: $0.lastPathComponent) != nil }
            .compactMap { try? JSONDecoder().decode(SharedFiles.self, from: Data(contentsOf: Self.item(in: $0))) }
            .sorted { ($0.shared, $0.id.uuidString) < ($1.shared, $1.id.uuidString) }
    }

    private func contents() -> [URL] {
        (try? FileManager.default.contentsOfDirectory(at: folder, includingPropertiesForKeys: [.creationDateKey])) ?? []
    }

    private static func item(in place: URL) -> URL { place.appendingPathComponent("item.json") }
    static func files(in place: URL) -> URL { place.appendingPathComponent("files", isDirectory: true) }

    public func data(_ name: String, of share: SharedFiles) throws -> Data {
        try Data(contentsOf: Self.files(in: place(share.id)).appendingPathComponent(name))
    }

    /// Gives the files to a site. The folder is moved into place last, so that the app never reads half a share.
    public func add(_ staged: StagedFiles, to site: SharedSite, now: Date = Date()) throws {
        let share = SharedFiles(id: staged.id, site: site, shared: now, files: staged.files)
        try write(share, in: staging(staged.id))
        try FileManager.default.moveItem(at: staging(staged.id), to: place(staged.id))
    }

    private func write(_ share: SharedFiles, in place: URL) throws {
        try JSONEncoder().encode(share).write(to: Self.item(in: place), options: .atomic)
    }

    /// Takes a file out once it is on the site, and the share with its last one.
    public func remove(_ name: String, of id: UUID) throws {
        guard var share = all().first(where: { $0.id == id }) else { return }
        share.files.removeAll { $0 == name }
        guard !share.files.isEmpty else { return try remove(id) }
        // First from the list: a file that is not listed is never sent again.
        try write(share, in: place(id))
        try? FileManager.default.removeItem(at: Self.files(in: place(id)).appendingPathComponent(name))
    }

    public func setProblem(_ problem: String?, of id: UUID) throws {
        guard var share = all().first(where: { $0.id == id }), share.problem != problem else { return }
        share.problem = problem
        try write(share, in: place(id))
    }

    /// One that is gone already is no failure.
    public func remove(_ id: UUID) throws { try remove(place(id)) }
    public func discard(_ staged: StagedFiles) { try? remove(staging(staged.id)) }

    private func remove(_ url: URL) throws {
        do {
            try FileManager.default.removeItem(at: url)
        } catch let error as CocoaError where error.code == .fileNoSuchFile {}
    }

    /// Deletes what a sheet left that was closed without an answer. One that may still be open is less than a day old.
    public func removeLeftovers(now: Date = Date()) {
        for url in contents() where url.lastPathComponent.hasPrefix("staging-") {
            let made = (try? url.resourceValues(forKeys: [.creationDateKey]))?.creationDate ?? now
            if now.timeIntervalSince(made) > 24 * 3600 { try? remove(url) }
        }
    }
}
