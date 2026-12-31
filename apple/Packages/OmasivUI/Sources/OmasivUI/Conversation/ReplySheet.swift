import OmasivKit
import SwiftUI

/// Writes a reply (ADR 0254), with up to four pictures (ADR 0278). It stays open until the network has the reply, and closing it
/// keeps what was written.
struct ReplySheet: View {
    let conversation: ConversationModel
    @Bindable var draft: ReplyDraft
    let model: AppModel
    @Environment(\.dismiss) private var dismiss
    @FocusState private var isWriting: Bool
    @State private var source: PictureSource?
    /// How many chosen pictures are being made ready.
    @State private var preparing = 0

    private var drafts: ReplyDrafts { model.replyDrafts }

    private struct Contents: Equatable {
        let text: String
        let pictures: [ReplyPicture]
    }

    var body: some View {
        let counted = try? model.client.crossPostCount(dest: draft.place.dest.rawValue, text: draft.text.trimmed)
        let count = Int(counted?.count ?? 0)
        // A post answered from a list comes without the limit. Bluesky's is the same everywhere, and a server says its own later.
        let limit = draft.limit > 0 ? draft.limit : draft.place.dest == .bluesky ? Int(counted?.limit ?? 0) : 0
        let isTooLong = limit > 0 && count > limit
        Form {
            Section(draft.to.mine ? "To your post" : "To \(draft.to.name.isEmpty ? draft.to.handle : draft.to.name)") {
                Text(asked)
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
                Text(limit > 0 ? "\(count) / \(limit)" : "\(count) characters")
                    .font(.caption.monospacedDigit())
                    .foregroundStyle(isTooLong ? Palette.red : Palette.muted)
                if let problem = draft.problem { StatusNote(text: problem, isProblem: true) }
            } footer: {
                Text(about).font(.caption).foregroundStyle(Palette.muted)
            }
            .listRowBackground(Palette.sunk)
            pictures
        }
        .settingsForm()
        .notePicturePicker(source: $source) { data in
            preparing += 1
            Task {
                await drafts.attach(data, to: draft)
                preparing -= 1
            }
        }
        .formSheet(
            title: "Reply", state: FormSheetState(isSaving: draft.isSending),
            action: FormSheetAction(title: "Send", isEnabled: draft.hasContent && !isTooLong && preparing == 0, isRunning: draft.isSending) {
                Task { if await conversation.send(draft) { dismiss() } }
            }
        )
        .onAppear { isWriting = true }
        .task(id: Contents(text: draft.text, pictures: draft.pictures)) {
            // Waits for the next letter.
            try? await Task.sleep(for: .milliseconds(300))
            if !Task.isCancelled { drafts.save(draft) }
        }
        .onDisappear { drafts.save(draft) }
    }

    /// What is answered, in words.
    private var asked: AttributedString {
        guard draft.to.warning.isEmpty else { return AttributedString(draft.to.warning) }
        let words = SavedCopy.reply(draft.to.text).words
        return words.characters.isEmpty ? AttributedString("Picture") : words
    }

    private var pictures: some View {
        Section {
            ForEach($draft.pictures) { $picture in
                HStack(spacing: 12) {
                    DraftThumbnail(file: drafts.file(picture))
                    TextField("Description", text: $picture.about, prompt: Text("Description"), axis: .vertical)
                        .labelsHidden()
                        .lineLimit(1...3)
                    Menu {
                        Button("Remove", systemImage: "trash", role: .destructive) { drafts.detach(picture, from: draft) }
                    } label: {
                        Image(systemName: "ellipsis")
                            .foregroundStyle(Palette.muted)
                            .frame(minWidth: 32, minHeight: 44)
                            .contentShape(Rectangle())
                    }
                    .menuIndicator(.hidden)
                    .buttonStyle(.plain)
                    .fixedSize()
                    .accessibilityLabel("Picture options")
                }
                .disabled(draft.isSending)
            }
            PictureSourceMenu(source: $source) { Text("Add a picture") }
                .menuIndicator(.hidden)
                .fixedSize()
                .pillStyle()
                .disabled(draft.isSending || draft.pictures.count + preparing >= ReplyDraft.mostPictures)
        } footer: {
            Text("Up to \(ReplyDraft.mostPictures). A description is for people who can't see the picture.")
                .font(.caption).foregroundStyle(Palette.muted)
        }
        .listRowBackground(Palette.sunk)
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

/// A picture of a draft, in the box that a list's pictures have.
private struct DraftThumbnail: View {
    let file: URL
    @State private var image: CGImage?

    var body: some View {
        ThumbnailBox(image: image)
            .task(id: file) {
                let file = file
                image = await Task.detached { (try? Data(contentsOf: file)).flatMap(NotePictures.image) }.value
            }
    }
}
