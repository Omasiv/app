import Foundation
import UniformTypeIdentifiers

extension SharedContent {
    /// Reads what the other app shares. Safari can give the same page more than once, and what its script read is the fullest.
    public static func read(_ items: [NSExtensionItem]) async -> SharedContent {
        // Files are for a site, and are read by themselves (ADR 0262).
        let providers = items.flatMap { $0.attachments ?? [] }.filter { !$0.isFile }
        var script: [String: String] = [:]
        for provider in providers where provider.hasItemConformingToTypeIdentifier(UTType.propertyList.identifier) {
            script = await scriptResult(provider)
            if !script.isEmpty { break }
        }
        var url = script["url"].flatMap(URL.init(string:)).flatMap { isPage($0) ? $0 : nil }
        for provider in providers where url == nil && provider.canLoadObject(ofClass: URL.self) {
            url = await address(provider).flatMap { isPage($0) ? $0 : nil }
        }
        var text = script["text"] ?? ""
        for provider in providers
        where text.isEmpty && provider.hasItemConformingToTypeIdentifier(UTType.plainText.identifier) {
            text = await passage(provider)
        }
        return SharedContent(url: url, title: script["title"] ?? title(items, besides: text), text: text)
    }

    /// Some apps give the address or the passage again in place of a title.
    private static func title(_ items: [NSExtensionItem], besides text: String) -> String {
        items.flatMap { [$0.attributedTitle?.string, $0.attributedContentText?.string] }
            .compactMap { $0?.split(whereSeparator: \.isNewline).first.map(String.init) }
            .first { !$0.hasPrefix("http") && !text.contains($0) } ?? ""
    }

    private static func address(_ provider: NSItemProvider) async -> URL? {
        await withCheckedContinuation { done in
            _ = provider.loadObject(ofClass: URL.self) { url, _ in done.resume(returning: url) }
        }
    }

    /// Safari's selection cannot be loaded as a `String` object, so this takes the item in whatever form it has.
    private static func passage(_ provider: NSItemProvider) async -> String {
        await withCheckedContinuation { done in
            provider.loadItem(forTypeIdentifier: UTType.plainText.identifier) { value, _ in
                let text =
                    switch value {
                    case let text as String: text
                    case let text as NSAttributedString: text.string
                    case let data as Data: String(data: data, encoding: .utf8)
                    case let file as URL: try? String(contentsOf: file, encoding: .utf8)
                    default: nil as String?
                    }
                done.resume(returning: text ?? "")
            }
        }
    }

    private static func scriptResult(_ provider: NSItemProvider) async -> [String: String] {
        await withCheckedContinuation { done in
            provider.loadItem(forTypeIdentifier: UTType.propertyList.identifier) { value, _ in
                let all = value as? [String: Any]
                let result = all?[NSExtensionJavaScriptPreprocessingResultsKey] as? [String: Any]
                done.resume(returning: result?.compactMapValues { $0 as? String } ?? [:])
            }
        }
    }
}
