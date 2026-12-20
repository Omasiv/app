import OmasivInbox
import SwiftUI

/// The link, and a place for a note. It uses the system's colours, because the app's palette comes with the core.
struct ShareForm: View {
    let items: [NSExtensionItem]
    let onDone: () -> Void
    let onCancel: () -> Void

    @State private var page: SharedPage?
    @State private var isRead = false
    @State private var note = ""
    @State private var problem: String?

    var body: some View {
        content
            .task {
                page = await SharedPage.read(items)
                isRead = true
            }
    }

    #if os(macOS)
        private var content: some View {
            VStack(alignment: .leading, spacing: 14) {
                Text("Save to Library").font(.headline)
                link
                if page != nil { noteField.textFieldStyle(.roundedBorder) }
                trouble
                HStack {
                    Spacer()
                    Button("Cancel", action: onCancel).keyboardShortcut(.cancelAction)
                    Button("Save", action: save)
                        .keyboardShortcut(.defaultAction)
                        .buttonStyle(.borderedProminent)
                        .disabled(page == nil)
                }
                .buttonBorderShape(.capsule)
            }
            .padding(20)
        }
    #else
        private var content: some View {
            NavigationStack {
                Form {
                    Section { link }
                    if page != nil { Section { noteField } }
                    trouble
                }
                .navigationTitle("Save to Library")
                .navigationBarTitleDisplayMode(.inline)
                .toolbar {
                    ToolbarItem(placement: .cancellationAction) { Button("Cancel", action: onCancel) }
                    ToolbarItem(placement: .confirmationAction) {
                        Button("Save", systemImage: "checkmark", action: save).disabled(page == nil)
                    }
                }
            }
        }
    #endif

    @ViewBuilder
    private var link: some View {
        if let page {
            VStack(alignment: .leading, spacing: 4) {
                Text(page.title.isEmpty ? page.url.absoluteString : page.title).fontWeight(.semibold).lineLimit(3)
                Text(page.url.host() ?? "").font(.subheadline).foregroundStyle(.secondary)
            }
            .accessibilityElement(children: .combine)
        } else if isRead {
            Text("There is no link here to save.").foregroundStyle(.secondary)
        } else {
            ProgressView()
        }
    }

    private var noteField: some View {
        TextField("Note", text: $note, prompt: Text("Why you keep it (optional)"), axis: .vertical)
            .labelsHidden()
            .lineLimit(2...6)
    }

    @ViewBuilder
    private var trouble: some View {
        if let problem { Text(problem).foregroundStyle(.red) }
    }

    private func save() {
        guard let page, let link = SharedLink(url: page.url, title: page.title, note: note) else { return }
        guard let inbox = LinkInbox.shared() else {
            problem = "The link can't be handed to Omasiv, because this build has no shared folder."
            return
        }
        do {
            try inbox.add(link)
            onDone()
        } catch {
            problem = "The link was not saved: \(error.localizedDescription)"
        }
    }
}
