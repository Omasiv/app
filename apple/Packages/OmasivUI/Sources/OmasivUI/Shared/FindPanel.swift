import OmasivEditor
import SwiftUI

/// Find and replace in an open text (ADR 0281): in the post's sidebar, or at the right of a note and of a single file. The
/// phone has the system's, by the keyboard.
struct FindPanel: View {
    let editor: MarkdownEditorController
    let text: String
    /// What the matches before the first heading are under.
    let title: String
    /// Leaves the preview, so that a match can be shown.
    var showText: () -> Void = {}
    /// Closes a panel that is there only for this. Nil in the sidebar, which has other views.
    var onClose: (() -> Void)?

    /// What the user chose last, for the next text too.
    @AppStorage("find.replaces") private var replaces = false
    @AppStorage("find.options") private var options = 0
    @FocusState private var isFinding: Bool
    @FocusState private var isReplacing: Bool

    private var search: TextSearch { editor.search }

    var body: some View {
        @Bindable var search = search
        VStack(alignment: .leading, spacing: 8) {
            VStack(alignment: .leading, spacing: 8) {
                HStack(spacing: 4) {
                    modeMenu
                    Spacer(minLength: 0)
                    configureMenu
                    if let onClose {
                        Button("Close Find", systemImage: "xmark", action: onClose)
                            .labelStyle(.iconOnly).flatIconStyle().help("Close Find")
                    }
                }
                PanelSearchField(prompt: "Find in the text", text: $search.query, isFocused: $isFinding)
                    .onSubmit {
                        step(1)
                        isFinding = true
                    }
                    // A plain Return is the field's own.
                    .onKeyPress(keys: [.return]) { press in
                        guard press.modifiers.contains(.shift) else { return .ignored }
                        step(-1)
                        return .handled
                    }
                if replaces {
                    PanelSearchField(
                        prompt: "Replace with", text: $search.replacement, isFocused: $isReplacing, symbol: "arrow.right",
                        clearLabel: "Clear the new words"
                    )
                    .onSubmit {
                        replace()
                        isReplacing = true
                    }
                    // Side by side and as wide as the fields, or one under the other for large letters.
                    ViewThatFits(in: .horizontal) {
                        HStack(spacing: 8) { replaceButtons }
                        VStack(spacing: 8) { replaceButtons }
                    }
                    .pillStyle()
                    .disabled(search.matches.isEmpty)
                }
                HStack(spacing: 4) {
                    Text(count).font(.footnote).monospacedDigit().foregroundStyle(Palette.muted)
                    Spacer(minLength: 0)
                    Group {
                        Button("Previous Match", systemImage: "arrow.up") { step(-1) }.help("The match before (⇧↩)")
                        Button("Next Match", systemImage: "arrow.down") { step(1) }.help("The next match (↩)")
                    }
                    .labelStyle(.iconOnly)
                    .flatIconStyle()
                    .disabled(search.matches.isEmpty)
                }
            }
            .padding(.horizontal, 12)
            results
        }
        .onKeyPress(.escape) {
            leave()
            return .handled
        }
        #if os(macOS)
            .onExitCommand(perform: leave)
        #endif
        .onAppear {
            search.options = TextSearch.Options(rawValue: options)
            if !search.isOn { search.open() }
        }
        .onChange(of: options) { search.options = TextSearch.Options(rawValue: options) }
        .onDisappear { search.close() }
        // The preview has no text to look in.
        .onChange(of: search.query) { if !search.query.isEmpty { showText() } }
        .task(id: search.asked) { isFinding = true }
    }

    /// The panel's title, which is also the choice between its two sizes.
    private var modeMenu: some View {
        Menu {
            Picker("Find", selection: $replaces) {
                Text("Find").tag(false)
                Text("Find and Replace").tag(true)
            }
            .pickerStyle(.inline)
            .labelsHidden()
        } label: {
            HStack(spacing: 4) {
                Text(replaces ? "Find and Replace" : "Find").font(.headline).foregroundStyle(Palette.text).lineLimit(1)
                Image(systemName: "chevron.down").font(.caption.weight(.semibold)).foregroundStyle(Palette.muted)
                    .accessibilityHidden(true)
            }
            .contentShape(Rectangle())
        }
        .menuStyle(.button)
        .buttonStyle(.plain)
        .menuIndicator(.hidden)
        .accessibilityAddTraits(.isHeader)
    }

    private var configureMenu: some View {
        let isExpression = TextSearch.Options(rawValue: options).contains(.expression)
        return Menu("How to Find", systemImage: "slider.horizontal.3") {
            Picker("What is typed", selection: has(.expression)) {
                Text("Text").tag(false)
                Text("Regular Expression").tag(true)
            }
            .pickerStyle(.inline)
            .labelsHidden()
            Divider()
            Toggle("Match Case", isOn: has(.matchCase))
            // An expression says these itself.
            Group {
                Toggle("Ignore Accents (ä = a)", isOn: hasNot(.matchAccents))
                Toggle("Include Partial Matches", isOn: hasNot(.wholeWords))
            }
            .disabled(isExpression)
        }
        .menuStyle(.button)
        .labelStyle(.iconOnly)
        .flatIconStyle()
        .menuIndicator(.hidden)
        .help("How to find")
    }

    private func has(_ option: TextSearch.Options) -> Binding<Bool> {
        Binding(get: { TextSearch.Options(rawValue: options).contains(option) }) { isOn in
            var now = TextSearch.Options(rawValue: options)
            if isOn { now.insert(option) } else { now.remove(option) }
            options = now.rawValue
        }
    }

    private func hasNot(_ option: TextSearch.Options) -> Binding<Bool> {
        let has = has(option)
        return Binding(get: { !has.wrappedValue }, set: { has.wrappedValue = !$0 })
    }

    @ViewBuilder
    private var replaceButtons: some View {
        Button(action: replace) { Text("Replace").frame(maxWidth: .infinity) }
        Button {
            showText()
            search.replaceAll()
        } label: {
            Text("Replace All").frame(maxWidth: .infinity)
        }
    }

    private var count: String {
        guard !search.query.isEmpty else { return "" }
        switch search.problem {
        case .notAnExpression?: return "Not a complete expression"
        case .tooSlow?: return "This expression takes too long"
        case nil: break
        }
        guard let current = search.current else { return "No results" }
        return "\(current + 1) of \(search.matches.count)"
    }

    private func step(_ by: Int) {
        showText()
        search.move(by: by)
    }

    private func replace() {
        showText()
        search.replace()
    }

    private func leave() {
        showText()
        search.returnToText()
        onClose?()
    }

    private var results: some View {
        let groups = FindResults.groups(search.matches, in: text, title: title)
        return ScrollViewReader { list in
            // Without a selection of its own: in the sidebar, a list whose selection changes closes the page beside it.
            List {
                ForEach(groups) { group in
                    Section(group.title) {
                        ForEach(group.matches, id: \.self) { index in
                            let isCurrent = index == search.current
                            Button {
                                showText()
                                search.go(to: index)
                            } label: {
                                Text(FindResults.snippet(search.matches, at: index, in: text))
                                    .font(.callout)
                                    .foregroundStyle(Palette.muted)
                                    .lineLimit(2)
                                    .frame(maxWidth: .infinity, alignment: .leading)
                                    .padding(.horizontal, 8)
                                    .padding(.vertical, 6)
                                    .background {
                                        if isCurrent {
                                            RoundedRectangle(cornerRadius: 8).fill(Palette.accent.opacity(0.18))
                                        }
                                    }
                                    .contentShape(Rectangle())
                            }
                            .buttonStyle(.plain)
                            .accessibilityAddTraits(isCurrent ? .isSelected : [])
                            .id(index)
                        }
                    }
                }
            }
            .onChange(of: search.current) { _, now in if let now { list.scrollTo(now) } }
        }
    }
}

/// The matches as the list shows them: under the heading each is under, with a few words around it.
enum FindResults {
    struct Group: Identifiable, Equatable {
        /// Where its heading starts; -1 before the first one.
        let id: Int
        let title: String
        /// Places in the search's matches.
        var matches: [Int]
    }

    static func groups(_ matches: [NSRange], in text: String, title: String) -> [Group] {
        guard !matches.isEmpty else { return [] }
        var headings: [(start: Int, title: String)] = [(-1, title)]
        var found = PostOutline.headings(text)[...]
        var (line, at) = (1, 0)
        let whole = text as NSString
        while let next = found.first {
            while line < next.line, at < whole.length {
                at = NSMaxRange(whole.lineRange(for: NSRange(location: at, length: 0)))
                line += 1
            }
            headings.append((at, next.title))
            found.removeFirst()
        }
        var groups: [Group] = []
        var heading = 0
        for (index, match) in matches.enumerated() {
            while heading + 1 < headings.count, headings[heading + 1].start <= match.location { heading += 1 }
            let (start, title) = headings[heading]
            if groups.last?.id == start {
                groups[groups.count - 1].matches.append(index)
            } else {
                groups.append(Group(id: start, title: title, matches: [index]))
            }
        }
        return groups
    }

    /// The match in bold, with the start of its line or the few words before it.
    @MainActor
    static func snippet(_ matches: [NSRange], at index: Int, in text: String) -> AttributedString {
        let whole = text as NSString
        // The text can be a moment ahead of the matches.
        guard matches.indices.contains(index), NSMaxRange(matches[index]) <= whole.length else { return "" }
        let match = matches[index]
        let line = whole.lineRange(for: match)
        var start = line.location
        if match.location - start > 28 {
            start = match.location - 24
            // From a whole word, where there is one.
            let space = whole.range(of: " ", range: NSRange(location: start, length: match.location - start))
            if space.location != NSNotFound { start = NSMaxRange(space) }
            start = whole.rangeOfComposedCharacterSequence(at: start).location
        }
        var end = min(NSMaxRange(line), NSMaxRange(match) + 100)
        if end < NSMaxRange(line) { end = whole.rangeOfComposedCharacterSequence(at: end).location }
        end = max(end, NSMaxRange(match))
        let before = whole.substring(with: NSRange(location: start, length: match.location - start))
        let after = whole.substring(with: NSRange(location: NSMaxRange(match), length: end - NSMaxRange(match)))
        var words = AttributedString(whole.substring(with: match))
        words.inlinePresentationIntent = .stronglyEmphasized
        words.foregroundColor = Palette.text
        return AttributedString(start > line.location ? "…" + before : String(before.drop(while: \.isWhitespace))) + words
            + AttributedString(after.trimmingCharacters(in: .newlines))
    }
}
