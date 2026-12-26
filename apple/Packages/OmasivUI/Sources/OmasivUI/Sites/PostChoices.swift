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
    var id: String { value }

    init(value: String, title: String, detail: String = "", mark: String = "") {
        self.value = value
        self.title = title
        self.detail = detail
        self.mark = mark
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

    init(read: @escaping Read) { self.read = read }

    convenience init(client: SiteClient, site: Site) {
        self.init { source in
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

    /// What a field's stored value is shown as. One that matches nothing is shown as written, and marked once that is sure.
    func choice(_ value: String, in field: FieldDefinition) -> PostChoice {
        guard let source = Source(field), let found = found[source] else { return PostChoice(value: value, title: value) }
        return found.choices.first { $0.value == value }
            ?? PostChoice(value: value, title: value, mark: found.isPartial ? "" : "Missing")
    }
}
