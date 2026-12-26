import OmasivKit
import SwiftUI

/// The fields of a collection whose values are tags, categories or the like (ADR 0232).
enum TermFields {
    private static let names = ["tag", "categor", "topic", "series", "keyword", "genre", "label"]

    /// Lists of text, and single texts named as one. The likeliest is first.
    static func of(_ fields: [FieldDefinition]) -> [FieldDefinition] {
        let found = fields.filter {
            $0.type == "list" && ["", "string"].contains($0.of) || $0.type == "string" && isNamedAsOne($0)
        }
        return found.filter(isNamedAsOne) + found.filter { !isNamedAsOne($0) }
    }

    private static func isNamedAsOne(_ field: FieldDefinition) -> Bool {
        names.contains { field.name.localizedCaseInsensitiveContains($0) }
    }

    static func label(_ field: FieldDefinition) -> String { field.label.isEmpty ? field.name.capitalized : field.label }

    /// What the collection's button calls them.
    static func name(_ fields: [FieldDefinition]) -> String { of(fields).first.map(label) ?? "Tags" }

    static func title(_ fields: [FieldDefinition]) -> String { name(fields) + "…" }
}

/// A rename of one tag, or a merge of several, before it is made.
struct TermChange: Equatable {
    /// The tags that were picked.
    let picked: [String]
    var name: String

    init(_ picked: [Term]) {
        self.picked = picked.map(\.value)
        // A merge starts with the name most posts have.
        name = picked.max { $0.paths.count < $1.paths.count }?.value ?? ""
    }

    var to: String { name.trimmed }
    var from: [String] { picked.filter { $0 != to } }
    var isReady: Bool { !to.isEmpty && !from.isEmpty }

    func isMerge(in terms: [Term]) -> Bool { picked.count > 1 || terms.contains { $0.value == to && !picked.contains(to) } }

    /// How many posts change.
    func count(in terms: [Term]) -> Int {
        Set(terms.filter { from.contains($0.value) }.flatMap(\.paths)).count
    }

    /// What will happen, before it does.
    func summary(in terms: [Term]) -> String {
        guard isReady else { return "" }
        let old = from.map { "“\($0)”" }.formatted(.list(type: .or).locale(Locale(identifier: "en_US")))
        let start = terms.contains { $0.value == to } && !picked.contains(to) ? "“\(to)” already exists. " : ""
        return start + "\(Self.posts(count(in: terms))) will use “\(to)” instead of \(old), each in its own draft."
    }

    /// Tags to take the name of: the ones picked for a merge, else the others that have the words typed.
    func suggestions(in terms: [Term]) -> [Term] {
        if picked.count > 1 { return terms.filter { picked.contains($0.value) } }
        guard !to.isEmpty, !picked.contains(to) else { return [] }
        return Array(
            terms.filter { !picked.contains($0.value) && $0.value.localizedStandardContains(to) }.prefix(6))
    }

    static func posts(_ count: Int) -> String { count == 1 ? "1 post" : "\(count) posts" }

    static func matching(_ terms: [Term], _ words: String) -> [Term] {
        let words = words.trimmed
        return words.isEmpty ? terms : terms.filter { $0.value.localizedStandardContains(words) }
    }

    /// What the list leaves out.
    static func notes(_ list: TermList) -> [String] {
        var notes: [String] = []
        if list.unreadable > 0 {
            notes.append("\(posts(Int(list.unreadable))) couldn't be read, so the counts may be low.")
        }
        if list.truncated { notes.append("Only the collection's last 5,000 posts are counted and changed.") }
        return notes
    }
}

/// A collection's tags: how many posts have each, with Rename and Merge (ADR 0232). One sheet that goes from the list to
/// the change and back, the same on every device.
struct TermsSheet: View {
    let model: AppModel
    let site: Site
    let collection: String
    let fields: [FieldDefinition]

    @State private var field: String
    @State private var list: TermList?
    @State private var words = ""
    @State private var isSelecting = false
    @State private var selection: Set<String> = []
    /// The change being written; nil at the list.
    @State private var change: TermChange?
    /// What happened to each post, when some could not be changed.
    @State private var outcomes: [BulkOutcome]?
    @State private var done: String?
    @State private var problem: String?
    @State private var busy = false
    @FocusState private var isSearching: Bool
    @FocusState private var isNaming: Bool
    @Environment(\.dismiss) private var dismiss

    init(model: AppModel, site: Site, collection: String, fields: [FieldDefinition]) {
        self.model = model
        self.site = site
        self.collection = collection
        self.fields = TermFields.of(fields)
        _field = State(initialValue: TermFields.of(fields).first?.name ?? "")
    }

    private var terms: [Term] { list?.terms ?? [] }
    private var shown: [Term] { TermChange.matching(terms, words) }

    var body: some View {
        VStack(spacing: 0) {
            if change == nil, outcomes == nil, !terms.isEmpty {
                PanelSearchField(prompt: "Search", text: $words, isFocused: $isSearching)
                    .padding(.horizontal, 20)
                    .padding(.top, 12)
            }
            Form {
                Group {
                    if let outcomes {
                        BulkResults(outcomes: outcomes)
                    } else if change != nil {
                        changeForm
                    } else {
                        listForm
                    }
                    if let problem { Section { StatusNote(text: problem, isProblem: true) } }
                }
                .listRowBackground(Palette.sunk)
            }
            .settingsForm()
        }
        .background(Palette.page.ignoresSafeArea())
        #if os(macOS)
            .frame(height: 480)
        #endif
        .disabled(busy)
        .formSheet(
            title: title, state: FormSheetState(hasInput: change != nil, isSaving: busy), closeTitle: closeTitle,
            onClose: close, action: action)
        .task(id: field) { await load() }
    }

    // MARK: The sheet's bar

    private var title: String {
        if outcomes != nil { return "Not All Posts Changed" }
        if let change { return change.isMerge(in: terms) ? "Merge" : "Rename" }
        if isSelecting { return selection.isEmpty ? "Select" : "\(selection.count) Selected" }
        return fields.first { $0.name == field }.map(TermFields.label) ?? "Tags"
    }

    private var closeTitle: String { change != nil && outcomes == nil || isSelecting ? "Cancel" : "Done" }

    /// Goes back a step; from the list, closes.
    private func close() {
        problem = nil
        if outcomes != nil {
            outcomes = nil
        } else if change != nil {
            change = nil
        } else if isSelecting {
            isSelecting = false
            selection = []
        } else {
            dismiss()
        }
    }

    private var action: FormSheetAction? {
        guard outcomes == nil else { return nil }
        if let change {
            return FormSheetAction(
                title: change.isMerge(in: terms) ? "Merge" : "Rename", isEnabled: change.isReady, isRunning: busy
            ) { Task { await run(change) } }
        }
        guard isSelecting else { return nil }
        return FormSheetAction(title: "Merge…", isEnabled: selection.count > 1) {
            begin(terms.filter { selection.contains($0.value) })
        }
    }

    // MARK: The list

    @ViewBuilder
    private var listForm: some View {
        if fields.count > 1 {
            Section {
                Picker(
                    "Field",
                    selection: Binding(
                        get: { field },
                        set: {
                            field = $0
                            // The last field's tags must not be changed under the new one's name.
                            list = nil
                            done = nil
                            words = ""
                        })
                ) {
                    ForEach(fields, id: \.name) { Text(TermFields.label($0)).tag($0.name) }
                }
                .disabled(isSelecting)
            }
        }
        if let done { Section { StatusNote(text: done) } }
        if let list {
            Section {
                if terms.isEmpty {
                    Text("No post has any yet.").foregroundStyle(Palette.muted)
                } else if shown.isEmpty {
                    Text("Nothing matches “\(words.trimmed)”.").foregroundStyle(Palette.muted)
                }
                ForEach(shown, id: \.value) { row($0) }
            } header: {
                if terms.count > 1, !isSelecting {
                    HStack {
                        Spacer()
                        Button("Select") {
                            isSelecting = true
                            done = nil
                        }
                        .pillStyle()
                    }
                }
            } footer: {
                VStack(alignment: .leading, spacing: 4) {
                    ForEach(TermChange.notes(list), id: \.self) { Text($0) }
                }
            }
        } else if problem == nil {
            Section { ProgressView().frame(maxWidth: .infinity) }
        }
    }

    /// A tag: a tap renames it, or picks it while selecting.
    private func row(_ term: Term) -> some View {
        let isPicked = selection.contains(term.value)
        return Button {
            if !isSelecting {
                begin([term])
            } else if isPicked {
                selection.remove(term.value)
            } else {
                selection.insert(term.value)
            }
        } label: {
            HStack(spacing: 12) {
                if isSelecting {
                    Image(systemName: isPicked ? "checkmark.circle.fill" : "circle")
                        .foregroundStyle(isPicked ? Palette.accent : Palette.muted)
                        .imageScale(.large)
                        .accessibilityHidden(true)
                }
                PickerRow(title: term.value, mark: TermChange.posts(term.paths.count))
                if !isSelecting {
                    Image(systemName: "chevron.forward")
                        .font(.footnote.weight(.semibold))
                        .foregroundStyle(Palette.muted)
                        .accessibilityHidden(true)
                }
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityHint(isSelecting ? "" : "Renames it")
        .accessibilityAddTraits(isPicked ? .isSelected : [])
    }

    // MARK: The change

    @ViewBuilder
    private var changeForm: some View {
        if let change {
            Section {
                TextField("Name", text: Binding(get: { self.change?.name ?? "" }, set: { self.change?.name = $0 }))
                    .focused($isNaming)
                    .autocorrectionDisabled()
                    #if os(iOS)
                        .textInputAutocapitalization(.never)
                    #endif
            } header: {
                Text(change.picked.count == 1 ? "Rename “\(change.picked[0])”" : "Merge \(change.picked.count) Into")
            } footer: {
                Text(change.summary(in: terms))
            }
            let suggestions = change.suggestions(in: terms)
            if !suggestions.isEmpty {
                Section(change.picked.count == 1 ? "Or Merge Into" : "Selected") {
                    ForEach(suggestions, id: \.value) { term in
                        Button {
                            self.change?.name = term.value
                        } label: {
                            HStack(spacing: 12) {
                                PickerRow(title: term.value, mark: TermChange.posts(term.paths.count))
                                Image(systemName: "checkmark")
                                    .foregroundStyle(Palette.accent)
                                    .opacity(term.value == change.to ? 1 : 0)
                                    .accessibilityHidden(true)
                            }
                            .contentShape(Rectangle())
                        }
                        .buttonStyle(.plain)
                        .accessibilityAddTraits(term.value == change.to ? .isSelected : [])
                    }
                }
            }
        }
    }

    private func begin(_ picked: [Term]) {
        done = nil
        problem = nil
        change = TermChange(picked)
        isNaming = picked.count == 1
    }

    private func run(_ made: TermChange) async {
        guard !busy, made.isReady else { return }
        busy = true
        problem = nil
        defer { busy = false }
        do {
            let all = try await model.client.changeTerms(
                site, collection: collection, field: field, from: made.from, to: made.to,
                author: SitePostView.author(of: site, in: model))
            let changed = all.filter { $0.result == "done" }.count
            if changed < all.count { outcomes = all }
            done = changed == 0 ? nil : "\(TermChange.posts(changed)) changed to “\(made.to)”, in drafts. Publish them to change the site."
            change = nil
            isSelecting = false
            selection = []
            words = ""
        } catch {
            problem = AppModel.describe(error)
        }
        // Some posts may have changed before a failure.
        await load()
    }

    private func load() async {
        let asked = field
        if list == nil || change == nil && !busy { problem = nil }
        do {
            let found = try await model.client.terms(site, collection: collection, field: asked)
            if asked == field, !Task.isCancelled { list = found }
        } catch {
            if asked == field, !Task.isCancelled {
                list = nil
                problem = AppModel.describe(error)
            }
        }
    }
}
