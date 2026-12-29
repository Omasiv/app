import SwiftUI

/// Something the screen does with selected text. It is first in the menu of the selection, and after the commands in a bar at the
/// top.
public struct EditorAction: Identifiable {
    public let title: String
    let symbol: String
    let run: @MainActor () -> Void
    /// It acts on the selected text, so it is faded without one and is in the selection's menu. One that does not, such as
    /// adding a picture, can always be used.
    let needsSelection: Bool
    public var id: String { title }

    public init(
        _ title: String, symbol: String, needsSelection: Bool = true, run: @escaping @MainActor () -> Void
    ) {
        self.title = title
        self.symbol = symbol
        self.needsSelection = needsSelection
        self.run = run
    }
}

/// Where the commands are.
public enum EditorBarPlace: Sendable {
    /// Above the text, for the Mac and the iPad.
    case top
    /// Above the keyboard while the user writes, for a phone.
    case keyboard
    /// No bar: the `/` menu and the selection bar are over the text, and the right-click menu formats (ADR 0187).
    case window
}

/// A Markdown editor: the text with its signs in view, and a bar of commands (ADR 0136). It fills its space and scrolls by
/// itself.
public struct MarkdownEditor: View {
    /// The space at each side of the text.
    public nonisolated static let sideMargin: CGFloat = 20

    @Binding var text: String
    let prompt: String
    let theme: EditorTheme
    let controller: MarkdownEditorController
    let bar: EditorBarPlace
    let actions: [EditorAction]
    /// The space above the text, such as to keep its first line clear of a fade at the edge.
    let inset: CGFloat

    public init(
        text: Binding<String>, prompt: String = "", theme: EditorTheme, controller: MarkdownEditorController,
        bar: EditorBarPlace, actions: [EditorAction] = [], inset: CGFloat = 8
    ) {
        self.inset = inset
        _text = text
        self.prompt = prompt
        self.theme = theme
        self.controller = controller
        self.bar = bar
        self.actions = actions
    }

    public var body: some View {
        VStack(spacing: 0) {
            if bar == .top {
                TopBar(theme: theme, controller: controller, actions: actions)
                    .padding(.horizontal, Self.sideMargin - CommandButton.inset)
                    .padding(.vertical, 6)
                    .frame(maxWidth: theme.column + 2 * Self.sideMargin, alignment: .leading)
                    .frame(maxWidth: .infinity)
            }
            MarkdownTextView(
                text: $text, theme: theme, controller: controller, actions: actions, inset: inset,
                foot: showsKeyboardBar ? KeyboardBar.clearance : 0
            )
                .overlay {
                    if text.isEmpty {
                        GeometryReader { proxy in
                            // Where the first line is: focus mode has room above it.
                            placeholder.padding(
                                .top, controller.isFocusing ? MarkdownTextView.roomAbove(in: proxy.size.height) : 0)
                        }
                    }
                }
                .overlay { if bar == .window { EditorOverlays(theme: theme, controller: controller) } }
                .overlay(alignment: .bottom) {
                    if showsKeyboardBar {
                        KeyboardBar(theme: theme, controller: controller, actions: actions.filter { !$0.needsSelection })
                    }
                }
                .onAppear { controller.menusOverText = bar == .window }
                .onChange(of: bar) { _, place in controller.menusOverText = place == .window }
        }
    }

    private var showsKeyboardBar: Bool { bar == .keyboard && controller.isFocused }

    private var placeholder: some View {
        Text(prompt)
            .font(Font(theme.body as CTFont))
            .foregroundStyle(.secondary)
            .padding(.horizontal, Self.sideMargin)
            .padding(.top, inset)
            .frame(maxWidth: theme.column + 2 * Self.sideMargin, alignment: .leading)
            .frame(maxWidth: .infinity)
            .allowsHitTesting(false)
            .accessibilityHidden(true)
    }
}

private struct TopBar: View {
    let theme: EditorTheme
    let controller: MarkdownEditorController
    let actions: [EditorAction]

    private let words: [MarkdownCommand] = [.bold, .italic, .strikethrough, .code, .link]
    private let lines: [MarkdownCommand] = [.bulletList, .numberedList, .taskList, .quote, .codeBlock]

    var body: some View {
        ScrollView(.horizontal) {
            HStack(spacing: 2) {
                HeadingMenu(theme: theme, controller: controller)
                ForEach(words, id: \.self) { CommandButton(command: $0, theme: theme, controller: controller) }
                divider
                ForEach(lines, id: \.self) { CommandButton(command: $0, theme: theme, controller: controller) }
                if !actions.isEmpty {
                    divider
                    ForEach(actions) { action in
                        Button(action: action.run) {
                            Label(action.title, systemImage: action.symbol)
                                .padding(.horizontal, 10)
                                .frame(minHeight: CommandButton.size)
                                .contentShape(Capsule())
                        }
                        .buttonStyle(.plain)
                        .foregroundStyle(theme.text)
                        .modifier(Usable(controller: controller, isOn: action.needsSelection))
                    }
                }
            }
        }
        .scrollIndicators(.hidden)
        .scrollBounceBehavior(.basedOnSize, axes: .horizontal)
    }

    private var divider: some View {
        Rectangle().fill(theme.muted.opacity(0.3)).frame(width: 1, height: 16).padding(.horizontal, 6)
            .accessibilityHidden(true)
    }
}

/// Fades an action while no text is selected.
private struct Usable: ViewModifier {
    let controller: MarkdownEditorController
    var isOn = true

    func body(content: Content) -> some View {
        let usable = !isOn || controller.hasSelection
        content.disabled(!usable).opacity(usable ? 1 : 0.4)
    }
}

/// The bar above a phone's keyboard: what is used most, and menus for the rest, so that each button is wide enough to press
/// (ADR 0266). It is a glass pill over the text, which scrolls on behind it.
private struct KeyboardBar: View {
    /// The space under and over the pill.
    private static let float: CGFloat = 8
    /// What the text keeps clear at its foot, so that the line being written is not behind the pill.
    static let clearance = CommandButton.size + 2 * float

    let theme: EditorTheme
    let controller: MarkdownEditorController
    /// Actions that need no selection, such as adding a picture, as Notes has its camera above the keyboard.
    var actions: [EditorAction] = []

    private var level: Int? { MarkdownCommand.headingLevel(controller.active) }

    var body: some View {
        HStack(spacing: 0) {
            insert
            styles
            ForEach(MarkdownCommand.keyboardButtons, id: \.self) {
                CommandButton(command: $0, theme: theme, controller: controller, fills: true)
            }
            lists
            Button {
                controller.endEditing()
            } label: {
                CommandLabel(isOn: false, theme: theme, fills: true) {
                    Image(systemName: "keyboard.chevron.compact.down")
                }
            }
            .buttonStyle(.plain)
            .accessibilityLabel("Hide the keyboard")
        }
        .padding(.horizontal, 4)
        .modifier(Panel(shape: Capsule()))
        .frame(maxWidth: theme.column + 2 * MarkdownEditor.sideMargin)
        .padding(.horizontal, 12)
        .padding(.bottom, Self.float)
    }

    /// One action is a button of its own; several are in a menu.
    @ViewBuilder
    private var insert: some View {
        if actions.count == 1, let action = actions.first {
            Button(action: action.run) {
                CommandLabel(isOn: false, theme: theme, fills: true) { Image(systemName: action.symbol) }
            }
            .buttonStyle(.plain)
            .accessibilityLabel(action.title)
        } else if !actions.isEmpty {
            Menu {
                ForEach(actions) { action in
                    Button(action.title, systemImage: action.symbol, action: action.run)
                }
            } label: {
                CommandLabel(isOn: false, theme: theme, fills: true) { Image(systemName: "plus") }
            }
            .modifier(BarMenu())
            .accessibilityLabel("Insert")
        }
    }

    private var styles: some View {
        Menu {
            ForEach(MarkdownCommand.keyboardStyles, id: \.self) { group in
                Section { ForEach(group, id: \.self) { CommandToggle(command: $0, controller: controller) } }
            }
        } label: {
            CommandLabel(
                isOn: !controller.active.isDisjoint(with: MarkdownCommand.keyboardStyles.joined()), theme: theme,
                fills: true
            ) {
                if let level { Text("H\(level)").fontWeight(.semibold) } else { Image(systemName: "textformat") }
            }
        }
        .modifier(BarMenu())
        .accessibilityLabel("Text style")
        .accessibilityValue(value(of: MarkdownCommand.keyboardStyles.flatMap { $0 }))
    }

    private var lists: some View {
        Menu {
            ForEach(MarkdownCommand.keyboardLists, id: \.self) { CommandToggle(command: $0, controller: controller) }
        } label: {
            CommandLabel(
                isOn: !controller.active.isDisjoint(with: MarkdownCommand.keyboardLists), theme: theme, fills: true
            ) {
                Image(systemName: MarkdownCommand.listSymbol(controller.active))
            }
        }
        .modifier(BarMenu())
        .accessibilityLabel("Lists")
        .accessibilityValue(value(of: MarkdownCommand.keyboardLists))
    }

    private func value(of commands: [MarkdownCommand]) -> String {
        let on = commands.filter(controller.active.contains).map(\.title)
        return on.isEmpty ? "None" : on.joined(separator: ", ")
    }
}

/// A menu of the keyboard's bar. It opens upwards, and its first item stays at the top.
private struct BarMenu: ViewModifier {
    func body(content: Content) -> some View {
        content
            .menuStyle(.button)
            .buttonStyle(.plain)
            .menuIndicator(.hidden)
            #if os(iOS)
                .menuOrder(.fixed)
            #endif
    }
}

private struct HeadingMenu: View {
    let theme: EditorTheme
    let controller: MarkdownEditorController

    private var level: Int? { MarkdownCommand.headingLevel(controller.active) }

    var body: some View {
        Menu {
            ForEach(1...3, id: \.self) { CommandToggle(command: .heading($0), controller: controller) }
        } label: {
            CommandLabel(isOn: level != nil, theme: theme) {
                Text(level.map { "H\($0)" } ?? "H").fontWeight(.semibold)
            }
        }
        .menuStyle(.button)
        .buttonStyle(.plain)
        .menuIndicator(.hidden)
        .fixedSize()
        .help("Heading")
        .accessibilityLabel("Heading")
        .accessibilityValue(level.map { "Level \($0)" } ?? "None")
    }
}

/// "H1", "H2" and "H3" as symbols, which the system does not have. A menu shows only an image beside its words, so they are
/// drawn as one, which takes the menu's colour.
@MainActor
enum HeadingSymbol {
    static func image(_ level: Int) -> Image {
        #if os(macOS)
            Image(nsImage: drawn(level))
        #else
            Image(uiImage: drawn(level))
        #endif
    }

    private static func text(_ level: Int, size: CGFloat) -> NSAttributedString {
        NSAttributedString(
            string: "H\(level)", attributes: [.font: EditorFont.systemFont(ofSize: size, weight: .semibold)])
    }

    #if os(macOS)
        /// A command's symbol for the system's own menus.
        static func symbol(of command: MarkdownCommand) -> NSImage? {
            if case .heading(let level) = command { return drawn(level) }
            return NSImage(systemSymbolName: command.symbol, accessibilityDescription: nil)
        }

        static func drawn(_ level: Int) -> NSImage {
            let text = text(level, size: NSFont.systemFontSize)
            let image = NSImage(size: text.size(), flipped: false) { text.draw(in: $0); return true }
            image.isTemplate = true
            return image
        }
    #else
        /// A command's symbol for the system's own menus.
        static func symbol(of command: MarkdownCommand) -> UIImage? {
            if case .heading(let level) = command { return drawn(level) }
            return UIImage(systemName: command.symbol)
        }

        static func drawn(_ level: Int) -> UIImage {
            let text = text(level, size: UIFont.preferredFont(forTextStyle: .body).pointSize)
            return UIGraphicsImageRenderer(size: text.size()).image { _ in text.draw(at: .zero) }
                .withRenderingMode(.alwaysTemplate)
        }
    #endif
}

/// A command in a menu, with a tick when it is on.
private struct CommandToggle: View {
    let command: MarkdownCommand
    let controller: MarkdownEditorController

    var body: some View {
        Toggle(
            isOn: Binding(get: { controller.active.contains(command) }, set: { _ in controller.run(command) })
        ) {
            if case .heading(let level) = command {
                Label { Text(command.title) } icon: { HeadingSymbol.image(level) }
            } else {
                Label(command.title, systemImage: command.symbol)
            }
        }
    }
}

private struct CommandButton: View {
    #if os(macOS)
        static let size: CGFloat = 28
    #else
        static let size: CGFloat = 44
    #endif
    /// From a button's edge to its symbol, so that the first one lines up with the text.
    static let inset: CGFloat = 8

    let command: MarkdownCommand
    let theme: EditorTheme
    let controller: MarkdownEditorController
    /// It takes an equal share of the bar, as the keyboard's buttons do.
    var fills = false

    private var isOn: Bool { controller.active.contains(command) }

    var body: some View {
        Button {
            controller.run(command)
        } label: {
            CommandLabel(isOn: isOn, theme: theme, fills: fills) { Image(systemName: command.symbol) }
        }
        .buttonStyle(.plain)
        .help(command.signs.map { "\(command.title) (\($0))" } ?? command.title)
        .accessibilityLabel(command.title)
        .accessibilityAddTraits(isOn ? .isSelected : [])
    }
}

/// A symbol in a capsule, which is filled while the command is on.
private struct CommandLabel<Content: View>: View {
    let isOn: Bool
    let theme: EditorTheme
    /// The space round the symbol can be pressed too, as far as the bar gives it.
    var fills = false
    @ViewBuilder let content: Content

    var body: some View {
        content
            .foregroundStyle(isOn ? theme.accent : theme.text)
            .frame(minWidth: 30, minHeight: 28)
            .background { if isOn { Capsule().fill(theme.accent.opacity(0.16)) } }
            .frame(maxWidth: fills ? .infinity : nil, minHeight: CommandButton.size)
            .contentShape(Rectangle())
    }
}
