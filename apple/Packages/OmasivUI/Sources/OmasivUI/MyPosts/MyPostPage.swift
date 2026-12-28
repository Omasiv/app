import OmasivKit
import SwiftUI

/// One of the user's posts, finished, with what people answered under it on every network it is on (ADR 0255).
struct MyPostPage: View {
    let model: AppModel
    let subject: MyPostSubject
    /// Whether it offers the editor. Not over the editor itself.
    var showsEdit = true

    @State private var title = ""
    @State private var text: String?
    @State private var about = ""
    /// Where the text's own links and pictures start from.
    @State private var page: URL?
    @State private var problem: String?
    @State private var conversation: ConversationModel?
    @State private var sheets = ConversationSheets()

    private var reading: ReadingStyle { model.appearance.reading }
    private var site: Site? { model.sites.first { $0.id.uuidString == subject.site } }

    var body: some View {
        Group {
            if let text {
                ScrollView {
                    LazyVStack(alignment: .leading, spacing: 14) {
                        header
                        FinishedText(text: text, page: page, reading: reading, onOpen: { _ in })
                        if let conversation {
                            PostConversation(
                                conversation: conversation, model: model, choosesAccount: false, sheets: $sheets)
                        }
                    }
                    .padding(20)
                    .frame(maxWidth: reading.width.points, alignment: .leading)
                    .frame(maxWidth: .infinity)
                }
                .modifier(ConversationReading(conversation: conversation, model: model, sheets: $sheets))
            } else if let problem {
                ContentUnavailableView(
                    "This post can't be shown", systemImage: "newspaper", description: Text(problem))
            } else {
                ProgressView().frame(maxWidth: .infinity, maxHeight: .infinity)
            }
        }
        // A notification can open it before the list is read.
        .task(id: model.myPosts.isReading) { await load() }
        .answers(
            .myPost(key: subject.key, site: subject.site, collection: subject.collection, path: subject.path), in: model)
        // Replies that are on screen are not new, also the one just sent.
        .onChange(of: conversation?.seen ?? []) { _, seen in
            if !seen.isEmpty { Task { await model.myPosts.see(seen) } }
        }
        .toolbar {
            if showsEdit, let site {
                ToolbarItem(placement: .primaryAction) {
                    Button {
                        model.postToOpen = PostToOpen(
                            siteID: site.id, collection: subject.collection, path: subject.path)
                    } label: {
                        BarActionLabel(title: "Edit", symbol: "pencil")
                    }
                    .prominentActionStyle()
                    .help("Open the post in the editor")
                }
            }
            if let places = conversation?.places, !places.isEmpty {
                ToolbarItem(placement: .primaryAction) { openOnNetwork(places) }
            }
            ToolbarItem(placement: .primaryAction) { ReadingButton(model: model) }
        }
    }

    /// Opens the post where it was posted. On two networks it asks which.
    @ViewBuilder
    private func openOnNetwork(_ places: [ConversationPlace]) -> some View {
        if places.count == 1 {
            MyPostLink(place: places[0]).help("Open on \(places[0].name)")
        } else {
            Menu("Open on…", systemImage: "safari") {
                ForEach(places, id: \.self) { MyPostLink(place: $0) }
            }
            .menuIndicator(.hidden)
            .help("Open the post on its network")
        }
    }

    private var header: some View {
        VStack(alignment: .leading, spacing: 4) {
            if !title.isEmpty {
                Text(title).font(.title.weight(.bold)).foregroundStyle(Palette.text).accessibilityAddTraits(.isHeader)
            }
            Text(about).font(.subheadline).foregroundStyle(Palette.muted)
        }
        .textSelection(.enabled)
    }

    private func load() async {
        guard text == nil else { return }
        let known = model.myPosts.places(subject.key)
        if subject.site.isEmpty {
            guard let (account, post) = model.myPosts.posts[subject.key] else {
                if model.myPosts.isReading || model.myPosts.list == nil { return }
                problem = "It is no longer in the list."
                return
            }
            about = [
                CrossPostDestination(rawValue: account.service)?.title ?? "", account.label,
                SavedRow.day(post.item.published, now: Date()),
            ].filter { !$0.isEmpty }.joined(separator: " · ")
            page = SavedRow.webURL(post.item.url)
            show(known)
            text = PostText.body(post.item)
            return
        }
        guard let site else {
            problem = "Its site is no longer on this device."
            return
        }
        do {
            let entry = try await model.client.publishedEntry(site, collection: subject.collection, path: subject.path)
            (title, about) = Self.heading(entry, site: site)
            // The networks the list has not read are in the entry itself.
            let previews =
                (try? await model.client.crossPostPreviews(
                    site, draft: "", collection: subject.collection, path: subject.path)) ?? []
            let places = await model.client.conversationPlaces(site, previews: previews)
            page =
                previews.lazy.compactMap { SavedRow.webURL($0.link) }.first ?? SavedRow.webURL(site.liveURL ?? "")
            show(known + places.filter { place in !known.contains { $0.dest == place.dest } })
            text = entry.body
        } catch {
            problem = AppModel.describe(error)
        }
    }

    /// The entry's own title, "" for a note without one, and the line under it.
    static func heading(_ entry: Entry, site: Site) -> (title: String, about: String) {
        let fields = (try? JSONSerialization.jsonObject(with: Data(entry.fieldsJSON.utf8))) as? [String: Any] ?? [:]
        func first(_ names: String...) -> String {
            names.lazy.compactMap { fields[$0] as? String }.first { !$0.isEmpty } ?? ""
        }
        let day = SavedRow.day(first("date", "pubDate", "published", "publishDate"), now: Date())
        return (first("title", "name", "heading"), [site.name, day].filter { !$0.isEmpty }.joined(separator: " · "))
    }

    private func show(_ places: [ConversationPlace]) {
        guard !places.isEmpty else { return }
        let new = ConversationModel(app: model, places: places)
        if let dest = subject.dest, new.filters.contains(.one(dest)), places.count > 1 { new.filter = .one(dest) }
        conversation = new
    }
}

extension SiteClient {
    /// An entry as the site has it, also while a draft changes it.
    func publishedEntry(_ site: Site, collection: String, path: String) async throws -> Entry {
        let entry = try await entry(site, collection: collection, path: path)
        guard entry.source == "draft",
            let last = try await entryHistory(site, collection: collection, path: path, limit: 1).revisions.first
        else { return entry }
        return try await self.entry(site, collection: collection, path: path, at: last.rev)
    }

    /// Where a published entry's posts can be answered.
    func conversationPlaces(_ site: Site, previews: [CrossPostPreview]) async -> [ConversationPlace] {
        var fediverse = ""
        if previews.contains(where: { $0.dest == CrossPostDestination.fediverse.rawValue && !$0.postId.isEmpty }) {
            fediverse = (try? await fediverseStatus(site)).map { CrossPostForm($0.settings).identity } ?? ""
        }
        return PostPanel.places(previews, fediverse: fediverse)
    }
}
