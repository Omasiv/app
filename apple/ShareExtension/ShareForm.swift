import OmasivInbox
import SwiftUI

/// What is shared, what it becomes, and a place for a note. It uses the system's colours, because the app's palette comes with the core.
struct ShareForm: View {
    let items: [NSExtensionItem]
    let onDone: () -> Void
    let onCancel: () -> Void

    @State private var shared: SharedContent?
    @State private var choice: Choice?
    /// The files among what is shared, copied while the sheet is open.
    @State private var staged: StagedFiles?
    @State private var sites: [SharedSite] = []
    @State private var site: UUID?
    @State private var note = ""
    @State private var problem: String?

    /// What the share becomes: something in the Library, or files on a site (ADR 0262).
    private enum Choice: Hashable {
        case library(SharedItem.Kind)
        case site

        var name: String {
            switch self {
            case .library(let kind): kind.name
            case .site: "Files to a site"
            }
        }
    }

    var body: some View {
        content.task { await read() }
    }

    private func read() async {
        let read = await SharedContent.read(items)
        if FileInbox.hasFiles(items) {
            if let inbox = FileInbox.shared() {
                do {
                    let files = try await inbox.stage(items)
                    // The sheet was closed while the files were copied.
                    guard !Task.isCancelled else { return inbox.discard(files) }
                    staged = files
                    sites = inbox.sites()
                    if sites.count == 1 { site = sites.first?.id }
                } catch {
                    problem = "The files couldn't be read: \(error.localizedDescription)"
                }
            } else {
                problem = Self.noFolder
            }
        }
        choice = read.start.map(Choice.library) ?? (staged == nil ? nil : .site)
        shared = read
    }

    private static let noFolder = "This can't be handed to Omasiv, because this build has no shared folder."

    #if os(macOS)
        private var content: some View {
            VStack(alignment: .leading, spacing: 14) {
                Text("Save to Omasiv").font(.headline)
                content(of: shared)
                if choices.count > 1 { picker.pickerStyle(.radioGroup) }
                if case .library = choice { noteField.textFieldStyle(.roundedBorder) }
                if choice == .site {
                    if !sites.isEmpty { sitePicker.pickerStyle(.radioGroup) }
                    Text(whereFilesGo).font(.subheadline).foregroundStyle(.secondary)
                        .fixedSize(horizontal: false, vertical: true)
                }
                trouble
                HStack {
                    Spacer()
                    Button("Cancel", action: cancel).keyboardShortcut(.cancelAction)
                    Button("Save", action: save)
                        .keyboardShortcut(.defaultAction)
                        .buttonStyle(.borderedProminent)
                        .disabled(!canSave)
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
                    if case .library = choice { Section { noteField } }
                    if choice == .site {
                        Section {
                            if !sites.isEmpty { sitePicker.pickerStyle(.inline) }
                        } header: {
                            if !sites.isEmpty { Text("Add to") }
                        } footer: {
                            Text(whereFilesGo)
                        }
                    }
                    trouble
                }
                .navigationTitle("Save to Omasiv")
                .navigationBarTitleDisplayMode(.inline)
                .toolbar {
                    ToolbarItem(placement: .cancellationAction) { Button("Cancel", action: cancel) }
                    ToolbarItem(placement: .confirmationAction) {
                        Button("Save", systemImage: "checkmark", action: save).disabled(!canSave)
                    }
                }
            }
        }
    #endif

    private var choices: [Choice] {
        (shared?.choices ?? []).map(Choice.library) + (staged == nil ? [] : [.site])
    }

    private var canSave: Bool {
        switch choice {
        case .library: true
        case .site: site != nil && staged?.files.isEmpty == false
        case nil: false
        }
    }

    private var whereFilesGo: String {
        sites.isEmpty
            ? "Open Omasiv and add a site first. Then share this again."
            : "The files go on the published site the next time you open Omasiv."
    }

    private var sitePicker: some View {
        Picker("Add to", selection: $site) {
            ForEach(sites) { Text($0.name).tag(Optional($0.id)) }
        }
        .labelsHidden()
    }

    @ViewBuilder
    private func content(of shared: SharedContent?) -> some View {
        if choice == .site, let staged {
            VStack(alignment: .leading, spacing: 4) {
                Text(staged.files.isEmpty ? "There is nothing here that a site can take." : staged.summary)
                    .fontWeight(.semibold).lineLimit(3)
                ForEach(staged.notes, id: \.self) {
                    Text($0).font(.subheadline).foregroundStyle(.secondary).fixedSize(horizontal: false, vertical: true)
                }
            }
            .accessibilityElement(children: .combine)
        } else if let shared, choice != nil {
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
            Text("There is nothing here that Omasiv can save.").foregroundStyle(.secondary)
        } else {
            ProgressView()
        }
    }

    private var picker: some View {
        Picker("Save as", selection: $choice) {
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

    private func cancel() {
        if let staged { FileInbox.shared()?.discard(staged) }
        onCancel()
    }

    private func save() {
        do {
            switch choice {
            case .library(let kind): guard try saveToLibrary(kind) else { return }
            case .site: guard try saveToSite() else { return }
            case nil: return
            }
            onDone()
        } catch {
            problem = "This was not saved: \(error.localizedDescription)"
        }
    }

    private func saveToLibrary(_ kind: SharedItem.Kind) throws -> Bool {
        guard let shared, let item = SharedItem(kind, of: shared, note: note) else { return false }
        guard let inbox = ShareInbox.shared() else {
            problem = Self.noFolder
            return false
        }
        try inbox.add(item)
        if let staged { FileInbox.shared()?.discard(staged) }
        return true
    }

    private func saveToSite() throws -> Bool {
        guard let staged, let site = sites.first(where: { $0.id == site }), let inbox = FileInbox.shared() else {
            return false
        }
        try inbox.add(staged, to: site)
        return true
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
