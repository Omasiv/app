import OmasivKit
import SwiftUI

/// What people answered to the user's post on Bluesky and the fediverse, in the place of the panel's Posted view (ADR 0254).
struct ConversationView: View {
    @Bindable var conversation: ConversationModel
    let model: AppModel
    /// A row's fill in the post's sheet; the sidebar's rows keep the system's.
    let rowFill: Color?
    let back: () -> Void

    @State private var sheets = ConversationSheets()

    /// The panel is narrow, so deeper answers are no further in.
    private static let deepest = 3

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            PanelTitle(title: "Conversation", back: ("Posted", back)) {
                Button("Refresh", systemImage: "arrow.clockwise") { Task { await conversation.read() } }
                    .disabled(conversation.isReading)
                    .help("Refresh")
            }
            .padding(.horizontal, 12)
            .padding(.bottom, 8)
            if conversation.parts.count > 1 {
                PillSegments(
                    title: "Network", options: conversation.filters, label: \.title, selection: $conversation.filter)
                    .frame(maxWidth: .infinity)
                    .padding(.horizontal, 12)
                    .padding(.bottom, 8)
            }
            list
        }
        .task { await conversation.open() }
        .conversationSheets(conversation, model: model, $sheets)
    }

    private var list: some View {
        List {
            Group {
                if let problem = conversation.problem {
                    StatusNote(text: problem, isProblem: true) { conversation.problem = nil }
                }
                ForEach(conversation.shownParts) { part in
                    if let note = conversation.note(part) {
                        ConversationNote(
                            note: note, place: part.place, conversation: conversation, model: model, sheets: $sheets)
                            .padding(.vertical, 4)
                    }
                }
                if conversation.isEmpty {
                    Text("No replies yet.").font(.footnote).foregroundStyle(Palette.muted)
                }
                ForEach(conversation.shownRows) { row in
                    ConversationReply(row: row, conversation: conversation, deepest: Self.deepest, sheets: $sheets)
                        .padding(.vertical, 4)
                }
                ForEach(conversation.shownParts.filter { $0.thread != nil }) { part in
                    VStack(alignment: .leading, spacing: 6) {
                        Text(part.place.dest.title).fontWeight(.semibold).foregroundStyle(Palette.text)
                        ConversationPostLine(part: part, conversation: conversation, model: model, sheets: $sheets)
                    }
                    .padding(.vertical, 4)
                }
            }
            .listRowBackground(rowFill)
        }
        .refreshable { await conversation.read() }
        .syncBubble(isWorking: conversation.isReading, working: "Reading replies…") {
            conversation.parts.contains { $0.problem != nil } ? "Couldn't read everything" : "Updated just now"
        }
    }

}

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
            ReplyWords(row: row, reading: reading)
            if row.post.hidden.isEmpty {
                ConversationActions(post: row.post, place: row.place, conversation: conversation, sheets: $sheets)
            }
        }
    }
}

/// The post itself on one network: its counts, and Like and Reply.
struct ConversationPostLine: View {
    let part: ConversationModel.Part
    let conversation: ConversationModel
    let model: AppModel
    @Binding var sheets: ConversationSheets

    var body: some View {
        if let post = part.thread?.post {
            VStack(alignment: .leading, spacing: 6) {
                Text(conversation.counts(part)).font(.footnote).foregroundStyle(Palette.muted)
                if part.thread?.trimmed == true {
                    Text("There are more replies than are shown here.").font(.footnote).foregroundStyle(Palette.muted)
                }
                ConversationActions(post: post, place: part.place, conversation: conversation, sheets: $sheets)
                if part.asksForLikes, let form = model.signInForm(for: part.place) {
                    Button("Allow Likes") { sheets.signingIn = form }.pillStyle().controlSize(.small)
                }
            }
        }
    }
}

/// Like and Reply, or why there are none.
struct ConversationActions: View {
    let post: ConversationPost
    let place: ConversationPlace
    let conversation: ConversationModel
    @Binding var sheets: ConversationSheets

    var body: some View {
        if let part = conversation.parts.first(where: { $0.place == place }), part.canAnswer {
            let canLike = !post.mine && !part.asksForLikes
            if canLike || !post.closed {
                WrappingButtons {
                    if canLike { likeButton }
                    if !post.closed {
                        Button("Reply") { sheets.replying = conversation.draft(to: post, in: place) }
                    }
                }
                .pillStyle()
                .controlSize(.small)
            }
            if post.closed { Text("Replies are turned off.").font(.caption).foregroundStyle(Palette.muted) }
        }
    }

    private var likeButton: some View {
        let isLiked = conversation.isLiked(post, place.dest)
        let count = conversation.likeCount(post, place.dest)
        // One text, not a label with a symbol: in a form's row on iOS that pill would shrink to the symbol.
        return Button {
            Task { await conversation.toggleLike(post, in: place) }
        } label: {
            Text("\(Image(systemName: isLiked ? "heart.fill" : "heart")) \(count.formatted())").monospacedDigit()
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
            Button { openURL(url) } label: { Text(Self.text(row, showsNetwork: showsNetwork)) }
                .buttonStyle(.plain)
                .help("Open on \(row.place.name)")
                .accessibilityHint("Opens it on \(row.place.name)")
        } else {
            Text(Self.text(row, showsNetwork: showsNetwork))
        }
    }

    static func text(_ row: ConversationRow, showsNetwork: Bool, locale: Locale = .current) -> String {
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
        return [name, showsNetwork ? row.place.dest.title : "", when].filter { !$0.isEmpty }.joined(separator: " · ")
    }
}

/// A reply's text, or why there is none. One with a content warning is shown after a tap.
struct ReplyWords: View {
    let row: ConversationRow
    /// The Reader's text style; nil for the panel's.
    var reading: ReadingStyle?
    @State private var isShown = false

    var body: some View {
        switch row.post.hidden {
        case "": words
        case "signedIn": missing("Shown only to people who are signed in to Bluesky.")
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
            styled(Text(row.text))
                .foregroundStyle(Palette.text)
                .tint(Palette.accent)
                .textSelection(.enabled)
                .frame(maxWidth: .infinity, alignment: .leading)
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
