import Foundation
import OmasivKit
import Observation

/// One post or record that a field can point at (ADR 0228): what the field stores, and what is shown for it.
struct PostChoice: Identifiable, Equatable {
    let value: String
    let title: String
    var detail = ""
    /// Why pointing at it may not work once this post is live; empty when nothing is wrong.
    var mark = ""
    /// How many posts have it, for a word of a collection.
    var posts = 0
    var id: String { value }

    init(value: String, title: String, detail: String = "", mark: String = "", posts: Int = 0) {
        self.value = value
        self.title = title
        self.detail = detail
        self.mark = mark
        self.posts = posts
    }

    init(_ entry: EntrySummary, now: Date = Date(), locale: Locale = .current, timeZone: TimeZone = .current) {
        let row = EntryRow(entry, now: now, locale: locale, timeZone: timeZone)
        self.init(
            value: row.id, title: row.title, detail: row.day,
            mark: entry.pending == "delete" ? "Deleting" : entry.draftOnly ? "Draft" : "")
    }

    /// The choices whose title or stored value has the words. No words find everything.
    static func matching(_ choices: [PostChoice], _ words: String) -> [PostChoice] {
        let words = words.trimmed
        guard !words.isEmpty else { return choices }
        return choices.filter { [$0.title, $0.value].contains { $0.localizedStandardContains(words) } }
    }
}

/// What the open post's relation and data record fields can point at, read from the site (ADR 0228).
@MainActor
@Observable
final class PostChoices {
    /// Where a field's choices come from: a collection's posts, or a data file's records.
    enum Source: Hashable {
        case posts(collection: String)
        case records(file: String, key: String)
        /// The words a list or a short text field has over a collection (ADR 0249, 0257). They are offered, and any other word can be typed.
        case words(collection: String, field: String)

        init?(_ field: FieldDefinition) {
            switch field.type == "list" ? field.of : field.type {
            case "relation": self = .posts(collection: field.to)
            case "ref": self = .records(file: field.file, key: field.key)
            default: return nil
            }
        }
    }

    struct Found: Equatable {
        var choices: [PostChoice]
        /// There are more than the site lists at once, so one that is not here may still exist.
        var isPartial = false
    }

    typealias Read = (Source) async throws -> Found

    private(set) var found: [Source: Found] = [:]
    private(set) var problems: [Source: String] = [:]
    private let read: Read
    /// The post's own collection; empty for a single file, which has none.
    private let collection: String

    init(collection: String = "", read: @escaping Read) {
        self.collection = collection
        self.read = read
    }

    convenience init(client: SiteClient, site: Site, collection: String = "") {
        self.init(collection: collection) { source in
            switch source {
            case .posts(let collection):
                let list = try await client.entries(site, collection: collection)
                return Found(choices: list.entries.map { PostChoice($0) }, isPartial: list.truncated)
            case .records(let file, let key):
                let records = try await client.dataRecords(site, file: file, key: key)
                return Found(
                    choices: records.map {
                        PostChoice(value: $0.value, title: $0.label, detail: $0.label == $0.value ? "" : $0.value)
                    })
            case .words(let collection, let field):
                return Found(choices: Self.words(try await client.terms(site, collection: collection, field: field)))
            }
        }
    }

    /// Reads the choices of every field that has them, also inside an object or a list of records.
    func load(for fields: [FieldDefinition]) async {
        for source in Self.sources(fields) { await load(source) }
    }

    func load(_ source: Source) async {
        do {
            found[source] = try await read(source)
            problems[source] = nil
        } catch is CancellationError {
        } catch {
            problems[source] = AppModel.describe(error)
        }
    }

    static func sources(_ fields: [FieldDefinition]) -> Set<Source> {
        fields.reduce(into: []) { all, field in
            if let source = Source(field) { all.insert(source) }
            if PostField.hasFields(field) { all.formUnion(sources(field.fields)) }
        }
    }

    // MARK: Words the collection uses

    /// Where a list of words finds what to offer. The core reads a collection's own fields, not those inside an object.
    func words(of field: FieldDefinition, at path: [String]) -> Source? {
        guard path.isEmpty, !collection.isEmpty, PostField.isWords(field) else { return nil }
        return .words(collection: collection, field: field.name)
    }

    /// Where a short text field, such as a category, finds what other posts have in it (ADR 0257).
    func shared(of field: FieldDefinition, at path: [String]) -> Source? {
        guard path.isEmpty, !collection.isEmpty, field.type == "string" else { return nil }
        return .words(collection: collection, field: field.name)
    }

    /// The values to offer for a short text: those that two or more posts have, whatever their capitals, in the most used
    /// spelling. One that a single post has is a title, not a shared value. What is typed narrows them, until it is one of them.
    static func offered(_ used: [PostChoice], typing text: String) -> [PostChoice] {
        let text = text.trimmed
        let groups = Dictionary(grouping: used) { $0.value.lowercased() }
        var seen: Set<String> = []
        let shared = used.filter { choice in
            let key = choice.value.lowercased()
            return seen.insert(key).inserted && (groups[key] ?? []).reduce(0) { $0 + $1.posts } > 1
        }
        guard !shared.contains(where: { $0.value == text }) else { return shared.filter { $0.value != text } }
        return PostChoice.matching(shared, text)
    }

    /// The words most posts have come first; those with as many stay in the list's order, by name.
    static func words(_ list: TermList) -> [PostChoice] {
        list.terms.enumerated()
            .sorted { ($1.element.paths.count, $0.offset) < ($0.element.paths.count, $1.offset) }
            .map {
                PostChoice(
                    value: $1.value, title: $1.value, mark: TermChange.posts($1.paths.count), posts: $1.paths.count)
            }
    }

    /// The words to offer for what is being typed: those the post does not have, that match what is after the last comma.
    static func offered(_ used: [PostChoice], having words: [String], typing line: String) -> [PostChoice] {
        var parts = line.components(separatedBy: ",")
        let typing = parts.removeLast()
        let taken = Set((words + parts).map { $0.trimmed.lowercased() })
        return PostChoice.matching(used.filter { !taken.contains($0.value.lowercased()) }, typing)
    }

    /// The post's words with the typed ones added, each once. A word the collection has in other capitals takes that
    /// spelling, so "git" does not become a second tag beside "Git".
    static func adding(_ line: String, to words: [String], used: [PostChoice]) -> [String] {
        PostField.wordsValue(line).reduce(into: words) { all, typed in
            let word =
                used.contains { $0.value == typed }
                ? typed : used.first { $0.value.lowercased() == typed.lowercased() }?.value ?? typed
            if !all.contains(word) { all.append(word) }
        }
    }

    /// What is typed with its last part, which was being typed, completed.
    static func completing(_ line: String, with word: String) -> String {
        (line.components(separatedBy: ",").dropLast() + [word]).joined(separator: ",")
    }

    /// What a field's stored value is shown as. One that matches nothing is shown as written, and marked once that is sure.
    func choice(_ value: String, in field: FieldDefinition) -> PostChoice {
        guard let source = Source(field), let found = found[source] else { return PostChoice(value: value, title: value) }
        return found.choices.first { $0.value == value }
            ?? PostChoice(value: value, title: value, mark: found.isPartial ? "" : "Missing")
    }
}
