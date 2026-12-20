import Foundation

/// A link from another app that is not in the Library yet.
public struct SharedLink: Codable, Equatable, Identifiable, Sendable {
    public let id: UUID
    public let url: String
    /// What the other app calls the page. Empty when it did not say.
    public let title: String
    public let note: String
    public let shared: Date

    /// - Returns: nil for anything but a web page, since nothing else can be saved.
    public init?(url: URL, title: String = "", note: String = "", id: UUID = UUID(), shared: Date = Date()) {
        guard ["http", "https"].contains(url.scheme?.lowercased()), url.host()?.isEmpty == false else { return nil }
        self.id = id
        self.url = url.absoluteString
        self.title = title.trimmingCharacters(in: .whitespacesAndNewlines)
        self.note = note.trimmingCharacters(in: .whitespacesAndNewlines)
        self.shared = shared
    }
}

/// The folder where the share extension leaves links for the app, one file each, so that neither has to wait for the other
/// (ADR 0139).
public struct LinkInbox: Sendable {
    let folder: URL

    public init(folder: URL) { self.folder = folder }

    /// The inbox in the folder that the app and its extension share. Nil when this build has no such folder.
    public static func shared(_ bundle: Bundle = .main) -> LinkInbox? {
        guard let group = bundle.object(forInfoDictionaryKey: "OmasivAppGroup") as? String, !group.isEmpty,
            let container = FileManager.default.containerURL(forSecurityApplicationGroupIdentifier: group)
        else { return nil }
        return LinkInbox(folder: container.appendingPathComponent("link-inbox", isDirectory: true))
    }

    private func file(_ id: UUID) -> URL { folder.appendingPathComponent(id.uuidString + ".json") }

    public func add(_ link: SharedLink) throws {
        try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
        // In one step, so that the app never reads half a file.
        try JSONEncoder().encode(link).write(to: file(link.id), options: .atomic)
    }

    /// The links that wait, oldest first. A file that cannot be read is left where it is.
    public func all() -> [SharedLink] {
        let files = (try? FileManager.default.contentsOfDirectory(at: folder, includingPropertiesForKeys: nil)) ?? []
        return files.filter { $0.pathExtension == "json" }
            .compactMap { try? JSONDecoder().decode(SharedLink.self, from: Data(contentsOf: $0)) }
            .sorted { ($0.shared, $0.id.uuidString) < ($1.shared, $1.id.uuidString) }
    }

    /// One that is gone already is no failure.
    public func remove(_ id: UUID) throws {
        do {
            try FileManager.default.removeItem(at: file(id))
        } catch let error as CocoaError where error.code == .fileNoSuchFile {}
    }
}
