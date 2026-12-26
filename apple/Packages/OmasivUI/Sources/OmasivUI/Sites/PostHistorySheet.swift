import OmasivKit
import SwiftUI

/// A post's published changes, newest first. One opens in the same sheet, as the post was or as what changed since, and
/// can be restored to the draft (ADR 0222).
struct PostHistorySheet: View {
    enum Mode: String, CaseIterable, Identifiable {
        case version = "This version"
        case changes = "Changes since"
        var id: Self { self }
    }

    let model: AppModel
    let site: Site
    /// The post as it was opened.
    let entry: Entry
    /// The post being edited; nil when it is only read, and so not restored.
    let draft: PostDraft?
    let author: (name: String, email: String)
    let onRestored: () -> Void

    @Environment(\.dismiss) private var dismiss
    @State private var history: History?
    @State private var problem: String?
    @State private var viewing: Revision?
    @State private var old: Entry?
    @State private var mode = Mode.version
    @State private var changed: (fields: [PostChanges.Field], lines: [PostChanges.Line])?
    @State private var confirming = false
    @State private var busy = false

    private var path: String { draft?.path ?? entry.ref.path }

    var body: some View {
        Group {
            if let viewing { version(viewing) } else { list }
        }
        #if os(macOS)
            .frame(height: 480)
        #endif
        .formSheet(
            title: viewing.map(Self.when) ?? "History", state: FormSheetState(isSaving: busy),
            closeTitle: viewing == nil ? "Done" : "History", onClose: close, action: restoreAction)
        .alert("Replace your unpublished changes?", isPresented: $confirming) {
            Button("Restore", role: .destructive) { Task { await restore() } }
            Button("Cancel", role: .cancel) {}
        } message: {
            Text("This version takes the place of your draft.")
        }
        .task { await load() }
        .task(id: viewing?.rev) { await open() }
    }

    // MARK: The list

    private var list: some View {
        Form {
            Group {
                if let problem {
                    Section { Text(problem).foregroundStyle(Palette.red) }
                }
                if let history {
                    if history.revisions.isEmpty {
                        Section { Text("Not published yet").foregroundStyle(Palette.muted) }
                    } else {
                        Section {
                            ForEach(history.revisions, id: \.rev) { row($0, isCurrent: $0 == history.revisions.first) }
                        } footer: {
                            Text(
                                history.more
                                    ? "Published versions, as of the last sync. Older ones aren't shown."
                                    : "Published versions, as of the last sync."
                            )
                            .foregroundStyle(Palette.muted)
                        }
                    }
                } else if problem == nil {
                    Section { ProgressView().frame(maxWidth: .infinity) }
                }
            }
            .listRowBackground(Palette.sunk)
        }
        .settingsForm()
    }

    private func row(_ revision: Revision, isCurrent: Bool) -> some View {
        Button {
            problem = nil
            mode = .version
            viewing = revision
        } label: {
            HStack(spacing: 12) {
                VStack(alignment: .leading, spacing: 3) {
                    Text(Self.when(revision)).foregroundStyle(Palette.text)
                    Text("\(Self.summary(revision)) · \(revision.author)")
                        .font(.footnote)
                        .foregroundStyle(Palette.muted)
                        .lineLimit(2)
                }
                Spacer(minLength: 8)
                if isCurrent { Text("Current").font(.footnote).foregroundStyle(Palette.muted) }
                Image(systemName: "chevron.forward")
                    .font(.footnote.weight(.semibold))
                    .foregroundStyle(Palette.muted)
                    .accessibilityHidden(true)
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
    }

    static func when(_ revision: Revision) -> String {
        guard let date = try? Date(revision.when, strategy: .iso8601) else { return revision.when }
        return date.formatted(date: .abbreviated, time: .shortened)
    }

    /// A commit message's first line.
    static func summary(_ revision: Revision) -> String {
        revision.message.split(separator: "\n").first.map(String.init) ?? ""
    }

    // MARK: One version

    private func version(_ revision: Revision) -> some View {
        VStack(spacing: 0) {
            PillSegments(title: "View", options: Mode.allCases, label: \.rawValue, selection: $mode)
                .padding(.horizontal, 16)
                .padding(.vertical, 8)
            if let problem {
                Text(problem)
                    .foregroundStyle(Palette.red)
                    .padding(.horizontal, 20)
                    .padding(.vertical, 8)
            }
            if let old {
                switch mode {
                case .version:
                    NotePreview(
                        note: NoteContent(body: SitePostView.withTitle(old)), isScratchpad: false,
                        reading: model.appearance.reading, onOpen: { _ in })
                case .changes: changes
                }
            } else if problem == nil {
                ProgressView().frame(maxWidth: .infinity, maxHeight: .infinity)
            } else {
                Spacer()
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(Palette.page.ignoresSafeArea())
    }

    private var changes: some View {
        ScrollView {
            LazyVStack(alignment: .leading, spacing: 2) {
                if let changed {
                    if changed.fields.isEmpty, changed.lines.isEmpty {
                        Text("Nothing has changed since this version").foregroundStyle(Palette.muted)
                    }
                    ForEach(changed.fields) { field in
                        Text(field.name).font(.footnote).foregroundStyle(Palette.muted).padding(.top, 6)
                        if !field.was.isEmpty { line(field.was, mark: "−", tint: Palette.red, spoken: "Removed") }
                        if !field.now.isEmpty { line(field.now, mark: "+", tint: .green, spoken: "Added") }
                    }
                    if !changed.fields.isEmpty, !changed.lines.isEmpty {
                        Text("Text").font(.footnote).foregroundStyle(Palette.muted).padding(.top, 6)
                    }
                    ForEach(Array(changed.lines.enumerated()), id: \.offset) { _, change in
                        switch change {
                        case .same(let text): line(text, mark: "", tint: nil, spoken: "")
                        case .added(let text): line(text, mark: "+", tint: .green, spoken: "Added")
                        case .removed(let text): line(text, mark: "−", tint: Palette.red, spoken: "Removed")
                        case .gap(let count):
                            Text(count == 1 ? "1 unchanged line" : "\(count) unchanged lines")
                                .font(.footnote)
                                .foregroundStyle(Palette.muted)
                                .padding(.vertical, 4)
                        }
                    }
                } else {
                    ProgressView().frame(maxWidth: .infinity)
                }
            }
            .padding(.horizontal, 20)
            .padding(.vertical, 8)
        }
    }

    private func line(_ text: String, mark: String, tint: Color?, spoken: String) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: 8) {
            Text(mark).monospaced().foregroundStyle(Palette.muted).frame(width: 12)
            Text(text.isEmpty ? " " : text)
                .foregroundStyle(Palette.text)
                .textSelection(.enabled)
                .frame(maxWidth: .infinity, alignment: .leading)
        }
        .padding(.horizontal, 8)
        .padding(.vertical, 3)
        .background((tint ?? .clear).opacity(0.15), in: RoundedRectangle(cornerRadius: 6))
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(spoken.isEmpty ? text : "\(spoken): \(text)")
    }

    // MARK: Actions

    private var close: () -> Void {
        {
            guard viewing != nil else { return dismiss() }
            viewing = nil
            problem = nil
        }
    }

    private var restoreAction: FormSheetAction? {
        guard viewing != nil, let draft else { return nil }
        return FormSheetAction(title: "Restore", isEnabled: old != nil, isRunning: busy) {
            if draft.hasChanges { confirming = true } else { Task { await restore() } }
        }
    }

    private func load() async {
        do {
            history = try await model.client.entryHistory(site, collection: entry.ref.collection, path: path)
        } catch {
            problem = AppModel.describe(error)
        }
    }

    private func open() async {
        old = nil
        changed = nil
        guard let viewing else { return }
        do {
            let was = try await model.client.entry(site, collection: entry.ref.collection, path: path, at: viewing.rev)
            guard !Task.isCancelled else { return }
            old = was
            var values = draft?.values ?? SitePostView.fields(entry)
            if let title = draft?.title { values["title"] = title }
            let fields = PostChanges.fields(from: SitePostView.fields(was), to: values)
            let text = draft?.text ?? entry.body
            // A long post takes a moment to compare.
            let lines = await Task.detached { PostChanges.lines(from: was.body, to: text) }.value
            if !Task.isCancelled { changed = (fields, lines) }
        } catch {
            if !Task.isCancelled { problem = AppModel.describe(error) }
        }
    }

    private func restore() async {
        guard let viewing, let draft else { return }
        busy = true
        problem = nil
        defer { busy = false }
        do {
            try await draft.write { path, base in
                try await model.client.restoreEntry(
                    site, collection: entry.ref.collection, path: path, rev: viewing.rev, base: base, author: author
                ).rev
            }
            onRestored()
            dismiss()
        } catch {
            problem = AppModel.describe(error)
        }
    }
}
