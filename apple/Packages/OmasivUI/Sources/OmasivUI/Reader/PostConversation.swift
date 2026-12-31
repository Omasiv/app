import OmasivKit
import OmasivSync
import SwiftUI

extension AppModel {
    /// The Bluesky accounts that can answer a post in a feed that is not an account's own.
    var blueskyAccounts: [SyncedServiceAccount] {
        services.filter { $0.service == Service.bluesky.rawValue && !$0.removed }
    }

    /// The one that answers: the user's choice on this device, or the first.
    var answeringAccount: String {
        let all = blueskyAccounts.map(\.identity)
        return all.first { $0 == answersAs } ?? all.first ?? ""
    }

    /// Where a Reader post can be answered (ADR 0254). Nil for a post that is from neither network.
    func place(of item: ReaderItem, in feed: ReaderSource) -> ConversationPlace? {
        guard !item.ref.isEmpty else { return nil }
        let own = Following.account(of: feed, in: services)?.identity ?? ""
        if item.ref.hasPrefix("at://") {
            return ConversationPlace(
                dest: .bluesky, id: item.ref, url: item.url, identity: feed.isFollowing ? own : answeringAccount)
        }
        // A fediverse post is known by its name on the account's own server, so only that account can find it.
        guard feed.kind == ReaderSource.fediverseFollowing else { return nil }
        return ConversationPlace(dest: .fediverse, id: item.ref, url: item.url, identity: own)
    }

    /// A post of a list of people the user follows, to like and answer there and when it is open (ADR 0279). Nil when what its
    /// network says is not known.
    func listedPost(_ item: ReaderItem, in feed: ReaderSource) -> ConversationModel? {
        guard feed.isFollowing, item.social.shown, let place = place(of: item, in: feed) else { return nil }
        if let known = listedPosts[place] { return known }
        let new = ConversationModel(app: self, place: place, item: item)
        listedPosts[place] = new
        return new
    }

    /// The conversation that a reply from the list belongs to.
    func listedPost(_ place: ConversationPlace) -> ConversationModel {
        listedPosts[place] ?? ConversationModel(app: self, places: [place])
    }

    /// Gives the posts what a newer reading of the list says. Those that are not in it stay, because a search or another list
    /// leaves them out, and the user's like would be gone when they are back.
    func updateListedPosts(_ items: [ReaderItem]) {
        for item in items where item.social.shown {
            guard let feed = reader.feed(item.sourceId), let place = place(of: item, in: feed) else { continue }
            listedPosts[place]?.update(item)
        }
    }
}

/// What people answered to a Bluesky or fediverse post, under its text in the Reader (ADR 0254),
/// and to the user's own posts on every network they are on (ADR 0255).
struct PostConversation: View {
    @Bindable var conversation: ConversationModel
    let model: AppModel
    /// The user can choose who answers.
    let choosesAccount: Bool
    /// The page shows them: on the rows here, each row would show its own.
    @Binding var sheets: ConversationSheets

    var body: some View {
        Group {
            Divider().overlay(Palette.line).padding(.vertical, 6)
            VStack(alignment: .leading, spacing: 8) {
                HStack(spacing: 0) {
                    PanelTitle(title: "Conversation") { EmptyView() }
                    Button {
                        Task { await conversation.read() }
                    } label: {
                        // At the end of the line, over the buttons under it.
                        Image(systemName: "arrow.clockwise").font(.subheadline.weight(.semibold))
                            .frame(minWidth: 32, alignment: .trailing)
                    }
                    .flatIconStyle()
                    .disabled(conversation.isReading)
                    .accessibilityLabel("Refresh")
                    .help("Refresh")
                }
                if conversation.parts.count > 1 {
                    PillSegments(
                        title: "Network", options: conversation.filters, label: \.title, selection: $conversation.filter)
                }
                ForEach(conversation.shownParts) {
                    ConversationPostLine(part: $0, conversation: conversation, model: model, sheets: $sheets)
                }
            }
            if choosesAccount, model.blueskyAccounts.count > 1 {
                Picker("Answer as", selection: Binding(get: { model.answeringAccount }, set: { model.setAnswersAs($0) })) {
                    ForEach(model.blueskyAccounts) { Text($0.label).tag($0.identity) }
                }
                .pickerStyle(.menu)
                .fixedSize()
            }
            if let problem = conversation.problem {
                StatusNote(text: problem, isProblem: true) { conversation.problem = nil }
            }
            ForEach(conversation.shownParts) { part in
                if let note = conversation.note(part) {
                    ConversationNote(
                        note: note, place: part.place, conversation: conversation, model: model, sheets: $sheets)
                }
            }
            ForEach(conversation.shownRows) {
                ConversationReply(
                    row: $0, conversation: conversation, deepest: 6, reading: model.appearance.reading, sheets: $sheets)
                    // A new thread starts here.
                    .padding(.top, $0.depth == 0 ? 8 : 0)
            }
        }
    }
}
