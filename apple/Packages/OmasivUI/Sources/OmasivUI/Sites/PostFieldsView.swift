import OmasivKit
import SwiftUI

/// A post's fields, as its schema lists them, in the inspector (ADR 0179). Each change is saved with the text.
struct PostFieldsView: View {
    let draft: PostDraft

    var body: some View {
        Form {
            let listed = PostField.listed(draft.fields)
            if listed.isEmpty {
                Text("This collection has no other fields.").foregroundStyle(Palette.muted)
            }
            ForEach(listed, id: \.name) { field in
                if PostField.isEditable(field) {
                    control(field)
                } else {
                    LabeledContent(Self.label(field)) {
                        Text("Edited in a later version").foregroundStyle(Palette.muted)
                    }
                }
            }
        }
        .formStyle(.grouped)
        .scrollContentBackground(.hidden)
        .background(Palette.page.ignoresSafeArea())
    }

    static func label(_ field: FieldDefinition) -> String {
        let name = field.label.isEmpty ? field.name.prefix(1).uppercased() + field.name.dropFirst() : field.label
        return field.required ? name + " (required)" : name
    }

    @ViewBuilder
    private func control(_ field: FieldDefinition) -> some View {
        let label = Self.label(field)
        switch field.type {
        case "boolean":
            Toggle(label, isOn: Binding(get: { draft.values[field.name] as? Bool ?? false }, set: { draft.set(field.name, $0) }))
        case "number":
            TextField(
                label,
                value: Binding(
                    get: { (draft.values[field.name] as? NSNumber)?.doubleValue },
                    set: { draft.set(field.name, $0) }),
                format: .number)
        case "date", "datetime":
            if let date = PostField.date(draft.values[field.name]) {
                DatePicker(
                    label,
                    selection: Binding(get: { date }, set: { draft.set(field.name, PostField.dateValue($0, type: field.type)) }),
                    displayedComponents: field.type == "date" ? [.date] : [.date, .hourAndMinute])
            } else {
                LabeledContent(label) {
                    Button("Add") { draft.set(field.name, PostField.dateValue(Date(), type: field.type)) }
                }
            }
        case "select":
            Picker(
                label,
                selection: Binding(
                    get: { draft.values[field.name] as? String ?? "" },
                    set: { draft.set(field.name, $0.isEmpty ? nil : $0) })
            ) {
                Text("None").tag("")
                ForEach(field.options, id: \.self) { Text($0).tag($0) }
            }
        case "list":
            WordsField(label: label, initial: PostField.words(draft.values[field.name])) {
                draft.set(field.name, PostField.wordsValue($0))
            }
        case "text":
            TextField(
                label,
                text: Binding(get: { draft.values[field.name] as? String ?? "" }, set: { draft.set(field.name, $0) }),
                axis: .vertical)
            .lineLimit(2...8)
        default:
            TextField(
                label,
                text: Binding(get: { draft.values[field.name] as? String ?? "" }, set: { draft.set(field.name, $0) }))
        }
    }
}

/// A list of words typed as one line. It keeps what is typed, a trailing comma included, and saves the words.
private struct WordsField: View {
    let label: String
    let onChange: (String) -> Void
    @State private var text: String

    init(label: String, initial: String, onChange: @escaping (String) -> Void) {
        self.label = label
        self.onChange = onChange
        _text = State(initialValue: initial)
    }

    var body: some View {
        TextField(label, text: $text, prompt: Text("Separate with commas"))
            .onChange(of: text) { _, new in onChange(new) }
    }
}
