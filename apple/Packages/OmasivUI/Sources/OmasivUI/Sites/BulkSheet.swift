import OmasivKit
import SwiftUI

/// What to do to the selected posts (ADR 0183).
enum BulkKind: String, Identifiable {
    case tag, set, move, delete
    var id: Self { self }
}

/// The bulk changes as buttons, for the capsule at the foot of the table or the list.
struct BulkButtons: View {
    @Binding var bulk: BulkKind?
    let fields: [FieldDefinition]
    /// There is another collection to move to.
    let canMove: Bool
    let crossPost: () -> Void

    var body: some View {
        button("Tag…", "tag", .tag).disabled(!fields.contains { $0.type == "list" })
        button("Set Field…", "slider.horizontal.3", .set).disabled(BulkSheet.settable(fields).isEmpty)
        button("Move…", "folder", .move).disabled(!canMove)
        Button(action: crossPost) { Label("Cross-Post…", systemImage: "paperplane") }
        button("Delete…", "trash", .delete)
    }

    private func button(_ title: String, _ symbol: String, _ kind: BulkKind) -> some View {
        Button(role: kind == .delete ? .destructive : nil) {
            bulk = kind
        } label: {
            Label(title, systemImage: symbol)
        }
    }
}

/// The dialog for one change to many posts, as Pressroom's bulk flow had it: what to change, then what happened to
/// each post. The core does the work, each post in its own draft.
struct BulkSheet: View {
    let kind: BulkKind
    let refs: [EntryRef]
    let fields: [FieldDefinition]
    /// The collections a post can move to.
    let collections: [Collection]
    let run: (BulkAction) async throws -> [BulkOutcome]
    let onDone: () -> Void

    @State private var field = ""
    @State private var value = ""
    @State private var target = ""
    @State private var busy = false
    @State private var outcomes: [BulkOutcome]?
    @State private var problem: String?
    @Environment(\.dismiss) private var dismiss

    /// The fields a set can write one value to.
    static func settable(_ fields: [FieldDefinition]) -> [FieldDefinition] {
        fields.filter { ["string", "text", "number", "boolean", "date", "datetime", "select"].contains($0.type) && $0.name != "title" }
    }

    private var choices: [FieldDefinition] {
        kind == .tag ? fields.filter { $0.type == "list" && $0.of != "object" } : Self.settable(fields)
    }
    private var chosen: FieldDefinition? { choices.first { $0.name == field } }
    private var count: String { refs.count == 1 ? "1 post" : "\(refs.count) posts" }

    private var title: String {
        switch kind {
        case .tag: "Tag \(count)"
        case .set: "Set a Field on \(count)"
        case .move: "Move \(count)"
        case .delete: "Delete \(count)?"
        }
    }

    private var action: BulkAction? {
        switch kind {
        case .tag, .set:
            guard chosen != nil, !value.trimmed.isEmpty else { return nil }
            return BulkAction(kind: kind.rawValue, field: field, value: value.trimmed, collection: "")
        case .move:
            return target.isEmpty ? nil : BulkAction(kind: "move", field: "", value: "", collection: target)
        case .delete:
            return BulkAction(kind: "delete", field: "", value: "", collection: "")
        }
    }

    var body: some View {
        Form {
            Group {
                if let outcomes {
                    BulkResults(outcomes: outcomes)
                } else {
                    form
                }
                if let problem {
                    Section { Text(problem).foregroundStyle(Palette.red) }
                }
            }
            .listRowBackground(Palette.sunk)
        }
        .settingsForm()
        .disabled(busy)
        .formSheet(
            title: title, state: sheetState, closeTitle: outcomes == nil ? "Cancel" : "Done",
            onClose: closeAction, action: sheetAction)
        .onAppear {
            field = choices.first?.name ?? ""
            value = startingValue
            target = collections.first?.name ?? ""
        }
    }

    /// Once it has run, closing also reloads the table.
    private var closeAction: (() -> Void)? {
        guard outcomes != nil else { return nil }
        return { finish() }
    }

    private var sheetState: FormSheetState {
        FormSheetState(hasInput: outcomes == nil && !value.isEmpty && value != startingValue, isSaving: busy)
    }

    /// The main action until it has run; after that only Done.
    private var sheetAction: FormSheetAction? {
        guard outcomes == nil else { return nil }
        let verb: String
        switch kind {
        case .tag: verb = "Tag"
        case .set: verb = "Set"
        case .move: verb = "Move"
        case .delete: verb = "Delete"
        }
        return FormSheetAction(title: verb, isEnabled: action != nil, isRunning: busy) { Task { await go() } }
    }

    @ViewBuilder
    private var form: some View {
        switch kind {
        case .tag, .set:
            Section {
                Picker("Field", selection: $field) {
                    ForEach(choices, id: \.name) { Text($0.label.isEmpty ? $0.name : $0.label).tag($0.name) }
                }
                .onChange(of: field) { value = startingValue }
                valueInput
            } footer: {
                Text(kind == .tag ? "Added to each post that doesn't have it yet." : "Replaces the field's value on each post.")
            }
        case .move:
            Section {
                Picker("Collection", selection: $target) {
                    ForEach(collections, id: \.name) { Text($0.label.isEmpty ? $0.name : $0.label).tag($0.name) }
                }
            } footer: {
                Text("Each post moves in its own draft, keeping its name.")
            }
        case .delete:
            Section {
                Text("Each post is deleted in its own draft. Publish the drafts to take them off the site.")
                    .foregroundStyle(Palette.text)
            }
        }
    }

    /// A choice of values starts on its first; typed text starts empty.
    private var startingValue: String {
        guard kind == .set, let chosen else { return "" }
        if chosen.type == "boolean" { return "true" }
        return chosen.options.first ?? ""
    }

    @ViewBuilder
    private var valueInput: some View {
        if kind == .set, chosen?.type == "boolean" {
            Picker("Value", selection: $value) {
                Text("True").tag("true")
                Text("False").tag("false")
            }
        } else if kind == .set, let options = chosen?.options, !options.isEmpty {
            Picker("Value", selection: $value) {
                ForEach(options, id: \.self) { Text($0).tag($0) }
            }
        } else {
            TextField("Value", text: $value, prompt: Text(chosen?.type == "date" ? "YYYY-MM-DD" : "Value"))
        }
    }

    private func go() async {
        guard let action else { return }
        busy = true
        problem = nil
        defer { busy = false }
        do {
            outcomes = try await run(action)
        } catch {
            problem = AppModel.describe(error)
        }
    }

    private func finish() {
        onDone()
        dismiss()
    }
}

/// How it went: a count of each result, then each post that was skipped or failed, with why.
struct BulkResults: View {
    let outcomes: [BulkOutcome]

    var body: some View {
        let done = outcomes.filter { $0.result == "done" }.count
        let skipped = outcomes.filter { $0.result == "skipped" }.count
        let failed = outcomes.filter { $0.result == "failed" }.count
        Section {
            Text("\(done) done · \(skipped) skipped · \(failed) failed").foregroundStyle(Palette.text).monospacedDigit()
        }
        let notDone = outcomes.filter { $0.result != "done" }
        if !notDone.isEmpty {
            Section("Not changed") {
                ForEach(notDone, id: \.path) { o in
                    VStack(alignment: .leading, spacing: 2) {
                        Text(o.title).foregroundStyle(Palette.text)
                        Text(o.detail).font(.footnote).foregroundStyle(o.result == "failed" ? Palette.red : Palette.muted)
                    }
                }
            }
        }
    }
}
