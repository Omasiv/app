import OmasivKit
import SwiftUI

/// What a user can start from a conversation: signing in, and a reply.
struct ConversationSheets {
    var signingIn: SettingsForm?
    var replying: ReplyDraft?
}

extension View {
    /// Shows the sheets of a conversation, and reads it again after a sign-in.
    func conversationSheets(
        _ conversation: ConversationModel, model: AppModel, _ sheets: Binding<ConversationSheets>
    ) -> some View {
        settingsFormSheet(model: model, form: sheets.signingIn)
            .onChange(of: sheets.wrappedValue.signingIn) { was, now in
                if was != nil, now == nil { Task { await conversation.read() } }
            }
            .sheet(item: sheets.replying) { ReplySheet(conversation: conversation, draft: $0, model: model) }
    }
}

/// What is wrong with a network's part of a conversation, and the button that helps.
struct ConversationNote: View {
    let note: ConversationModel.Note
    let place: ConversationPlace
    let conversation: ConversationModel
    let model: AppModel
    @Binding var sheets: ConversationSheets

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            StatusNote(text: note.text)
            switch note.action {
            case .signIn:
                if let form = model.signInForm(for: place) {
                    Button("Sign In") { sheets.signingIn = form }.pillStyle().controlSize(.small)
                }
            case .again:
                Button("Try Again") { Task { await conversation.read() } }
                    .pillStyle().controlSize(.small)
                    .disabled(conversation.isReading)
            case .open:
                if let url = SavedRow.webURL(place.url) { Link("Open the Post", destination: url).font(.footnote) }
            case nil: EmptyView()
            }
        }
    }
}

/// A reply with Like and Reply, on the row that a Hacker News discussion has too.
struct ConversationReply: View {
    let row: ConversationRow
    let conversation: ConversationModel
    /// The most levels a reply is further in.
    let deepest: Int
    var reading: ReadingStyle?
    @Binding var sheets: ConversationSheets

    var body: some View {
        ReplyRow(depth: min(row.depth, deepest)) {
            ReplyAbout(row: row, showsNetwork: conversation.parts.count > 1)
        } content: {
            ReplyWords(
                row: row, reading: reading,
                needsNewSignIn: conversation.parts.contains { $0.place == row.place && $0.asksForLikes })
            if row.post.hidden.isEmpty {
                ConversationActions(post: row.post, place: row.place, conversation: conversation, sheets: $sheets)
            }
        }
    }
}

/// The post itself on one network: its counts, with Like and Reply at their end.
struct ConversationPostLine: View {
    let part: ConversationModel.Part
    let conversation: ConversationModel
    let model: AppModel
    @Binding var sheets: ConversationSheets

    var body: some View {
        if let post = part.thread?.post {
            VStack(alignment: .leading, spacing: 8) {
                RowWithActions {
                    // The network's name, where the post is on more than one.
                    let name = conversation.parts.count > 1 ? part.place.dest.title + "  " : ""
                    Text("\(Text(name).fontWeight(.semibold).foregroundStyle(Palette.text))\(conversation.counts(part))")
                        .font(.subheadline).foregroundStyle(Palette.muted)
                } actions: {
                    HStack(spacing: 16) {
                        if part.canLike(post) { likeButton(post) }
                        if part.canAnswer, !post.closed {
                            Button {
                                sheets.replying = conversation.draft(to: post, in: part.place)
                            } label: {
                                Text("\(Image(systemName: "arrowshape.turn.up.left")) Reply")
                                    .font(.subheadline.weight(.semibold))
                                    .foregroundStyle(Palette.accent)
                            }
                        }
                    }
                    // Flat, as on the replies under it.
                    .flatIconStyle()
                }
                if part.canAnswer, post.closed { note("Replies are turned off.") }
                if part.thread?.trimmed == true { note("There are more replies than are shown here.") }
                if part.asksForLikes, let form = model.signInForm(for: part.place) {
                    RowWithActions {
                        note(
                            part.place.dest == .bluesky
                                ? "Sign in again to like posts and see every reply." : "Sign in again to like posts.")
                    } actions: {
                        Button("Allow Likes") { sheets.signingIn = form }
                    }
                }
            }
            .controlSize(.small)
        }
    }

    private func note(_ text: String) -> some View {
        Text(text).font(.footnote).foregroundStyle(Palette.muted)
    }

    private func likeButton(_ post: ConversationPost) -> some View {
        let isLiked = conversation.isLiked(post, part.place.dest)
        return Button {
            Task { await conversation.toggleLike(post, in: part.place) }
        } label: {
            Image(systemName: isLiked ? "heart.fill" : "heart")
                .font(.subheadline.weight(.semibold))
                .foregroundStyle(isLiked ? Palette.accent : Palette.muted)
        }
        .accessibilityLabel(isLiked ? "Take the like back" : "Like")
        .help(isLiked ? "Take the like back" : "Like")
    }
}

/// Reply and Like on a reply, as flat symbols, so that the words stand out and not the buttons.
struct ConversationActions: View {
    let post: ConversationPost
    let place: ConversationPlace
    let conversation: ConversationModel
    /// In a list, a post has both with their counts, also where one can't be used, so that every row is the same.
    var isListed = false
    @Binding var sheets: ConversationSheets

    var body: some View {
        if let part = conversation.parts.first(where: { $0.place == place }),
            isListed || part.canAnswer && (part.canLike(post) || !post.closed)
        {
            let canReply = part.canAnswer && !post.closed
            HStack(spacing: 16) {
                if isListed || canReply { replyButton.disabled(!canReply) }
                if isListed || part.canLike(post) {
                    // In a list a refusal offers the sign-in, so an older one can still try.
                    likeButton.disabled(isListed ? !part.canAnswer || post.mine : !part.canLike(post))
                }
                // Last, so that nothing moves when a draft begins.
                if canReply, conversation.hasDraft(to: post, in: place) {
                    Button(action: reply) { Text("Draft").foregroundStyle(Palette.accent) }
                        .accessibilityHint("Opens your unfinished reply")
                        .help("Your reply that is not sent")
                }
            }
            .flatIconStyle()
        }
    }

    private func reply() { sheets.replying = conversation.draft(to: post, in: place) }

    private var replyButton: some View {
        let count = isListed ? conversation.replyCount(post, place.dest) : 0
        return Button(action: reply) {
            HStack(spacing: 4) {
                Image(systemName: "arrowshape.turn.up.left")
                if count > 0 { Text(count.formatted()).monospacedDigit() }
            }
        }
        .accessibilityLabel("Reply")
        .accessibilityValue(!isListed ? "" : count == 1 ? "1 reply" : "\(count) replies")
        .help("Reply")
    }

    private var likeButton: some View {
        let isLiked = conversation.isLiked(post, place.dest)
        let count = conversation.likeCount(post, place.dest)
        return Button {
            Task { await conversation.toggleLike(post, in: place) }
        } label: {
            HStack(spacing: 4) {
                Image(systemName: isLiked ? "heart.fill" : "heart").foregroundStyle(isLiked ? Palette.accent : Palette.muted)
                if count > 0 { Text(count.formatted()).monospacedDigit() }
            }
        }
        .accessibilityLabel(isLiked ? "Take the like back" : "Like")
        .accessibilityValue(count == 1 ? "1 like" : "\(count) likes")
        .help(isLiked ? "Take the like back" : "Like")
    }
}

/// Who wrote a reply, where and when. A tap opens it on its network.
struct ReplyAbout: View {
    let row: ConversationRow
    var showsNetwork = false
    @Environment(\.openURL) private var openURL

    var body: some View {
        if let url = SavedRow.webURL(row.post.url), row.post.hidden != "unavailable" {
            Button { openURL(url) } label: { line }
                .buttonStyle(.plain)
                .help("Open on \(row.place.name)")
                .accessibilityHint("Opens it on \(row.place.name)")
        } else {
            line
        }
    }

    /// The name stands out, and the rest is quiet.
    private var line: Text {
        let (name, details) = Self.text(row, showsNetwork: showsNetwork)
        let rest = Text(name.isEmpty || details.isEmpty ? details : " · " + details).fontWeight(.regular)
        return Text("\(Text(name).foregroundStyle(Palette.text))\(rest)").font(.subheadline.weight(.semibold))
    }

    static func text(
        _ row: ConversationRow, showsNetwork: Bool, locale: Locale = .current
    ) -> (name: String, details: String) {
        let post = row.post
        var name = post.mine ? "You" : post.name.isEmpty ? post.handle : post.name
        if !post.hidden.isEmpty { name = "" }
        var when = ""
        if post.hidden != "unavailable", let at = try? Date(post.at, strategy: .iso8601) {
            var style = Date.RelativeFormatStyle(presentation: .named, unitsStyle: .abbreviated)
            style.locale = locale
            // A server's clock can be ahead of this device's.
            when = style.format(min(at, Date()))
        }
        return (name, [showsNetwork ? row.place.dest.title : "", when].filter { !$0.isEmpty }.joined(separator: " · "))
    }
}

/// A reply's text, or why there is none. One with a content warning is shown after a tap.
struct ReplyWords: View {
    let row: ConversationRow
    /// The Reader's text style; nil for the panel's.
    var reading: ReadingStyle?
    /// The user is signed in, but from before the app asked to read threads.
    var needsNewSignIn = false
    @State private var isShown = false

    var body: some View {
        switch row.post.hidden {
        case "": words
        case "signedIn": missing(needsNewSignIn ? "Sign in again to see this reply." : "Shown only to people who are signed in to Bluesky.")
        default: missing("Not available")
        }
    }

    @ViewBuilder
    private var words: some View {
        if !row.post.warning.isEmpty {
            Text(row.post.warning).foregroundStyle(Palette.muted)
            Button(isShown ? "Hide" : "Show") { isShown.toggle() }.pillStyle().controlSize(.small)
        }
        if row.post.warning.isEmpty || isShown {
            if !row.text.characters.isEmpty {
                styled(Text(row.text))
                    .foregroundStyle(Palette.text)
                    .tint(Palette.accent)
                    .textSelection(.enabled)
                    .frame(maxWidth: .infinity, alignment: .leading)
            }
            ForEach(row.pictures.indices, id: \.self) { index in
                HalfWidth { CopyPictureView(picture: row.pictures[index]) }
            }
        }
    }

    @ViewBuilder
    private func styled(_ text: Text) -> some View {
        if let reading { text.readingText(reading) } else { text }
    }

    private func missing(_ text: String) -> some View {
        Text(text).italic().foregroundStyle(Palette.muted)
    }
}
