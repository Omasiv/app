import OmasivKit
import SwiftUI

/// Writes a reply (ADR 0254). It stays open until the network has the reply, and closing it keeps the text.
struct ReplySheet: View {
    let conversation: ConversationModel
    @Bindable var draft: ReplyDraft
    let model: AppModel
    @Environment(\.dismiss) private var dismiss
    @FocusState private var isWriting: Bool

    private var count: Int {
        Int((try? model.client.crossPostCount(dest: draft.place.dest.rawValue, text: draft.text.trimmed))?.count ?? 0)
    }

    var body: some View {
        let count = count
        let isTooLong = draft.limit > 0 && count > draft.limit
        Form {
            Section(draft.to.mine ? "To your post" : "To \(draft.to.name.isEmpty ? draft.to.handle : draft.to.name)") {
                Text(draft.to.warning.isEmpty ? SavedCopy.note(draft.to.text) : AttributedString(draft.to.warning))
                    .foregroundStyle(Palette.muted)
                    .lineLimit(3)
            }
            .listRowBackground(Palette.sunk)
            Section {
                TextField("Reply", text: $draft.text, axis: .vertical)
                    .labelsHidden()
                    .lineLimit(4...10)
                    .focused($isWriting)
                    .disabled(draft.isSending)
                Text(draft.limit > 0 ? "\(count) / \(draft.limit)" : "\(count) characters")
                    .font(.caption.monospacedDigit())
                    .foregroundStyle(isTooLong ? Palette.red : Palette.muted)
                if let problem = draft.problem { StatusNote(text: problem, isProblem: true) }
            } footer: {
                Text(about).font(.caption).foregroundStyle(Palette.muted)
            }
            .listRowBackground(Palette.sunk)
        }
        .settingsForm()
        .formSheet(
            title: "Reply", state: FormSheetState(isSaving: draft.isSending),
            action: FormSheetAction(title: "Send", isEnabled: draft.hasText && !isTooLong, isRunning: draft.isSending) {
                Task { if await conversation.send(draft) { dismiss() } }
            }
        )
        .onAppear { isWriting = true }
    }

    /// Whose account it is sent from, to whom, and what goes with it.
    private var about: String {
        var out: [String] = []
        if let account = model.account(of: draft.place) { out.append("From \(account.label) on \(draft.place.name).") }
        if !draft.audience.isEmpty { out.append(draft.audience) }
        if !draft.to.warning.isEmpty, draft.place.dest == .fediverse {
            out.append("It has the same content warning: “\(draft.to.warning)”.")
        }
        return out.joined(separator: " ")
    }
}
