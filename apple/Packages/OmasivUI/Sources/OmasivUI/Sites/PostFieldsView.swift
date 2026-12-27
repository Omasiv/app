import OmasivKit
import SwiftUI

/// A post's fields in the inspector, as Pressroom's field pane had them (ADR 0179). Text has its label above it, a
/// list of words, pictures or records (ADR 0248) and an object open on their own page, a picture is shown (ADR 0227), a post or data
/// record is chosen from a list (ADR 0228), and a field the app can't edit yet shows its value. Each change is saved with the text.
struct PostFieldsView: View {
    let draft: PostDraft
    let pictures: PostMedia?
    let choices: PostChoices?
    /// What to know about a data file, above its fields.
    var notes: [String] = []
    /// Where the picture, post or record being chosen goes.
    @State private var choosing: FieldSlot?
    /// The pages open inside the inspector, outermost first; empty is the post's own fields. They are shown in place,
    /// with a back row, as Pressroom's pane did: a navigation stack in here takes over the post's own and pops it.
    @State private var trail: [FieldRoute] = []

    var body: some View {
        Form {
            if let route = trail.last, let field = route.field(in: draft.fields) {
                Section {
                    Button {
                        trail.removeLast()
                    } label: {
                        Label(trail.count > 1 ? title(trail[trail.count - 2]) : "Fields",
                              systemImage: "chevron.backward")
                    }
                }
                .listRowBackground(Palette.sunk)
                if let index = route.index {
                    fieldRows(field.fields, at: route.path + [route.name, "\(index)"], title: title(route))
                } else if PostField.isRecords(field) {
                    FieldListSection(
                        draft: draft, field: field, path: route.path, title: FieldRows.name(field), noun: "Item",
                        onOpen: { trail.append(route.record($0)) }
                    ) { record, index in
                        OpenRow(label: PostField.recordTitle(record, fields: field.fields, index: index), value: "") {
                            trail.append(route.record(index))
                        }
                    }
                } else if PostField.isWords(field) {
                    WordsSection(draft: draft, field: field, path: route.path, choices: choices)
                } else if PostField.isPictures(field) {
                    FieldListSection(
                        draft: draft, field: field, path: route.path, title: FieldRows.name(field), noun: "Picture",
                        canChoose: pictures != nil, onChoose: { choosing = $0 }
                    ) { value, _ in FieldPicture(address: PostField.text(value), pictures: pictures, isSmall: true) }
                } else if PostField.isChoices(field) {
                    FieldListSection(
                        draft: draft, field: field, path: route.path, title: FieldRows.name(field),
                        noun: field.of == "relation" ? "Post" : "Record", canChoose: choices != nil,
                        onChoose: { choosing = $0 }
                    ) { item, _ in
                        let value = PostField.text(item)
                        let choice = choices?.choice(value, in: field) ?? PostChoice(value: value, title: value)
                        PickerRow(title: choice.title, detail: choice.detail, mark: choice.mark)
                    }
                } else {
                    fieldRows(field.fields, at: route.path + [field.name], title: FieldRows.name(field))
                }
            } else {
                let listed = PostField.listed(draft.fields, isData: draft.isData)
                let others = PostField.others(draft.values, fields: draft.fields, isData: draft.isData)
                if !notes.isEmpty {
                    Section { ForEach(notes, id: \.self) { StatusNote(text: $0) } }.listRowBackground(Palette.sunk)
                }
                Section("Fields") {
                    if listed.isEmpty && others.isEmpty {
                        Text(
                            draft.file == nil
                                ? "This collection has no fields to edit." : "No fields to edit were found in this file.")
                            .foregroundStyle(Palette.muted)
                    }
                    FieldRows(
                        draft: draft, fields: listed, path: [], pictures: pictures, choices: choices,
                        onOpen: { trail.append($0) }, onChoose: { choosing = $0 })
                }
                .listRowBackground(Palette.sunk)
                if !others.isEmpty {
                    Section("Other Fields") {
                        ForEach(others, id: \.self) { key in
                            Caption(key) { Text(PostField.text(draft.values[key])).foregroundStyle(Palette.text) }
                        }
                    }
                    .listRowBackground(Palette.sunk)
                }
            }
        }
        .fieldsForm()
        .task { if PostField.hasPictures(draft.fields) { await pictures?.load() } }
        .task { await choices?.load(for: draft.fields) }
        // On the form: a row that scrolls away would close it.
        .sheet(item: $choosing) { slot in
            if let source = PostChoices.Source(slot.field) {
                if let choices {
                    ChoicePicker(choices: choices, source: source, taken: taken(slot)) { put($0, in: slot) }
                }
            } else if let pictures {
                PicturePicker(pictures: pictures, target: slot.field.media) { put($0.url, in: slot) }
            }
        }
    }

    /// The fields of an object or a record, on a page of their own.
    private func fieldRows(_ fields: [FieldDefinition], at path: [String], title: String) -> some View {
        Section(title) {
            FieldRows(
                draft: draft, fields: fields, path: path, pictures: pictures, choices: choices,
                onOpen: { trail.append($0) }, onChoose: { choosing = $0 })
        }
        // Another object's rows are not these: a text row keeps what was typed in it.
        .id(path)
        .listRowBackground(Palette.sunk)
    }

    /// A page's name: its field's, or its record's.
    private func title(_ route: FieldRoute) -> String {
        let field = route.field(in: draft.fields)
        guard let index = route.index else { return FieldRows.name(field) }
        let record = PostField.object(draft.values, at: route.path + [route.name, "\(index)"])
        return PostField.recordTitle(record, fields: field?.fields ?? [], index: index)
    }

    private func value(_ slot: FieldSlot) -> Any? { PostField.object(draft.values, at: slot.path)[slot.field.name] }

    private func put(_ chosen: String, in slot: FieldSlot) {
        draft.set(in: slot.path, slot.field.name, slot.value(value(slot), with: chosen))
    }

    /// A post does not point at itself, and a list has each one once.
    private func taken(_ slot: FieldSlot) -> Set<String> {
        Set((value(slot) as? [Any] ?? []).map { PostField.text($0) } + [draft.path])
    }
}

/// A field opened on its own page: an object, or a list, at a path of object names. A record's number follows the name
/// of its list in a path.
struct FieldRoute: Hashable {
    let path: [String]
    let name: String
    /// The record of the list that is open; nil for the field itself.
    var index: Int?

    func record(_ index: Int) -> FieldRoute { FieldRoute(path: path, name: name, index: index) }

    /// The field, found by walking down the objects of the path.
    func field(in fields: [FieldDefinition]) -> FieldDefinition? {
        var current = fields
        var isInRecords = false
        for name in path {
            // A record has its list's fields, whichever one it is.
            if isInRecords {
                isInRecords = false
                continue
            }
            guard let next = current.first(where: { $0.name == name }) else { return nil }
            current = next.fields
            isInRecords = PostField.isRecords(next)
        }
        return current.first { $0.name == name }
    }
}

/// One row for each field, with the control for its type.
private struct FieldRows: View {
    let draft: PostDraft
    let fields: [FieldDefinition]
    /// The object names above these fields; empty for the post's own.
    let path: [String]
    let pictures: PostMedia?
    let choices: PostChoices?
    /// Opens an object or a list on its own page.
    let onOpen: (FieldRoute) -> Void
    let onChoose: (FieldSlot) -> Void

    static func name(_ field: FieldDefinition?) -> String {
        guard let field else { return "Back" }
        return field.label.isEmpty ? field.name.prefix(1).uppercased() + field.name.dropFirst() : field.label
    }

    private var values: [String: Any] { PostField.object(draft.values, at: path) }

    private func set(_ name: String, _ value: Any?) { draft.set(in: path, name, value) }

    var body: some View {
        ForEach(fields, id: \.name) { row($0) }
    }

    @ViewBuilder
    private func row(_ field: FieldDefinition) -> some View {
        let name = Self.name(field) + (field.required ? " *" : "")
        let value = values[field.name]
        if path.isEmpty, let lock = draft.lock(field.name) {
            fixed(name, value, why: lock)
        } else if PostField.isRecords(field) {
            let count = (value as? [Any])?.count ?? 0
            OpenRow(label: name, value: count == 0 ? "None" : count == 1 ? "1 item" : "\(count) items") {
                onOpen(FieldRoute(path: path, name: field.name))
            }
        } else if PostField.isObject(field) {
            let count = (value as? [String: Any])?.count ?? 0
            OpenRow(label: name, value: count == 0 ? "Not set" : count == 1 ? "1 field" : "\(count) fields") {
                onOpen(FieldRoute(path: path, name: field.name))
            }
        } else if PostField.isWords(field) {
            let words = PostField.text(value)
            OpenRow(label: name, value: words.isEmpty ? "Not set" : words) {
                onOpen(FieldRoute(path: path, name: field.name))
            }
        } else if PostField.isPictures(field) {
            let count = (value as? [Any])?.count ?? 0
            OpenRow(label: name, value: count == 0 ? "None" : count == 1 ? "1 picture" : "\(count) pictures") {
                onOpen(FieldRoute(path: path, name: field.name))
            }
        } else if field.type == "image" {
            PictureRow(
                label: name, address: PostField.text(value), pictures: pictures,
                onChoose: { onChoose(FieldSlot(field: field, path: path)) }, onRemove: { set(field.name, nil) })
        } else if PostField.isChoices(field) {
            let chosen = value as? [Any] ?? []
            let first = chosen.first.map { PostField.text($0) }.map { choices?.choice($0, in: field).title ?? $0 }
            OpenRow(label: name, value: chosen.count > 1 ? "\(chosen.count) chosen" : first ?? "None") {
                onOpen(FieldRoute(path: path, name: field.name))
            }
        } else if PostField.isChoice(field) {
            ChoiceRow(
                label: name, field: field, value: PostField.text(value), choices: choices,
                onChoose: { onChoose(FieldSlot(field: field, path: path)) }, onRemove: { set(field.name, nil) })
        } else if !PostField.isEditable(field) {
            fixed(name, value, why: "Not editable in the app yet.")
        } else {
            switch field.type {
            case "boolean":
                Toggle(Self.name(field), isOn: Binding(get: { value as? Bool ?? false }, set: { set(field.name, $0) }))
            case "select":
                let current = value as? String ?? ""
                let options = field.options + (current.isEmpty || field.options.contains(current) ? [] : [current])
                Picker(name, selection: Binding(get: { current }, set: { set(field.name, $0.isEmpty ? nil : $0) })) {
                    Text("None").tag("")
                    // A value the schema doesn't list stays shown, and can be replaced.
                    ForEach(options, id: \.self) { Text($0).tag($0) }
                }
            case "date", "datetime":
                if let text = value as? String, !text.isEmpty, PostField.date(text) == nil {
                    // Not a date the picker can hold: kept as written, in a text field.
                    TextRow(label: name, initial: text) { set(field.name, $0.isEmpty ? nil : $0) }
                } else {
                    DateRow(label: name, type: field.type, value: PostField.date(value)) { set(field.name, $0) }
                }
            case "number":
                TextRow(label: name, initial: (value as? NSNumber)?.stringValue ?? "", isNumber: true) { text in
                    set(field.name, PostField.number(text))
                }
            default:
                TextRow(
                    label: name, initial: value as? String ?? "",
                    isLong: field.type == "text" || field.type == "markdown",
                    choices: choices, source: choices?.shared(of: field, at: path)
                ) { set(field.name, $0.isEmpty ? draft.emptied("") : $0) }
            }
        }
    }

    /// A value that is shown and not edited, and why.
    private func fixed(_ name: String, _ value: Any?, why: String) -> some View {
        Caption(name) {
            let text = PostField.text(value)
            Text(text.isEmpty ? "Not set" : text).foregroundStyle(text.isEmpty ? Palette.muted : Palette.text)
            if !why.isEmpty { Text(why).font(.footnote).foregroundStyle(Palette.muted) }
        }
    }
}

/// A label above what it names, as Pressroom's field rows were.
private struct Caption<Content: View>: View {
    let label: String
    let content: Content

    init(_ label: String, @ViewBuilder content: () -> Content) {
        self.label = label
        self.content = content()
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            Text(label).font(.footnote).foregroundStyle(Palette.muted)
            content
        }
        .padding(.vertical, 2)
        .accessibilityElement(children: .combine)
    }
}

/// Text under its label. It keeps what is typed, as it is typed, and saves it.
private struct TextRow: View {
    let label: String
    let isLong: Bool
    let isNumber: Bool
    let choices: PostChoices?
    /// Where the values that other posts have come from; nil when none are offered.
    let source: PostChoices.Source?
    let onChange: (String) -> Void
    @State private var text: String
    @FocusState private var isTyping: Bool

    init(
        label: String, initial: String, isLong: Bool = false, isNumber: Bool = false,
        choices: PostChoices? = nil, source: PostChoices.Source? = nil, onChange: @escaping (String) -> Void
    ) {
        self.label = label
        self.isLong = isLong
        self.isNumber = isNumber
        self.choices = choices
        self.source = source
        self.onChange = onChange
        _text = State(initialValue: initial)
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            Text(label).font(.footnote).foregroundStyle(Palette.muted)
            HStack(spacing: 8) {
                Group {
                    if isLong {
                        TextField(label, text: $text, axis: .vertical).lineLimit(2...10)
                    } else {
                        TextField(label, text: $text)
                    }
                }
                .labelsHidden()
                .focused($isTyping)
                .foregroundStyle(Palette.text)
                #if os(iOS)
                    .keyboardType(isNumber ? .decimalPad : .default)
                #endif
                if let source { usedValues(source) }
            }
        }
        .padding(.vertical, 2)
        .onChange(of: text) { _, new in onChange(new) }
        // Not with the post: the core opens every post of the collection for it (ADR 0249).
        .task(id: isTyping) {
            if isTyping, let source, choices?.found[source] == nil { await choices?.load(source) }
        }
    }

    /// What other posts have here. It keeps its room, so nothing moves when it comes.
    private func usedValues(_ source: PostChoices.Source) -> some View {
        let offered = PostChoices.offered(choices?.found[source]?.choices ?? [], typing: text)
        let problem = choices?.problems[source]
        let isShown = !offered.isEmpty || problem != nil
        return Menu {
            if let problem { Text(problem) }
            Section("Used in this collection") {
                ForEach(offered) { choice in Button(choice.title) { text = choice.value } }
            }
        } label: {
            Image(systemName: "chevron.up.chevron.down")
                .font(.footnote.weight(.semibold))
                .foregroundStyle(Palette.muted)
                .frame(minWidth: 28, minHeight: 28)
                .contentShape(Rectangle())
        }
        .menuIndicator(.hidden)
        .buttonStyle(.plain)
        .fixedSize()
        .opacity(isShown ? 1 : 0)
        .disabled(!isShown)
        .accessibilityHidden(!isShown)
        .accessibilityLabel("Values used in this collection")
        .help("Values used in this collection")
    }
}

/// A date: the system's compact picker with Clear, or Set Date when there is none, so today is never shown as if it
/// were the value.
private struct DateRow: View {
    let label: String
    let type: String
    let value: Date?
    let onChange: (String?) -> Void

    var body: some View {
        LabeledContent(label) {
            HStack(spacing: 12) {
                if let value {
                    Button("Clear") { onChange(nil) }.buttonStyle(.borderless)
                    DatePicker(
                        label,
                        selection: Binding(get: { value }, set: { onChange(PostField.dateValue($0, type: type)) }),
                        displayedComponents: type == "date" ? [.date] : [.date, .hourAndMinute]
                    )
                    .labelsHidden()
                } else {
                    Button("Set Date") { onChange(PostField.dateValue(Date(), type: type)) }.buttonStyle(.borderless)
                }
            }
        }
    }
}

/// A row that opens a page in the inspector: its name, what it holds, and a chevron.
private struct OpenRow: View {
    let label: String
    let value: String
    let open: () -> Void

    var body: some View {
        Button(action: open) {
            HStack(spacing: 8) {
                Text(label).foregroundStyle(Palette.text)
                Spacer(minLength: 8)
                Text(value).foregroundStyle(Palette.muted).lineLimit(1)
                Image(systemName: "chevron.right").font(.footnote.weight(.semibold)).foregroundStyle(Palette.muted)
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
    }
}

/// A list of words on its own page: each one can be removed, and new ones added at the foot, typed or from the words the
/// collection's posts have (ADR 0249).
private struct WordsSection: View {
    let draft: PostDraft
    let field: FieldDefinition
    let path: [String]
    let choices: PostChoices?
    @State private var adding = ""

    private var source: PostChoices.Source? { choices?.words(of: field, at: path) }
    private var used: [PostChoice] { source.flatMap { choices?.found[$0]?.choices } ?? [] }

    private var words: [String] {
        (PostField.object(draft.values, at: path)[field.name] as? [Any] ?? []).map { "\($0)" }
    }

    private func save(_ words: [String]) { draft.set(in: path, field.name, words.isEmpty ? draft.emptied([String]()) : words) }

    var body: some View {
        Section {
            ForEach(Array(words.enumerated()), id: \.offset) { _, word in Text(word) }
                .onDelete { offsets in
                    var next = words
                    next.remove(atOffsets: offsets)
                    save(next)
                }
            TextField("Add", text: $adding)
                .submitLabel(.done)
                .onSubmit { add(adding) }
                // On one row: on the section it would run for each of them.
                .task(id: source) { if let source { await choices?.load(source) } }
        } header: {
            Text(FieldRows.name(field))
        } footer: {
            Text("Swipe a word to remove it.")
        }
        .listRowBackground(Palette.sunk)
        // Under the field, so what comes in moves nothing above it.
        let offered = PostChoices.offered(used, having: words, typing: adding)
        if let source, let problem = choices?.problems[source] {
            Section { StatusNote(text: problem, isProblem: true) }.listRowBackground(Palette.sunk)
        } else if !offered.isEmpty {
            Section("Used in this collection") {
                ForEach(offered) { word in
                    Button {
                        add(PostChoices.completing(adding, with: word.value))
                    } label: {
                        PickerRow(title: word.title, mark: word.mark)
                    }
                    .buttonStyle(.plain)
                    .accessibilityHint("Adds it")
                }
            }
            .listRowBackground(Palette.sunk)
        }
    }

    private func add(_ line: String) {
        let next = PostChoices.adding(line, to: words, used: used)
        guard next != words else { return }
        save(next)
        adding = ""
    }
}

extension View {
    /// The inspector's forms: the app's settings forms, as every other form in the app is.
    fileprivate func fieldsForm() -> some View {
        settingsForm()
            .foregroundStyle(Palette.text)
            .tint(Palette.accent)
    }
}
