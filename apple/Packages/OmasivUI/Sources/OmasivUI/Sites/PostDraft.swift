import Foundation
import OmasivKit
import Observation

/// A field's value as the inspector edits it, and as JSON for the core.
enum PostField {
    private static let day: Date.ISO8601FormatStyle = .init(timeZone: .gmt).year().month().day()

    /// A date or date-time field's value, from either form a site writes.
    static func date(_ value: Any?) -> Date? {
        guard let text = value as? String else { return nil }
        return EntryRow.date(text)
    }

    /// A date written back as the field's type writes it: the day alone, or the whole time.
    static func dateValue(_ date: Date, type: String) -> String {
        type == "date" ? date.formatted(day) : date.formatted(.iso8601)
    }

    /// A list of words as one line, and back.
    static func words(_ value: Any?) -> String {
        ((value as? [Any]) ?? []).map { "\($0)" }.joined(separator: ", ")
    }

    static func wordsValue(_ line: String) -> [String] {
        line.split(separator: ",").map { $0.trimmingCharacters(in: .whitespaces) }.filter { !$0.isEmpty }
    }

    /// A typed number: whole numbers stay whole. Nothing typed, or not a number, removes the field.
    static func number(_ text: String) -> Any? {
        guard let value = Double(text.trimmed) else { return nil }
        return value == value.rounded() && abs(value) < 1e15 ? Int(value) as Any : value as Any
    }

    /// Keys the app writes itself, never listed to edit: the title has its own field, the body is the text.
    static let owned: Set<String> = ["title", "body", "crosspost", "atproto", "bluesky"]

    static func isWords(_ field: FieldDefinition) -> Bool {
        field.type == "list" && (field.of.isEmpty || field.of == "string")
    }

    static func isPictures(_ field: FieldDefinition) -> Bool { field.type == "list" && field.of == "image" }

    /// A field that points at a post or a data record, and a list of them (ADR 0228).
    static func isChoice(_ field: FieldDefinition) -> Bool { ["relation", "ref"].contains(field.type) }
    static func isChoices(_ field: FieldDefinition) -> Bool {
        field.type == "list" && ["relation", "ref"].contains(field.of)
    }

    /// Whether any of the fields holds pictures, also inside an object or a list of records.
    static func hasPictures(_ fields: [FieldDefinition]) -> Bool {
        fields.contains { $0.type == "image" || isPictures($0) || hasFields($0) && hasPictures($0.fields) }
    }

    /// A list of records, each with the same fields, such as a menu's links (ADR 0248).
    static func isRecords(_ field: FieldDefinition) -> Bool {
        field.type == "list" && field.of == "object" && !field.fields.isEmpty
    }

    /// Whether the field has fields of its own: an object, or a list of records.
    static func hasFields(_ field: FieldDefinition) -> Bool { isObject(field) || isRecords(field) }

    /// What a record is called in its list: its title or name, else the first text in it, else its number.
    static func recordTitle(_ record: Any?, fields: [FieldDefinition], index: Int) -> String {
        let values = record as? [String: Any] ?? [:]
        for name in ["title", "name", "label", "text"] + fields.map(\.name) {
            if let text = (values[name] as? String)?.trimmed, !text.isEmpty { return text }
        }
        return "Item \(index + 1)"
    }

    static func isObject(_ field: FieldDefinition) -> Bool { field.type == "object" && !field.fields.isEmpty }

    /// Whether the inspector edits a field of this kind.
    static func isEditable(_ field: FieldDefinition) -> Bool {
        switch field.type {
        case "string", "text", "markdown", "number", "boolean", "date", "datetime", "select", "image": return true
        default: return isWords(field) || isPictures(field) || hasFields(field) || isChoice(field) || isChoices(field)
        }
    }

    /// The fields the inspector lists at the top: not the ones the app writes itself. A data file has all of its own.
    static func listed(_ fields: [FieldDefinition], isData: Bool = false) -> [FieldDefinition] {
        isData ? fields : fields.filter { !owned.contains($0.name) }
    }

    /// The post's keys the schema does not describe, shown as they are.
    static func others(_ values: [String: Any], fields: [FieldDefinition], isData: Bool = false) -> [String] {
        let named = Set(fields.map(\.name))
        return values.keys.filter { !named.contains($0) && (isData || !owned.contains($0)) }.sorted()
    }

    /// A value as one line of text, for a field shown but not edited.
    static func text(_ value: Any?) -> String {
        switch value {
        case nil, is NSNull: return ""
        case let text as String: return text
        case let list as [Any]: return list.map { text($0) }.joined(separator: ", ")
        case let number as NSNumber: return number.stringValue
        default:
            guard let value, JSONSerialization.isValidJSONObject(value),
                let data = try? JSONSerialization.data(withJSONObject: value, options: [.sortedKeys])
            else { return "" }
            return String(decoding: data, as: UTF8.self)
        }
    }

    /// The object at a path of names; empty where there is none. In a list of records the name is the record's number.
    static func object(_ values: [String: Any], at path: [String]) -> [String: Any] {
        var current: Any? = values
        for name in path {
            if let list = current as? [Any] {
                current = Int(name).flatMap { list.indices.contains($0) ? list[$0] : nil }
            } else {
                current = (current as? [String: Any])?[name]
            }
        }
        return current as? [String: Any] ?? [:]
    }

    /// An object with a value set (nil removes it) at a path inside it, each object and list on the way copied.
    static func setting(_ object: [String: Any], path: [String], key: String, to value: Any?) -> [String: Any] {
        var next = object
        guard let head = path.first else {
            next[key] = value
            return next
        }
        let rest = Array(path.dropFirst())
        if var list = object[head] as? [Any], let number = rest.first {
            // A record that is gone, such as one removed meanwhile, takes nothing.
            guard let at = Int(number), list.indices.contains(at) else { return object }
            list[at] = setting(list[at] as? [String: Any] ?? [:], path: Array(rest.dropFirst()), key: key, to: value)
            next[head] = list
        } else {
            next[head] = setting(object[head] as? [String: Any] ?? [:], path: rest, key: key, to: value)
        }
        return next
    }
}

/// A post open for editing: its text and fields, saved to its draft a moment after each change (ADR 0179).
@MainActor @Observable
final class PostDraft {
    enum State: Equatable {
        case saved
        /// A change is waiting for the pause before it is saved.
        case unsaved
        case saving
        /// The core refused a save; nothing more is saved until the post is opened again.
        case refused(String)
    }

    let entry: Entry
    let fields: [FieldDefinition]
    /// The single file this is, not a post of a collection (ADR 0248).
    let file: SiteFile?
    /// A data file: fields only, no title of its own and no text.
    var isData: Bool { file?.isData ?? false }
    private(set) var state = State.saved
    /// The post's file; empty for a new post until its first save makes it (ADR 0184).
    private(set) var path: String
    /// A new post that is not made yet.
    var isNew: Bool { path.isEmpty }
    /// A new post can be made: it has a title to name its file, or its collection names files without one. A
    /// collection with no title field leaves the naming to the core.
    var canCreate: Bool { !needsSlug || title == nil || !Self.slug(title ?? "").isEmpty }
    /// When the last save went in, for the status line.
    private(set) var savedAt: Date?
    /// The title field's value; nil when the collection has no title field.
    var title: String? {
        didSet { if title != oldValue { schedule() } }
    }
    /// The body as the editor shows it.
    var text: String {
        didSet { if text != oldValue { schedule() } }
    }
    /// The field values, changed ones included.
    private(set) var values: [String: Any]

    private(set) var base: String
    private var savedTitle: String?
    private var savedBody: String
    private var changed: [String: Any] = [:]
    private var removed: Set<String> = []
    private var pending: Task<Void, Never>?
    private let save: (_ path: String, _ base: String, _ fieldsJSON: String, _ deleteJSON: String, _ body: String?) async throws -> Saved
    private let create: ((_ slug: String, _ fieldsJSON: String, _ body: String) async throws -> Saved)?
    private let needsSlug: Bool

    /// - Parameters:
    ///   - save: saves a change to the post's file.
    ///   - create: makes a new post's file on its first save; nil for a post that has one (ADR 0184).
    ///   - needsSlug: whether the collection names a new post's file from its slug.
    ///   - startingTitle: a new post's title before anything is typed. It alone does not make the post.
    init(
        entry: Entry, fields: [FieldDefinition], file: SiteFile? = nil, needsSlug: Bool = true,
        startingTitle: String = "",
        create: ((_ slug: String, _ fieldsJSON: String, _ body: String) async throws -> Saved)? = nil,
        save: @escaping (_ path: String, _ base: String, _ fieldsJSON: String, _ deleteJSON: String, _ body: String?) async throws -> Saved
    ) {
        self.entry = entry
        self.fields = fields
        self.file = file
        self.save = save
        self.create = create
        self.needsSlug = needsSlug
        path = entry.ref.path
        let values =
            (try? JSONSerialization.jsonObject(with: Data(entry.fieldsJSON.utf8)) as? [String: Any]) ?? [:]
        self.values = values
        let title = file?.isData != true && fields.contains { $0.name == "title" }
            ? (values["title"] as? String ?? startingTitle) : nil
        self.title = title
        text = entry.body
        savedTitle = title
        savedBody = entry.body
        base = entry.base
    }

    /// Sets a field; nil removes it from the post.
    func set(_ name: String, _ value: Any?) {
        values[name] = value
        if let value {
            changed[name] = value
            removed.remove(name)
        } else {
            changed[name] = nil
            removed.insert(name)
        }
        schedule()
    }

    /// Sets a value inside an object field, at a path of names below it.
    func set(in path: [String], _ key: String, _ value: Any?) {
        guard let top = path.first else { return set(key, value) }
        set(top, PostField.setting(values, path: path, key: key, to: value)[top])
    }

    /// What a field holds once it is emptied. A post leaves the field out; a data file keeps its key, which the site's
    /// templates may read, and the key's place in the file.
    func emptied(_ empty: Any) -> Any? { isData ? empty : nil }

    /// Why a field can't be changed here though the app knows its kind; nil when it can.
    func lock(_ name: String) -> String? {
        if entry.readOnly { return "" }
        guard let locked = entry.locked.first(where: { $0.key == name }) else { return nil }
        return locked.why == "comments"
            ? "Not editable here: a change would lose the comments in it."
            : "Not editable here: a change would rewrite the way it is laid out in the file."
    }

    /// Saves what is waiting now, as when the post is closed.
    func flush() async {
        pending?.cancel()
        await saveNow()
    }

    /// Saves what is waiting now, after a save already running: when it returns, everything typed so far is in the draft.
    func settle() async {
        // Typing goes on while a save runs, so it takes a few; more than that waits for the next save.
        for _ in 0..<5 {
            pending?.cancel()
            while isSaving || isHeld { try? await Task.sleep(for: .milliseconds(40)) }
            await saveNow()
            // Typed while that save ran. A new post with no title yet, or a refused one, has nowhere to go.
            guard hasUnsaved, !isNew else { return }
            if case .refused = state { return }
        }
    }

    /// Something typed is not in the draft yet.
    var hasUnsaved: Bool { text != savedBody || title != savedTitle || !changed.isEmpty || !removed.isEmpty }

    /// The post has changes that are not published, saved or not.
    var hasChanges: Bool { entry.source == "draft" || savedAt != nil || hasUnsaved }

    /// Saves what is typed so far, then keeps the rest back until `resume`, as while the post is published (ADR 0221).
    func hold() async {
        await settle()
        isHeld = true
        heldValues = values
    }

    /// Goes on saving. After a publish, `published` is the post as it is on the site now: what was typed since is saved
    /// on that version.
    func resume(on published: Entry?) {
        isHeld = false
        // Another version was published, so the text here is not a change to it; the page is read again.
        if let published, isData ? hasHeldValues(published) : published.body == savedBody { base = published.base }
        if hasUnsaved { schedule() }
    }

    /// The fields as they were saved when the draft was held.
    private var heldValues: [String: Any] = [:]

    private func hasHeldValues(_ entry: Entry) -> Bool {
        NSDictionary(dictionary: SitePostView.fields(entry)).isEqual(to: heldValues)
    }

    /// Saves a moment after the last change. A refused draft saves nothing more.
    private func schedule() {
        if case .refused = state { return }
        if state == .saved { state = .unsaved }
        pending?.cancel()
        pending = Task { [weak self] in
            try? await Task.sleep(for: .milliseconds(800))
            guard !Task.isCancelled else { return }
            await self?.saveNow()
        }
    }

    private var isSaving = false
    private var isHeld = false

    /// Runs a write that goes in the post's draft beside its own saves, such as adding a picture (ADR 0189): after what
    /// is waiting has been saved, with the post's path and base, taking the new base it returns. A post not yet made has
    /// no draft to write to.
    func write(_ run: (_ path: String, _ base: String) async throws -> String) async throws {
        pending?.cancel()
        while isSaving || isHeld { try await Task.sleep(for: .milliseconds(40)) }
        // A new post is made to put it in, also when nothing is typed yet.
        await saveNow(making: true)
        if case .refused(let why) = state { throw OmasivError(code: "invalid", message: why) }
        guard !isNew, !path.isEmpty else {
            throw OmasivError(code: "invalid", message: "Give the post a title first, so it is saved, then add the picture.")
        }
        isSaving = true
        defer { isSaving = false }
        let rev = try await run(path, base)
        if !rev.isEmpty {
            base = rev
            savedAt = Date()
        }
        // What was typed meanwhile, such as the picture's line, goes in with the next save.
        if text != savedBody || !changed.isEmpty { schedule() }
    }

    /// Sends what changed since the last save. Changes made while it runs wait for the next one.
    /// - Parameter making: makes a new post in which nothing is typed. Leaving the page, or a sync, does not.
    private func saveNow(making: Bool = false) async {
        if case .refused = state { return }
        if isHeld { return }
        if isSaving { return schedule() }
        if isNew {
            if making || hasUnsaved { await createNow() }
            return
        }
        var fields = changed
        if let title, title != savedTitle { fields["title"] = title }
        let newBody = text != savedBody ? text : nil
        let gone = removed.sorted()
        guard !fields.isEmpty || !gone.isEmpty || newBody != nil else {
            if state == .unsaved { state = .saved }
            return
        }
        guard let data = try? JSONSerialization.data(withJSONObject: fields, options: [.sortedKeys]),
            let json = String(data: data, encoding: .utf8)
        else { return }
        let deleteJSON =
            gone.isEmpty ? "" : String(decoding: (try? JSONSerialization.data(withJSONObject: gone)) ?? Data(), as: UTF8.self)
        changed = [:]
        removed = []
        isSaving = true
        state = .saving
        defer { isSaving = false }
        do {
            let saved = try await save(path, base, fields.isEmpty ? "" : json, deleteJSON, newBody)
            if !saved.rev.isEmpty { base = saved.rev }
            if let title = fields["title"] as? String { savedTitle = title }
            if let newBody { savedBody = newBody }
            savedAt = Date()
            state = .saved
        } catch {
            refuse(error)
        }
    }

    /// Makes a new post's file with everything typed so far, once it can be named. Until then nothing is written.
    private func createNow() async {
        guard let create, canCreate else { return }
        var fields = values
        if let title { fields["title"] = title }
        guard let data = try? JSONSerialization.data(withJSONObject: fields, options: [.sortedKeys]) else { return }
        let body = text
        let sentTitle = title
        changed = [:]
        removed = []
        isSaving = true
        state = .saving
        defer { isSaving = false }
        do {
            let saved = try await create(Self.slug(title ?? ""), String(decoding: data, as: UTF8.self), body)
            path = saved.path
            base = saved.rev
            savedTitle = sentTitle
            savedBody = body
            savedAt = Date()
            state = .saved
            // What was typed while it was made goes in with the next save.
            if title != sentTitle || text != body { schedule() }
        } catch {
            refuse(error)
        }
    }

    private func refuse(_ error: Error) {
        state = .refused(
            (error as? OmasivError)?.code == "entryConflict"
                ? "This post changed elsewhere since it was opened. Open it again to keep editing."
                : AppModel.describe(error))
    }

    /// A file name from a title, as Pressroom's `slugOf` made it: accents dropped, lowercase, every other run of
    /// characters one dash, no dashes at the ends (ADR 0184).
    static func slug(_ title: String) -> String {
        let plain = title.decomposedStringWithCompatibilityMapping.unicodeScalars
            .filter { !$0.properties.isDiacritic && $0.properties.generalCategory != .nonspacingMark }
        var out = ""
        for c in String(String.UnicodeScalarView(plain)).lowercased() {
            if c.isASCII, c.isLetter || c.isNumber || c == "_" || c == "-" {
                out.append(c)
            } else if !out.hasSuffix("-") {
                out.append("-")
            }
        }
        return out.trimmingCharacters(in: CharacterSet(charactersIn: "-"))
    }

}
