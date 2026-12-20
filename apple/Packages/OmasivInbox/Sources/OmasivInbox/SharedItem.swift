import Foundation

/// Something from another app that is not in the Library yet.
public struct SharedItem: Codable, Equatable, Identifiable, Sendable {
    /// What it becomes in the Library (ADR 0140).
    public enum Kind: String, Codable, CaseIterable, Sendable {
        case quote, note, scratchpad, link

        /// Whether the page is read when it is saved.
        public var readsPage: Bool { self == .link || self == .quote }
    }

    public let id: UUID
    public let kind: Kind
    /// The page's address. Empty for text that came without one.
    public let url: String
    /// What the other app calls the page. Empty when it did not say.
    public let title: String
    /// The passage. Empty for a link.
    public let text: String
    /// The user's own words.
    public let note: String
    public let shared: Date

    /// - Returns: nil when something that this kind needs is missing.
    public init?(
        _ kind: Kind, of content: SharedContent, note: String = "", id: UUID = UUID(), shared: Date = Date()
    ) {
        guard content.choices.contains(kind) else { return nil }
        self.id = id
        self.kind = kind
        url = content.url?.absoluteString ?? ""
        title = content.title
        text = kind == .link ? "" : content.text
        self.note = note.trimmingCharacters(in: .whitespacesAndNewlines)
        self.shared = shared
    }

    public init(from decoder: any Decoder) throws {
        let values = try decoder.container(keyedBy: CodingKeys.self)
        id = try values.decode(UUID.self, forKey: .id)
        // The first version of the extension wrote only links, without these two.
        kind = try values.decodeIfPresent(Kind.self, forKey: .kind) ?? .link
        text = try values.decodeIfPresent(String.self, forKey: .text) ?? ""
        url = try values.decode(String.self, forKey: .url)
        title = try values.decode(String.self, forKey: .title)
        note = try values.decode(String.self, forKey: .note)
        shared = try values.decode(Date.self, forKey: .shared)
    }
}

/// What another app shares: a page, a passage, or both.
public struct SharedContent: Equatable, Sendable {
    /// Only ever the address of a web page.
    public let url: URL?
    public let title: String
    public let text: String

    public init(url: URL? = nil, title: String = "", text: String = "") {
        self.url = url.flatMap { Self.isPage($0) ? $0 : nil }
        let text = text.trimmingCharacters(in: .whitespacesAndNewlines)
        // Some apps give the address again as text.
        self.text = text == self.url?.absoluteString ? "" : text
        self.title = title.trimmingCharacters(in: .whitespacesAndNewlines)
    }

    public static func isPage(_ url: URL) -> Bool {
        ["http", "https"].contains(url.scheme?.lowercased()) && url.host()?.isEmpty == false
    }

    /// What it can become, in the order the user sees.
    public var choices: [SharedItem.Kind] {
        switch (url != nil, !text.isEmpty) {
        case (true, true): [.quote, .note, .scratchpad, .link]
        case (true, false): [.link]
        case (false, true): [.note, .scratchpad]
        case (false, false): []
        }
    }

    /// The choice that the user starts with.
    public var start: SharedItem.Kind? { url == nil && !text.isEmpty ? .scratchpad : choices.first }
}
