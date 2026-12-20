import OmasivInbox
import SwiftUI

/// What is shared, what it becomes, and a place for a note. It uses the system's colours, because the app's palette comes with the core.
struct ShareForm: View {
    let items: [NSExtensionItem]
    let onDone: () -> Void
    let onCancel: () -> Void

    @State private var shared: SharedContent?
    @State private var kind: SharedItem.Kind?
    @State private var note = ""
    @State private var problem: String?

    var body: some View {
        content
            .task {
                let read = await SharedContent.read(items)
                kind = read.start
                shared = read
            }
    }

    #if os(macOS)
        private var content: some View {
            VStack(alignment: .leading, spacing: 14) {
                Text("Save to Omasiv").font(.headline)
                content(of: shared)
                if choices.count > 1 { picker.pickerStyle(.radioGroup) }
                if kind != nil { noteField.textFieldStyle(.roundedBorder) }
                trouble
                HStack {
                    Spacer()
                    Button("Cancel", action: onCancel).keyboardShortcut(.cancelAction)
                    Button("Save", action: save)
                        .keyboardShortcut(.defaultAction)
                        .buttonStyle(.borderedProminent)
                        .disabled(kind == nil)
                }
                .buttonBorderShape(.capsule)
            }
            .padding(20)
        }
    #else
        private var content: some View {
            NavigationStack {
                Form {
                    Section { content(of: shared) }
                    if choices.count > 1 { Section { picker.pickerStyle(.inline) } }
                    if kind != nil { Section { noteField } }
                    trouble
                }
                .navigationTitle("Save to Omasiv")
                .navigationBarTitleDisplayMode(.inline)
                .toolbar {
                    ToolbarItem(placement: .cancellationAction) { Button("Cancel", action: onCancel) }
                    ToolbarItem(placement: .confirmationAction) {
                        Button("Save", systemImage: "checkmark", action: save).disabled(kind == nil)
                    }
                }
            }
        }
    #endif

    private var choices: [SharedItem.Kind] { shared?.choices ?? [] }

    @ViewBuilder
    private func content(of shared: SharedContent?) -> some View {
        if let shared, kind != nil {
            VStack(alignment: .leading, spacing: 4) {
                if !shared.text.isEmpty { Text(shared.text).lineLimit(5) }
                if let url = shared.url {
                    if shared.text.isEmpty {
                        Text(shared.title.isEmpty ? url.absoluteString : shared.title)
                            .fontWeight(.semibold).lineLimit(3)
                    }
                    Text(url.host() ?? "").font(.subheadline).foregroundStyle(.secondary)
                }
            }
            .accessibilityElement(children: .combine)
        } else if shared != nil {
            Text("There is no link or text here to save.").foregroundStyle(.secondary)
        } else {
            ProgressView()
        }
    }

    private var picker: some View {
        Picker("Save as", selection: $kind) {
            ForEach(choices, id: \.self) { Text($0.name).tag(Optional($0)) }
        }
        .labelsHidden()
    }

    private var noteField: some View {
        TextField("Note", text: $note, prompt: Text("Add a note (optional)"), axis: .vertical)
            .labelsHidden()
            .lineLimit(2...6)
    }

    @ViewBuilder
    private var trouble: some View {
        if let problem { Text(problem).foregroundStyle(.red) }
    }

    private func save() {
        guard let shared, let kind, let item = SharedItem(kind, of: shared, note: note) else { return }
        guard let inbox = ShareInbox.shared() else {
            problem = "This can't be handed to Omasiv, because this build has no shared folder."
            return
        }
        do {
            try inbox.add(item)
            onDone()
        } catch {
            problem = "This was not saved: \(error.localizedDescription)"
        }
    }
}

extension SharedItem.Kind {
    fileprivate var name: String {
        switch self {
        case .quote: "Quote"
        case .note: "New note"
        case .scratchpad: "Scratchpad"
        case .link: "Link only"
        }
    }
}
