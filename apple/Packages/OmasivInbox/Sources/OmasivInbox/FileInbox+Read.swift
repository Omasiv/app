import Foundation
import UniformTypeIdentifiers

extension NSItemProvider {
    private static let kinds: [UTType] = [.image, .pdf, .commaSeparatedText, .zip]

    /// Whether it is a file, and not a link or text.
    var isFile: Bool { (Self.kinds + [.fileURL]).contains { hasItemConformingToTypeIdentifier($0.identifier) } }

    /// The type to read the file as. Nil when only its address is given, or when it is something else.
    fileprivate var fileType: String? {
        let types = registeredTypeIdentifiers.compactMap { UTType($0) }
        return (Self.kinds + [.plainText]).lazy.compactMap { kind in types.first { $0.conforms(to: kind) } }.first?
            .identifier
    }
}

extension FileInbox {
    /// Whether there are files in what is shared.
    public static func hasFiles(_ items: [NSExtensionItem]) -> Bool {
        items.contains { $0.attachments?.contains(where: \.isFile) == true }
    }

    /// Copies the files, one after another because an extension has little memory. What a site can't take is left out.
    public func stage(_ items: [NSExtensionItem]) async throws -> StagedFiles {
        var staged = StagedFiles(id: UUID())
        let target = Self.files(in: staging(staged.id))
        try FileManager.default.createDirectory(at: target, withIntermediateDirectories: true)
        for provider in items.flatMap({ $0.attachments ?? [] }) where provider.isFile {
            guard staged.files.count < Self.mostFiles else {
                staged.leftOut.append(LeftOutFile(name: provider.suggestedName ?? "A file", reason: .tooMany))
                continue
            }
            switch await Self.copy(provider, to: target) {
            case .success(let name): staged.files.append(name)
            case .failure(let refusal): staged.leftOut.append(refusal.file)
            }
        }
        return staged
    }

    private struct Refusal: Error { let file: LeftOutFile }

    private static func copy(_ provider: NSItemProvider, to folder: URL) async -> Result<String, Refusal> {
        let name = provider.suggestedName ?? "A file"
        guard let type = provider.fileType else {
            guard let url = await address(provider) else {
                return .failure(Refusal(file: LeftOutFile(name: name, reason: .unreadable)))
            }
            let isOpened = url.startAccessingSecurityScopedResource()
            defer { if isOpened { url.stopAccessingSecurityScopedResource() } }
            return copy(url, to: folder)
        }
        let copied: Result<String, Refusal>? = await withCheckedContinuation { done in
            // The system's file is there only until this returns.
            _ = provider.loadFileRepresentation(forTypeIdentifier: type) { url, _ in
                done.resume(returning: url.map { copy($0, to: folder) })
            }
        }
        return copied ?? .failure(Refusal(file: LeftOutFile(name: name, reason: .unreadable)))
    }

    private static func address(_ provider: NSItemProvider) async -> URL? {
        await withCheckedContinuation { done in
            _ = provider.loadObject(ofClass: URL.self) { url, _ in done.resume(returning: url) }
        }
    }

    private static func copy(_ url: URL, to folder: URL) -> Result<String, Refusal> {
        let name = url.lastPathComponent
        let size = (try? url.resourceValues(forKeys: [.fileSizeKey]))?.fileSize
        if let reason = refusal(name, size: size) {
            return .failure(Refusal(file: LeftOutFile(name: name, reason: reason)))
        }
        let free = freeName(name, in: folder)
        do {
            try FileManager.default.copyItem(at: url, to: folder.appendingPathComponent(free))
            return .success(free)
        } catch {
            return .failure(Refusal(file: LeftOutFile(name: name, reason: .unreadable)))
        }
    }

    /// Why a site can't take a file. Nil when it can.
    static func refusal(_ name: String, size: Int?) -> LeftOutFile.Reason? {
        let ending = (name as NSString).pathExtension.lowercased()
        guard
            ["pdf", "txt", "csv", "zip"].contains(ending)
                || UTType(filenameExtension: ending)?.conforms(to: .image) == true
        else { return .kind }
        guard let size else { return .unreadable }
        return size > mostBytes ? .size : nil
    }

    /// "photo.jpg", then "photo 2.jpg", so that two photos with one name both arrive.
    static func freeName(_ name: String, in folder: URL) -> String {
        let (bare, ending) = ((name as NSString).deletingPathExtension, (name as NSString).pathExtension)
        var free = name
        var number = 2
        while FileManager.default.fileExists(atPath: folder.appendingPathComponent(free).path) {
            free = "\(bare) \(number).\(ending)"
            number += 1
        }
        return free
    }
}

extension StagedFiles {
    /// "photo.jpg", or "3 files".
    public var summary: String { files.count == 1 ? files[0] : "\(files.count) files" }

    /// What is left out and why, one line for each reason.
    public var notes: [String] {
        func names(_ reason: LeftOutFile.Reason) -> String? {
            let names = leftOut.filter { $0.reason == reason }.map(\.name)
            guard !names.isEmpty else { return nil }
            return names.count > 3
                ? "\(names.prefix(3).joined(separator: ", ")) and \(names.count - 3) more"
                : names.joined(separator: ", ")
        }
        return [
            names(.kind).map { "Left out: \($0). A site takes pictures, PDF, TXT, CSV and ZIP files." },
            names(.size).map { "Left out: \($0). A file can have 20 MB at most." },
            names(.unreadable).map { "Left out: \($0). The other app didn't hand it over." },
            names(.tooMany).map { "Left out: \($0). \(FileInbox.mostFiles) files can be shared at a time." },
        ].compactMap { $0 }
    }
}
