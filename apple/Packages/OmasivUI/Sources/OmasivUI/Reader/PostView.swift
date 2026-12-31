import OmasivKit
import SwiftUI

/// An open post: its text, the whole page when the feed has only a start, and its Hacker News discussion (ADR 0148). Opening it
/// marks it read, and an episode is marked when it was played (ADR 0154).
///
/// Another post can take its place (ADR 0280). The view then stays, and with it the bar, whose buttons would else be drawn again.
struct PostView: View {
    let model: AppModel
    let post: PostID
    /// The ways to the posts beside it. Nil next to the list, which has them all.
    var steps: PostSteps?

    /// The post as it was read. It is the one before until the next is there, so that the buttons stay.
    @State private var item: ReaderItem?
    @State private var text = ""
    @State private var segments: [CopySegment] = []
    /// The text of the page, in place of the feed's.
    @State private var isWholePage = false
    @State private var isFetching = false
    @State private var isSaving = false
    @State private var problem: String?
    /// What people answered, for a post from Bluesky or the fediverse (ADR 0254).
    @State private var conversation: ConversationModel?
    @State private var conversationSheets = ConversationSheets()
    /// Why the page's text or the save did not work. The post is still shown.
    @State private var actionProblem: String?
    @Environment(\.openURL) private var openURL
    @Environment(\.layoutTarget) private var layoutTarget

    private var reading: ReadingStyle { model.appearance.reading }
    private var feed: ReaderSource? { model.reader.feed(post.feed) }
    private var isFollowing: Bool { feed?.isFollowing == true }
    private var feedName: String { feed.map(ReaderModel.name) ?? "" }
    /// The list knows of a mark that was made after this was opened.
    private var isRead: Bool { model.reader.posts?.first { $0.id == post.id }?.read ?? true }

    /// What was read is the post to show.
    private var isHere: Bool { item.map { PostID($0) } == post }

    var body: some View {
        // Not a Group: that gives the bar to whichever child is shown, and makes it again when the child changes.
        ZStack {
            if let item, isHere {
                ScrollView {
                    LazyVStack(alignment: .leading, spacing: 14) {
                        header(item)
                        if let episode = Episode(item, feed: feedName) {
                            EpisodeCard(player: model.player, episode: episode)
                        }
                        content(item)
                        if let steps { NextPostRow(reader: model.reader, steps: steps) }
                        if let address = PostText.discussion(item) {
                            DiscussionView(address: address, reading: reading, keeper: model.reader.keeper)
                        }
                        if let conversation {
                            PostConversation(
                                conversation: conversation, model: model, choosesAccount: !isFollowing,
                                sheets: $conversationSheets)
                        }
                    }
                    .padding(20)
                    .frame(maxWidth: reading.width.points, alignment: .leading)
                    .frame(maxWidth: .infinity)
                }
                .modifier(ConversationReading(conversation: conversation, model: model, sheets: $conversationSheets))
                // Each post starts at its top.
                .id(post)
            } else if let problem {
                ContentUnavailableView(
                    "This post can't be shown", systemImage: "newspaper", description: Text(problem))
            } else {
                ProgressView().frame(maxWidth: .infinity, maxHeight: .infinity)
            }
        }
        .task(id: post) { await load() }
        // Another account answers, so what it liked and may do is read again.
        .onChange(of: model.answeringAccount) { if let item { findConversation(item) } }
        .toolbar {
            // With arrows the buttons are there before the post is, so that they stay in place from one to the next.
            OpenItemTools(isShown: item != nil || steps != nil, steps: steps) {
                let url = item.flatMap { SavedRow.webURL($0.url) }
                if let url, layoutTarget.hasWideBar { openButton(url) }
                if url != nil || item == nil { saveButton(url) }
            } marks: {
                if let item, layoutTarget.hasWideBar {
                    if !isFollowing { markButton }
                    wholePageButton(item)
                }
            } reading: {
                ReadingButton(model: model)
            } more: {
                if let item { moreActions(item) }
            }
        }
    }

    /// The page with more of the post. A post of someone the user follows is all here.
    private func page(_ item: ReaderItem) -> URL? { isFollowing ? nil : PostText.page(item) }

    private func openButton(_ url: URL) -> some View {
        Button("Open the page", systemImage: "safari") { openURL(url) }.help("Open the page in the browser")
    }

    private var markButton: some View {
        Button(
            isRead ? "Mark as unread" : "Mark as read", systemImage: isRead ? "circle.fill" : "checkmark"
        ) {
            Task { await model.reader.setRead(post, !isRead) }
        }
        .help(isRead ? "Mark as unread" : "Mark as read")
    }

    @ViewBuilder
    private func wholePageButton(_ item: ReaderItem) -> some View {
        if page(item) != nil {
            Button("Read the whole page here", systemImage: "doc.plaintext") { Task { await fetchPage(item) } }
                .help("Read the whole page here")
                .disabled(isFetching || isWholePage)
        }
    }

    /// What the bar has no room for, and what is seldom used.
    @ViewBuilder
    private func moreActions(_ item: ReaderItem) -> some View {
        if !layoutTarget.hasWideBar {
            if let url = SavedRow.webURL(item.url) { openButton(url) }
            if !isFollowing { markButton }
            wholePageButton(item)
        }
        if let url = SavedRow.webURL(item.comments) {
            Button("Open the discussion", systemImage: "bubble.left.and.bubble.right") { openURL(url) }
        }
        if SavedRow.webURL(item.url) != nil {
            Button("Copy link", systemImage: "link") { copyToPasteboard(item.url) }
        }
    }

    private func load() async {
        guard !isHere else { return }
        problem = nil
        do {
            let found = try await model.reader.keeper.post(post.id, feed: post.feed)
            let body = PostText.body(found)
            let parsed = await Self.parsed(body, page: SavedRow.webURL(found.url))
            guard !Task.isCancelled else { return }
            (text, segments) = (body, parsed)
            conversation = nil
            findConversation(found)
            (isWholePage, isFetching, isSaving, actionProblem) = (false, false, false, nil)
            item = found
            if !found.read, Episode(found, feed: "") == nil { Task { await model.reader.setRead(post, true) } }
            if model.savedItems == nil { await model.readLibrary() }
            if feed?.readable == true, page(found) != nil { await fetchPage(found) }
        } catch {
            guard !Task.isCancelled else { return }
            problem =
                (error as? OmasivError)?.code == "notFound"
                ? "It is too old to be kept on this device." : AppModel.describe(error)
        }
    }

    private func findConversation(_ item: ReaderItem) {
        guard let feed, let place = model.place(of: item, in: feed), conversation?.places != [place] else { return }
        // The row's own, so that a like here shows there.
        let listed = model.listedPost(item, in: feed)
        listed?.reopen()
        conversation = listed ?? ConversationModel(app: model, places: [place])
    }

    private static func parsed(_ markdown: String, page: URL?) async -> [CopySegment] {
        await Task.detached { SavedCopy.segments(markdown, page: page) }.value
    }

    private func fetchPage(_ item: ReaderItem) async {
        guard !isFetching, let page = page(item) else { return }
        isFetching = true
        actionProblem = nil
        // Another post can be here when the page comes.
        defer { if isHere { isFetching = false } }
        do {
            let article = try await model.reader.keeper.article(page.absoluteString)
            let parsed = await Self.parsed(article.markdown, page: SavedRow.webURL(article.url) ?? page)
            guard isHere, !Task.isCancelled else { return }
            (text, segments, isWholePage) = (article.markdown, parsed, true)
        } catch {
            if isHere { actionProblem = "The page's text could not be read: \(AppModel.describe(error))" }
        }
    }

    private func header(_ item: ReaderItem) -> some View {
        VStack(alignment: .leading, spacing: 10) {
            VStack(alignment: .leading, spacing: 4) {
                Text([item.title, isFollowing ? item.author : "", feedName].first { !$0.isEmpty } ?? "")
                    .font(.title.weight(.bold))
                    .foregroundStyle(Palette.text)
                    .accessibilityAddTraits(.isHeader)
                Text(details(item)).font(.subheadline).foregroundStyle(Palette.muted)
            }
            .textSelection(.enabled)
            if let actionProblem { Text(actionProblem).foregroundStyle(Palette.red) }
        }
    }

    private func details(_ item: ReaderItem) -> String {
        let name = item.title.isEmpty || item.author == feedName ? "" : feedName
        // The writer of a followed post is its heading.
        let author = isFollowing && item.title.isEmpty ? "" : item.author
        let boost = item.boostedBy.isEmpty ? "" : "Boosted by \(item.boostedBy)"
        return [name, author, boost, SavedRow.day(item.published, now: Date()), PostText.minutes(text)]
            .filter { !$0.isEmpty }.joined(separator: " · ")
    }

    @ViewBuilder
    private func saveButton(_ url: URL?) -> some View {
        let isSaved = url.map { url in model.savedItems?.contains { $0.url == url.absoluteString } ?? false } ?? false
        if isSaving {
            ProgressView().controlSize(.small).accessibilityLabel("Saving to your Library")
        } else if model.repositories[.library]?.isSet == true {
            Button(isSaved ? "In your Library" : "Save to Library", systemImage: isSaved ? "bookmark.fill" : "bookmark")
            {
                if let url { save(url) }
            }
            .help(isSaved ? "In your Library" : "Save to Library")
            .disabled(isSaved || url == nil)
        }
    }

    private func save(_ url: URL) {
        isSaving = true
        actionProblem = nil
        Task {
            defer { if isHere { isSaving = false } }
            do {
                try await model.saveLink(url.absoluteString, note: "")
            } catch {
                if isHere { actionProblem = "It was not saved: \(AppModel.describe(error))" }
            }
        }
    }

    @ViewBuilder
    private func content(_ item: ReaderItem) -> some View {
        ForEach(Array(segments.enumerated()), id: \.offset) { _, segment in
            switch segment {
            case .text(let text): CopyTextView(text: text, marks: [], reading: reading, actions: actions(item))
            case .picture(let picture): figure(picture)
            case .table(let table): CopyTableView(table: table, reading: reading)
            }
        }
        if isFetching {
            HStack(spacing: 8) {
                ProgressView().controlSize(.small)
                Text("Reading the page").foregroundStyle(Palette.muted)
            }
            .accessibilityElement(children: .combine)
        } else if !isWholePage, page(item) != nil, !PostText.isPicture(segments),
            PostText.words(text) <= PostText.shortText
        {
            Button("Read the whole page here") { Task { await fetchPage(item) } }.pillStyle()
        }
    }

    /// A picture, with its words under it: a comic's hover text is half of the joke.
    private func figure(_ picture: CopyPicture) -> some View {
        VStack(spacing: 10) {
            if let video = YouTube.videoID(picture.link) {
                YouTubeFigure(video: video, picture: picture)
            } else {
                CopyPictureView(picture: picture)
            }
            if !picture.caption.isEmpty {
                Text(picture.caption)
                    .readingText(reading)
                    .italic()
                    .foregroundStyle(Palette.muted)
                    .multilineTextAlignment(.center)
                    .textSelection(.enabled)
                    // VoiceOver has read it as the picture's name.
                    .accessibilityHidden(picture.caption == picture.name)
            }
        }
        .frame(maxWidth: .infinity)
    }

    private func actions(_ item: ReaderItem) -> CopyActions {
        CopyActions(
            quote: {
                copyToPasteboard(SavedCopy.quote($0, title: PostRow.title(item, feed: feedName), url: item.url))
            },
            openLink: { openURL($0) })
    }
}

/// Reads a post's conversation, refreshes it with a pull, says when it is being read, and shows its sheets.
struct ConversationReading: ViewModifier {
    let conversation: ConversationModel?
    let model: AppModel
    @Binding var sheets: ConversationSheets

    func body(content: Content) -> some View {
        if let conversation {
            content
                .task(id: ObjectIdentifier(conversation)) { await conversation.open() }
                .conversationSheets(conversation, model: model, $sheets)
                .refreshable { await conversation.read() }
                .syncBubble(isWorking: conversation.isReading, working: "Reading replies…") {
                    conversation.parts.contains { $0.problem != nil } ? "Couldn't read the replies" : "Updated just now"
                }
        } else {
            content
        }
    }
}

/// A Hacker News discussion under its post. It is read each time the post is opened, and not kept.
private struct DiscussionView: View {
    let address: URL
    let reading: ReadingStyle
    let keeper: any ReaderKeeper

    private struct Reply: Identifiable {
        let id: Int64
        let about: String
        let text: AttributedString
        let depth: Int
    }

    @State private var thread: HNThread?
    @State private var story: AttributedString?
    @State private var replies: [Reply] = []
    @State private var problem: String?
    @Environment(\.openURL) private var openURL

    var body: some View {
        Group {
            Divider().overlay(Palette.line).padding(.vertical, 6)
            if let thread {
                VStack(alignment: .leading, spacing: 4) {
                    Text("Discussion").font(.title2.weight(.bold)).foregroundStyle(Palette.text)
                        .accessibilityAddTraits(.isHeader)
                    Text("\(thread.points) points · \(thread.commentCount) comments on Hacker News")
                        .font(.subheadline).foregroundStyle(Palette.muted)
                }
                if let story { words(story) }
                ForEach(replies) { reply in
                    ReplyRow(depth: reply.depth) { Text(reply.about) } content: { words(reply.text) }
                }
                if thread.trimmed {
                    Text("This discussion is longer than what is shown.").foregroundStyle(Palette.muted)
                }
                Button("Open on Hacker News") { openURL(address) }.pillStyle()
            } else if let problem {
                Text("The discussion could not be read: \(problem)").foregroundStyle(Palette.muted)
                WrappingButtons {
                    Button("Try again") { Task { await load() } }
                    Button("Open on Hacker News") { openURL(address) }
                }
                .pillStyle()
            } else {
                HStack(spacing: 8) {
                    ProgressView().controlSize(.small)
                    Text("Reading the discussion").foregroundStyle(Palette.muted)
                }
                .accessibilityElement(children: .combine)
            }
        }
        .task { if thread == nil { await load() } }
    }

    private func words(_ text: AttributedString) -> some View {
        Text(text)
            .readingText(reading)
            .foregroundStyle(Palette.text)
            .tint(Palette.accent)
            .textSelection(.enabled)
            .frame(maxWidth: .infinity, alignment: .leading)
    }

    private func load() async {
        problem = nil
        do {
            let found = try await keeper.discussion(address.absoluteString)
            let (story, replies) = await Task.detached {
                let now = Date()
                return (
                    found.text.isEmpty ? nil : SavedCopy.note(found.text),
                    found.replies.map { reply in
                        Reply(
                            id: reply.id,
                            about: reply.removed
                                ? "Removed"
                                : "\(reply.author) · \(SavedRow.day(reply.at, now: now))",
                            text: reply.removed
                                ? AttributedString("This comment was removed.") : SavedCopy.note(reply.text),
                            // Deeper ones would leave no room for words on a phone.
                            depth: min(Int(reply.depth) - 1, 6))
                    }
                )
            }.value
            guard !Task.isCancelled else { return }
            (self.story, self.replies, thread) = (story, replies, found)
        } catch {
            guard !Task.isCancelled else { return }
            problem = AppModel.describe(error)
        }
    }
}
