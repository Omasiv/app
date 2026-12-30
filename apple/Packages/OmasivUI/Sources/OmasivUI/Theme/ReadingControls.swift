import SwiftUI

/// The choice of theme, in the settings and in the reading controls.
struct ThemeSegments: View {
    let model: AppModel
    /// What went wrong, or nil once a change was saved.
    let onResult: (String?) -> Void

    var body: some View {
        PillSegments(
            title: "Theme", options: ThemeMode.allCases, label: \.title,
            selection: Binding(
                get: { model.appearance.theme },
                set: { theme in onResult(AppModel.problem { try model.setTheme(theme) }) }))
    }
}

extension AppModel {
    /// Runs a change, and says what went wrong.
    static func problem(_ change: () throws -> Void) -> String? {
        do {
            try change()
            return nil
        } catch {
            return describe(error)
        }
    }
}

/// The size, font, spacing and width of the text the user reads, as rows (ADR 0134).
struct ReadingOptions: View {
    let model: AppModel
    @State private var problem: String?
    @Environment(\.layoutTarget) private var layoutTarget

    private var style: ReadingStyle { model.appearance.reading }

    var body: some View {
        size
        row("Font") { segments("Font", ReadingStyle.Typeface.allCases, \.title, \.typeface) }
        row("Line spacing") { segments("Line spacing", ReadingStyle.Spacing.allCases, \.title, \.spacing) }
        if ReadingStyle.offersWidth(layoutTarget) {
            row("Line width") { segments("Line width", ReadingStyle.Width.allCases, \.title, \.width) }
        }
        if style != ReadingStyle() {
            Button("Reset reading options") { problem = AppModel.problem { try model.resetReading() } }
                .rowActionStyle()
        }
        if let problem { Text(problem).foregroundStyle(Palette.red) }
    }

    private var size: some View {
        HStack(spacing: 12) {
            Text("Text size")
            Spacer(minLength: 0)
            HStack(spacing: 12) {
                step(-1, "textformat.size.smaller", isEnabled: style.canShrink)
                HStack(spacing: 5) {
                    ForEach(ReadingStyle.sizes, id: \.self) { step in
                        Circle()
                            .fill(step <= style.size ? Palette.accent : Palette.line)
                            .frame(width: 6, height: 6)
                    }
                }
                step(1, "textformat.size.larger", isEnabled: style.canGrow)
            }
        }
        .accessibilityElement(children: .ignore)
        .accessibilityLabel("Text size")
        .accessibilityValue(style.percent)
        .accessibilityAdjustableAction { direction in
            switch direction {
            case .increment: resize(1)
            case .decrement: resize(-1)
            @unknown default: break
            }
        }
    }

    private func step(_ steps: Int, _ symbol: String, isEnabled: Bool) -> some View {
        Button {
            resize(steps)
        } label: {
            Image(systemName: symbol).frame(minWidth: 24, minHeight: 20)
        }
        .pillStyle()
        .disabled(!isEnabled)
    }

    private func resize(_ steps: Int) { change { $0.resize(by: steps) } }

    @ViewBuilder
    private func row(_ title: String, @ViewBuilder control: () -> some View) -> some View {
        #if os(macOS)
            LabeledContent(title) { control().fixedSize() }
        #else
            VStack(alignment: .leading, spacing: 8) {
                Text(title).accessibilityHidden(true)
                control()
            }
            .padding(.vertical, 2)
        #endif
    }

    private func segments<Value: Hashable & Identifiable>(
        _ title: String, _ options: [Value], _ label: @escaping (Value) -> String,
        _ field: WritableKeyPath<ReadingStyle, Value>
    ) -> some View {
        PillSegments(
            title: title, options: options, label: label,
            selection: Binding(get: { style[keyPath: field] }, set: { new in change { $0[keyPath: field] = new } }))
    }

    private func change(_ edit: (inout ReadingStyle) -> Void) {
        var new = style
        edit(&new)
        problem = AppModel.problem { try model.setReading(new) }
    }
}

/// The "Aa" button for a toolbar. The iPhone, the Duo and the iPad have a menu that stays open while the user tries things. A
/// Mac menu closes after every choice, so the Mac has a popover.
struct ReadingButton: View {
    let model: AppModel
    /// Told why a change was not saved, where the button is in another menu, which can show no alert of its own.
    var onProblem: ((String) -> Void)? = nil
    #if os(macOS)
        @State private var isOpen = false
    #else
        @State private var problem: String?
        @Environment(\.layoutTarget) private var layoutTarget
    #endif

    var body: some View {
        #if os(macOS)
            Button {
                isOpen = true
            } label: {
                label
            }
            .help("Reading options")
            .popover(isPresented: $isOpen) {
                ReadingControls(model: model).frame(width: 400, height: 440)
            }
        #else
            Menu {
                menu
            } label: {
                label
            }
            .menuActionDismissBehavior(.disabled)
            // The order stays when the menu opens upwards, so a choice is always in the same place.
            .menuOrder(.fixed)
            .alert(
                "The change was not saved",
                isPresented: Binding(get: { problem != nil }, set: { if !$0 { problem = nil } })
            ) {
            } message: {
                Text(problem ?? "")
            }
        #endif
    }

    private var label: some View { Label("Reading options", systemImage: "textformat.size") }

    #if os(iOS)
        private var style: ReadingStyle { model.appearance.reading }

        @ViewBuilder
        private var menu: some View {
            Section("Text size: \(style.percent)") {
                ControlGroup {
                    Button("Smaller", systemImage: "textformat.size.smaller") { change { $0.resize(by: -1) } }
                        .disabled(!style.canShrink)
                    Button("Larger", systemImage: "textformat.size.larger") { change { $0.resize(by: 1) } }
                        .disabled(!style.canGrow)
                }
            }
            Section {
                picker("Font", "textformat", ReadingStyle.Typeface.allCases, \.title, option(\.typeface))
                picker(
                    "Line spacing", "arrow.up.and.down.text.horizontal", ReadingStyle.Spacing.allCases, \.title,
                    option(\.spacing))
                if ReadingStyle.offersWidth(layoutTarget) {
                    picker(
                        "Line width", "arrow.left.and.right.text.vertical", ReadingStyle.Width.allCases, \.title,
                        option(\.width))
                }
                if style != ReadingStyle() {
                    Button("Reset reading options", systemImage: "arrow.counterclockwise") {
                        note(AppModel.problem { try model.resetReading() })
                    }
                }
            }
            Section("Whole app") {
                picker(
                    "Theme", "circle.lefthalf.filled", ThemeMode.allCases, \.title,
                    Binding(
                        get: { model.appearance.theme },
                        set: { new in note(AppModel.problem { try model.setTheme(new) }) }))
                picker(
                    "Palette", "paintpalette", PaletteName.allCases, \.title,
                    Binding(
                        get: { model.appearance.palette },
                        set: { new in note(AppModel.problem { try model.setPalette(new) }) }))
            }
        }

        /// A row that names the current choice and opens the others.
        private func picker<Value: Hashable & Identifiable>(
            _ title: String, _ symbol: String, _ options: [Value], _ name: @escaping (Value) -> String,
            _ selection: Binding<Value>
        ) -> some View {
            Picker(selection: selection) {
                ForEach(options) { Text(name($0)).tag($0) }
            } label: {
                Label(title, systemImage: symbol)
            }
            .pickerStyle(.menu)
        }

        private func option<Value>(_ field: WritableKeyPath<ReadingStyle, Value>) -> Binding<Value> {
            Binding(get: { style[keyPath: field] }, set: { new in change { $0[keyPath: field] = new } })
        }

        private func change(_ edit: (inout ReadingStyle) -> Void) {
            var new = style
            edit(&new)
            note(AppModel.problem { try model.setReading(new) })
        }

        private func note(_ why: String?) {
            if let onProblem, let why { onProblem(why) } else { problem = why }
        }
    #endif
}

#if os(macOS)
    /// The reading options with the app's theme and palette, over the text they change.
    private struct ReadingControls: View {
        let model: AppModel
        @State private var problem: String?

        var body: some View {
            Form {
                Section { ReadingOptions(model: model) }
                    .listRowBackground(Palette.sunk)
                Section {
                    LabeledContent("Theme") { themes.fixedSize() }
                    palettes
                    if let problem { Text(problem).foregroundStyle(Palette.red) }
                } footer: {
                    Text("The theme and palette change the whole app.")
                }
                .listRowBackground(Palette.sunk)
            }
            .settingsForm()
        }

        private var themes: some View { ThemeSegments(model: model) { problem = $0 } }

        private var palettes: some View {
            HStack(spacing: 4) {
                Text("Palette")
                Spacer(minLength: 0)
                ForEach(PaletteName.allCases) { palette in
                    let isSelected = model.appearance.palette == palette
                    let colors = model.appearance.swatches(of: palette)
                    Button {
                        problem = AppModel.problem { try model.setPalette(palette) }
                    } label: {
                        Circle()
                            .fill(colors.panel.color)
                            .overlay { Circle().fill(colors.accent.color).padding(7) }
                            .overlay {
                                Circle().strokeBorder(
                                    isSelected ? Palette.accent : Palette.line, lineWidth: isSelected ? 2 : 1)
                            }
                            .frame(width: 28, height: 28)
                            .frame(minWidth: 40, minHeight: 40)
                            .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .help(palette.title)
                    .accessibilityLabel(palette.title)
                    .accessibilityAddTraits(isSelected ? .isSelected : [])
                }
            }
        }
    }
#endif
