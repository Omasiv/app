import Foundation

/// The folder where the share extension leaves what other apps share, one file each, so that neither has to wait for the other
/// (ADR 0139).
public struct ShareInbox: Sendable {
    let folder: URL

    public init(folder: URL) { self.folder = folder }

    /// The inbox in the folder that the app and its extension share. Nil when this build has no such folder.
    public static func shared(_ bundle: Bundle = .main) -> ShareInbox? {
        group(bundle).map { ShareInbox(folder: $0.appendingPathComponent("link-inbox", isDirectory: true)) }
    }

    /// The App Group's folder.
    static func group(_ bundle: Bundle) -> URL? {
        guard let group = bundle.object(forInfoDictionaryKey: "OmasivAppGroup") as? String, !group.isEmpty else {
            return nil
        }
        return FileManager.default.containerURL(forSecurityApplicationGroupIdentifier: group)
    }

    private func file(_ id: UUID) -> URL { folder.appendingPathComponent(id.uuidString + ".json") }

    public func add(_ item: SharedItem) throws {
        try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
        // In one step, so that the app never reads half a file.
        try JSONEncoder().encode(item).write(to: file(item.id), options: .atomic)
    }

    /// The items that wait, oldest first. A file that cannot be read is left where it is.
    public func all() -> [SharedItem] {
        let files = (try? FileManager.default.contentsOfDirectory(at: folder, includingPropertiesForKeys: nil)) ?? []
        return files.filter { $0.pathExtension == "json" }
            .compactMap { try? JSONDecoder().decode(SharedItem.self, from: Data(contentsOf: $0)) }
            .sorted { ($0.shared, $0.id.uuidString) < ($1.shared, $1.id.uuidString) }
    }

    /// One that is gone already is no failure.
    public func remove(_ id: UUID) throws {
        do {
            try FileManager.default.removeItem(at: file(id))
        } catch let error as CocoaError where error.code == .fileNoSuchFile {}
    }
}
