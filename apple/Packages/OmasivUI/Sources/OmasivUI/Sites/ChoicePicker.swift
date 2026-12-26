import OmasivKit
import SwiftUI

/// Chooses the post or the data record a field points at (ADR 0228): the list, a search, and a tap.
struct ChoicePicker: View {
    let choices: PostChoices
    let source: PostChoices.Source
    /// Values that can't be chosen: the post itself, and what the list has already.
    let taken: Set<String>
    let onPick: (String) -> Void

    @State private var words = ""
    @FocusState private var isSearching: Bool
    @Environment(\.dismiss) private var dismiss

    private var isPosts: Bool { if case .posts = source { true } else { false } }

    var body: some View {
        PickerSheet(title: isPosts ? "Choose a post" : "Choose one", prompt: isPosts ? "Search posts" : "Search",
            words: $words, isSearching: $isSearching
        ) {
            if let problem = choices.problems[source] {
                Section { StatusNote(text: problem, isProblem: true) }.listRowBackground(Palette.sunk)
            }
            if let found = choices.found[source] {
                let shown = PostChoice.matching(found.choices.filter { !taken.contains($0.value) }, words)
                Section {
                    if shown.isEmpty {
                        Text(words.trimmed.isEmpty ? "There is nothing to choose." : "Nothing matches.")
                            .foregroundStyle(Palette.muted)
                    }
                    ForEach(shown) { choice in
                        Button {
                            onPick(choice.value)
                            dismiss()
                        } label: {
                            PickerRow(title: choice.title, detail: choice.detail, mark: choice.mark)
                        }
                        .buttonStyle(.plain)
                    }
                } footer: {
                    if found.isPartial { Text("Only the newest posts are listed.") }
                }
                .listRowBackground(Palette.sunk)
            } else if choices.problems[source] == nil {
                Section { ProgressView().frame(maxWidth: .infinity) }.listRowBackground(Palette.sunk)
            }
        }
        .task { await choices.load(source) }
    }
}

/// A sheet with a search over a list to pick from.
struct PickerSheet<Rows: View>: View {
    let title: String
    let prompt: String
    @Binding var words: String
    let isSearching: FocusState<Bool>.Binding
    /// The search field goes while something of the list is open.
    var hasSearch = true
    @ViewBuilder let rows: () -> Rows

    var body: some View {
        VStack(spacing: 0) {
            if hasSearch {
                PanelSearchField(prompt: prompt, text: $words, isFocused: isSearching)
                    .padding(.horizontal, 20)
                    .padding(.top, 12)
            }
            Form { rows() }.settingsForm()
        }
        .background(Palette.page.ignoresSafeArea())
        #if os(macOS)
            .frame(height: 480)
        #endif
        .formSheet(title: title)
    }
}

/// A row of a picker: a title, what tells it from others, and a warning.
struct PickerRow: View {
    let title: String
    var detail = ""
    var mark = ""

    var body: some View {
        HStack(alignment: .firstTextBaseline, spacing: 8) {
            VStack(alignment: .leading, spacing: 2) {
                Text(title).foregroundStyle(Palette.text).lineLimit(2)
                if !detail.isEmpty { Text(detail).font(.footnote).foregroundStyle(Palette.muted).lineLimit(1) }
            }
            Spacer(minLength: 8)
            if !mark.isEmpty { Text(mark).font(.footnote).foregroundStyle(Palette.muted) }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .contentShape(Rectangle())
        .accessibilityElement(children: .combine)
    }
}

/// A field that points at one post or record: what it points at, with Change and Remove.
struct ChoiceRow: View {
    let label: String
    let field: FieldDefinition
    let value: String
    let choices: PostChoices?
    let onChoose: () -> Void
    let onRemove: () -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text(label).font(.footnote).foregroundStyle(Palette.muted)
            if value.isEmpty {
                Button(field.type == "relation" ? "Choose Post…" : "Choose…", action: onChoose)
            } else {
                let choice = choices?.choice(value, in: field) ?? PostChoice(value: value, title: value)
                PickerRow(title: choice.title, detail: choice.detail, mark: choice.mark)
                WrappingButtons {
                    Button("Change…", action: onChoose)
                    Button("Remove", role: .destructive, action: onRemove)
                }
            }
        }
        .pillStyle()
        .disabled(choices == nil)
        .padding(.vertical, 2)
    }
}
