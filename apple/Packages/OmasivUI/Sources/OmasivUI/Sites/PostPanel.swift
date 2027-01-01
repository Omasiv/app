import Foundation
import OmasivEditor
import OmasivKit
import Observation

/// What an open post shares with its sidebar on the Mac and the iPad (ADR 0185), or its sheet on the phone (ADR 0205): its draft, its editor,
/// and its links and field problems, read again after each save.
@MainActor @Observable
final class PostPanel {
    enum View: String, CaseIterable, Identifiable {
        case outline = "Outline"
        case checklist = "Checklist"
        case links = "Links"
        /// Only for a post that is on a map, or starts from an idea on one (ADR 0251).
        case map = "Map"
        case posted = "Posted"
        /// In the phone's sheet only (ADR 0215); the Mac and the iPad have the inspector.
        case fields = "Fields"
        /// On the Mac and the iPad (ADR 0281); the phone has the system's, by the keyboard.
        case find = "Find"
        var id: Self { self }

        var symbol: String {
            switch self {
            case .outline: "list.bullet.indent"
            case .checklist: "checklist"
            case .links: "link"
            case .map: LibrarySection.maps.symbol
            case .posted: "paperplane"
            case .fields: "slider.horizontal.3"
            case .find: "text.magnifyingglass"
            }
        }
    }

    let site: Site
    let editor: MarkdownEditorController
    var draft: PostDraft?
    /// The site's media, for the draft's picture fields.
    var pictures: PostMedia?
    /// What the draft's fields can point at.
    var choices: PostChoices?
    /// The post when it is read-only, or waiting on a delete: shown, not edited.
    var entry: Entry?
    var view = View.outline
    /// The maps the post is on, with what it is connected to there.
    var maps: [PostMap] = [] {
        didSet { if view == .map, maps.isEmpty { view = .outline } }
    }
    /// Reads what an item on a map shows.
    var model: AppModel?
    private(set) var links: EntryLinks?
    private(set) var issues: [ValidationIssue]?
    /// Leaves the preview, so that a line of the text can be shown.
    var showText: () -> Void = {}
    func reveal(line: Int) {
        showText()
        editor.reveal(line: line)
    }
    /// Opens the fields, for a checklist item about the fields.
    var showFields: () -> Void = {}
    /// Opens a post that links to this one.
    var openPost: (String) -> Void = { _ in }
    /// Opens the sheet that posts the published entry to one destination (ADR 0200).
    var postTo: (CrossPostPreview) -> Void = { _ in }
    /// Skips, allows or unlinks the published entry for one destination, then reads the posts again (ADR 0204).
    var mark: (CrossPostPreview, SiteClient.CrossPostChange) async throws -> Void = { _, _ in }
    /// The destination a mark is being written for.
    private(set) var marking: String?
    /// Why the last mark failed.
    private(set) var markProblem: String?
    /// The client the last refresh read with, for reading the posts again after a mark.
    private var client: SiteClient?
    /// Where the post goes: each destination its collection posts to, and the post it has there (ADR 0200). Empty when
    /// the collection posts nowhere; nil until read.
    private(set) var crossPosts: [CrossPostPreview]?
    /// What people answered to the post on Bluesky and the fediverse (ADR 0254). Nil while it is on neither.
    private(set) var conversation: ConversationModel?
    /// Opens the post in My Posts, with one network's replies (ADR 0255).
    var openConversation: (CrossPostDestination) -> Void = { _ in }
    /// The post is not on the site yet, so it can be posted nowhere.
    private(set) var unpublished = false
    /// How the published post stands with the site's Standard.site publication (ADR 0207); nil until read, or when
    /// the post is not published.
    private(set) var standardSite: StandardSiteEntry?
    /// Includes the post, leaves it out, or writes its waiting record again.
    var chooseStandardSite: (SiteClient.StandardSiteChange) async throws -> Void = { _ in }
    /// Why the post's Standard.site record is waiting, after a publish; nil when it isn't.
    var recordWaiting: () -> String? = { nil }
    /// marking's value while a Standard.site change is written.
    static let standardSiteMark = "standardsite"

    /// The views the switch offers: Posted only when the collection posts somewhere, Fields only in the phone's sheet, for a
    /// post that can be edited and has any, and Find only beside a text that can be edited.
    func views(inSheet: Bool = false) -> [View] {
        // The checklist, the links and the posts are read for a collection's posts.
        var views: [View] = isFile ? [.outline] : [.outline, .checklist, .links]
        if !maps.isEmpty { views.append(.map) }
        if crossPosts?.isEmpty == false || standardSite?.on == true { views.append(.posted) }
        if inSheet, draft?.fields.isEmpty == false { views.append(.fields) }
        if !inSheet, draft != nil { views.append(.find) }
        return views
    }

    /// A single file of the site, which has no collection (ADR 0248).
    private var isFile: Bool { draft?.file != nil || entry?.ref.collection == "" }

    /// The post has changes that are not published: posts send the published version, so these wait.
    var hasChanges: Bool {
        if entry?.pending == "delete" { return true }
        guard let draft else { return false }
        return draft.isNew || draft.entry.source == "draft" || draft.savedAt != nil
    }

    init(site: Site, editor: MarkdownEditorController) {
        self.site = site
        self.editor = editor
    }

    var path: String { draft?.path ?? entry?.ref.path ?? "" }
    var text: String { draft?.text ?? entry?.body ?? "" }
    var title: String {
        let t = (draft?.title ?? entry.map(SitePostView.title) ?? "").trimmed
        return t.isEmpty ? "Untitled" : t
    }

    /// Reads the post's links and field problems again. A new post has none until it is made.
    func refresh(client: SiteClient) async {
        self.client = client
        guard !path.isEmpty, !isFile else {
            links = nil
            issues = nil
            return
        }
        links = try? await client.entryLinks(site, path: path)
        await readCrossPosts(client: client)
        if let draft {
            let json =
                (try? JSONSerialization.data(
                    withJSONObject: Self.checked(draft.values, text: draft.text, fields: draft.fields), options: [.sortedKeys]))
                .map { String(decoding: $0, as: UTF8.self) } ?? ""
            issues = try? await client.validateEntry(
                site, collection: draft.entry.ref.collection, path: path, fieldsJSON: json)
        }
    }

    /// Reads where the post goes. A post not on the site yet is read from its draft, to know whether Posted shows.
    /// Runs a mark for one card, then reads the posts again.
    func run(_ change: SiteClient.CrossPostChange, for preview: CrossPostPreview) async {
        marking = preview.dest
        markProblem = nil
        defer { marking = nil }
        do {
            try await mark(preview, change)
            if let client { await readCrossPosts(client: client) }
        } catch {
            markProblem = AppModel.describe(error)
        }
    }

    /// Runs a Standard.site change for the post, then reads its state again.
    func choose(_ change: SiteClient.StandardSiteChange) async {
        marking = Self.standardSiteMark
        markProblem = nil
        defer { marking = nil }
        do {
            try await chooseStandardSite(change)
            if let client { await readCrossPosts(client: client) }
        } catch {
            markProblem = AppModel.describe(error)
        }
    }

    /// The post's place in the Outbox for one destination.
    func job(_ dest: String) -> OutboxJob? { model?.outbox.job(site: site.id, path: path, dest: dest) }

    /// Reads again where the post is, after the Outbox saved a link.
    func readPosted() async {
        if let client { await readCrossPosts(client: client) }
    }

    private func readCrossPosts(client: SiteClient) async {
        guard let collection = draft?.entry.ref.collection ?? entry?.ref.collection else { return }
        do {
            crossPosts = try await client.crossPostPreviews(site, draft: "", collection: collection, path: path)
            unpublished = false
        } catch let error as OmasivError where error.code == "notFound" {
            unpublished = true
            let name = try? await client.drafts(site).first { $0.touched.contains(path) }?.name
            crossPosts = (try? await client.crossPostPreviews(
                site, draft: name ?? "", collection: collection, path: path)) ?? []
        } catch {
            crossPosts = []
        }
        standardSite = unpublished ? nil : try? await client.standardSiteEntry(site, collection: collection, path: path)
        if view == .posted, !views().contains(.posted) { view = .outline }
        await findConversation(client: client)
    }

    /// Finds the post's places on Bluesky and the fediverse. It is read when the Posted view shows it, not here.
    private func findConversation(client: SiteClient) async {
        let previews = unpublished ? [] : crossPosts ?? []
        let places = await client.conversationPlaces(site, previews: previews)
        guard let model, places != conversation?.places ?? [] else { return }
        conversation = places.isEmpty ? nil : ConversationModel(app: model, places: places)
    }

    /// Where the post can be answered. fediverse is the account the site posts with there; Bluesky's is in the address.
    nonisolated static func places(_ previews: [CrossPostPreview], fediverse: String) -> [ConversationPlace] {
        previews.compactMap { p in
            guard !p.postId.isEmpty, let dest = CrossPostDestination(rawValue: p.dest) else { return nil }
            switch dest {
            case .bluesky:
                let account = p.postId.split(separator: "/").dropFirst().first.map(String.init) ?? ""
                return ConversationPlace(dest: dest, id: p.postId, url: p.posted, identity: account)
            case .fediverse:
                return ConversationPlace(
                    dest: dest, id: p.postId, url: p.posted, identity: fediverse, elsewhere: p.postElsewhere)
            case .micropub, .devto: return nil
            }
        }
    }

    /// The values the check reads: a Markdown field named body is the post's text, as the core saves it, so the text
    /// stands in for it rather than an empty field.
    nonisolated static func checked(_ values: [String: Any], text: String, fields: [FieldDefinition]) -> [String: Any] {
        guard fields.contains(where: { $0.name == "body" && $0.type == "markdown" }) else { return values }
        var out = values
        out["body"] = text
        return out
    }

    var checklist: [PostChecklist.Item] {
        PostChecklist.items(issues: issues, links: links, saved: draft.map { $0.state == .saved } ?? true)
    }
}

/// A heading of a post, for its outline.
struct PostHeading: Identifiable, Equatable {
    let level: Int
    let title: String
    /// Its line in the text, counted from 1.
    let line: Int
    var id: Int { line }
}

enum PostOutline {
    /// The text's `#` headings, outside code fences, in order.
    static func headings(_ text: String) -> [PostHeading] {
        var out: [PostHeading] = []
        var fence: String?
        for (i, raw) in text.components(separatedBy: "\n").enumerated() {
            let line = raw.trimmingCharacters(in: .whitespaces)
            if line.hasPrefix("```") || line.hasPrefix("~~~") {
                let mark = String(line.prefix(3))
                fence = fence == nil ? mark : (fence == mark ? nil : fence)
                continue
            }
            guard fence == nil, raw.hasPrefix("#") else { continue }
            let level = raw.prefix { $0 == "#" }.count
            let rest = raw.dropFirst(level)
            guard (1...6).contains(level), rest.first == " " else { continue }
            let title = rest.trimmingCharacters(in: .whitespaces).trimmingCharacters(in: CharacterSet(charactersIn: "#"))
                .trimmingCharacters(in: .whitespaces)
            if !title.isEmpty { out.append(PostHeading(level: level, title: title, line: i + 1)) }
        }
        return out
    }

    /// The heading the cursor is under: the last one at or above its line.
    static func current(_ headings: [PostHeading], line: Int) -> PostHeading? {
        headings.last { $0.line <= line }
    }

    /// Words and reading time, as Pressroom counted them: runs of non-space, 200 a minute, at least one minute.
    static func stats(_ text: String) -> String {
        let words = text.split(whereSeparator: \.isWhitespace).count
        let minutes = max(1, Int((Double(words) / 200).rounded(.up)))
        return "\(words.formatted()) \(words == 1 ? "word" : "words") · \(minutes) min read"
    }
}

/// What to check before publishing, as Pressroom's checklist had it (ADR 0185).
enum PostChecklist {
    enum Fix: Equatable {
        case fields
        case links
    }

    struct Item: Identifiable, Equatable {
        let title: String
        /// Nil while it is being read.
        let passed: Bool?
        let detail: String
        let fix: Fix?
        var id: String { title }
    }

    static func items(issues: [ValidationIssue]?, links: EntryLinks?, saved: Bool) -> [Item] {
        let broken = links?.outgoing.filter { $0.status == "broken" } ?? []
        return [
            Item(
                title: "Fields are valid", passed: issues.map(\.isEmpty),
                detail: issues.map { $0.isEmpty ? "" : $0.map(\.message).joined(separator: "\n") } ?? "",
                fix: (issues?.isEmpty ?? true) ? nil : .fields),
            Item(
                title: "Links work", passed: links.map { _ in broken.isEmpty },
                detail: broken.isEmpty ? "" : "\(broken.count) broken \(broken.count == 1 ? "link" : "links")",
                fix: broken.isEmpty ? nil : .links),
            Item(title: "Saved", passed: saved, detail: saved ? "" : "Waiting to save", fix: nil),
        ]
    }
}

/// The bar's main action and menu for a post's state (ADR 0186).
enum PostActions {
    enum Main: Equatable {
        /// Publish the draft; false when there is no draft to publish.
        case publish(enabled: Bool)
        /// A draft deletes the post: publish the deletion, or keep the post.
        case publishDeletion
    }

    static func main(hasDraft: Bool, pending: String) -> Main {
        pending == "delete" ? .publishDeletion : .publish(enabled: hasDraft)
    }

    /// Discard Draft with a draft (not a deletion, which has Keep the Post); Delete without one.
    static func canDiscard(hasDraft: Bool, pending: String) -> Bool { hasDraft && pending != "delete" }
    static func canDelete(hasDraft: Bool, pending: String, isNew: Bool) -> Bool { !hasDraft && pending.isEmpty && !isNew }

    /// The post a discarded rename goes back to (ADR 0222): the draft's other file of the same kind.
    static func renamedFrom(_ touched: [String], path: String) -> String? {
        let ending = URL(fileURLWithPath: path).pathExtension
        return touched.first { $0 != path && URL(fileURLWithPath: $0).pathExtension == ending }
    }
}
