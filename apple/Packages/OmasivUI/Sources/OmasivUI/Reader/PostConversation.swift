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
}

/// What people answered to a Bluesky or fediverse post, under its text in the Reader (ADR 0254).
struct PostConversation: View {
    @Bindable var conversation: ConversationModel
    let model: AppModel
    /// The user can choose who answers.
    let choosesAccount: Bool
    /// The page shows them: on the rows here, each row would show its own.
    @Binding var sheets: ConversationSheets
    @Environment(\.openURL) private var openURL

    var body: some View {
        Group {
            Divider().overlay(Palette.line).padding(.vertical, 6)
            VStack(alignment: .leading, spacing: 8) {
                PanelTitle(title: "Conversation") {
                    Button("Refresh", systemImage: "arrow.clockwise") { Task { await conversation.read() } }
                        .disabled(conversation.isReading)
                        .help("Refresh")
                    ForEach(conversation.places, id: \.self) { place in
                        if let url = SavedRow.webURL(place.url) {
                            Button("Open on \(place.name)", systemImage: "safari") { openURL(url) }
                                .help("Open on \(place.name)")
                        }
                    }
                }
                ForEach(conversation.parts) {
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
            ForEach(conversation.parts) { part in
                if let note = conversation.note(part) {
                    ConversationNote(
                        note: note, place: part.place, conversation: conversation, model: model, sheets: $sheets)
                }
            }
            if conversation.isEmpty { Text("No replies yet.").foregroundStyle(Palette.muted) }
            ForEach(conversation.rows) {
                ConversationReply(
                    row: $0, conversation: conversation, deepest: 6, reading: model.appearance.reading, sheets: $sheets)
                    // A new thread starts here.
                    .padding(.top, $0.depth == 0 ? 8 : 0)
            }
        }
    }
}
