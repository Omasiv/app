import SwiftUI

/// The `/` menu and the selection bar, drawn over the text (ADR 0187).
struct EditorOverlays: View {
    let theme: EditorTheme
    let controller: MarkdownEditorController

    var body: some View {
        GeometryReader { geo in
            ZStack(alignment: .topLeading) {
                if let slash = controller.slash {
                    SlashMenu(slash: slash, theme: theme, controller: controller)
                        .offset(Self.menuOffset(anchor: slash.anchor, in: geo.size))
                        .transition(.opacity)
                } else if let place = controller.selectionPlace {
                    SelectionBar(theme: theme, controller: controller)
                        .fixedSize()
                        .position(Self.barCenter(place: place, in: geo.size))
                        .transition(.opacity)
                }
            }
            .frame(width: geo.size.width, height: geo.size.height, alignment: .topLeading)
            .animation(.easeOut(duration: 0.12), value: controller.slash == nil)
            .animation(.easeOut(duration: 0.12), value: controller.selectionPlace == nil)
        }
    }

    static let menuSize = CGSize(width: 250, height: 300)

    /// Under the slash's line, or above it when there is no room below; kept inside the editor.
    static func menuOffset(anchor: CGRect, in size: CGSize) -> CGSize {
        let x = min(max(anchor.minX - 8, 8), max(size.width - menuSize.width - 8, 8))
        let below = anchor.maxY + 6
        let y = below + menuSize.height > size.height && anchor.minY > menuSize.height ? anchor.minY - menuSize.height - 6 : below
        return CGSize(width: x, height: y)
    }

    /// Just above the selection, or below it near the top, centred on it and kept inside the editor.
    static func barCenter(place: CGRect, in size: CGSize) -> CGPoint {
        let half: CGFloat = 170
        let x = min(max(place.midX, half), max(size.width - half, half))
        let y = place.minY > 44 ? place.minY - 22 : place.maxY + 22
        return CGPoint(x: x, y: y)
    }
}

/// The blocks that match the `/query`, the picked one lit.
private struct SlashMenu: View {
    let slash: MarkdownEditorController.Slash
    let theme: EditorTheme
    let controller: MarkdownEditorController

    var body: some View {
        ScrollViewReader { proxy in
            ScrollView {
                VStack(spacing: 1) {
                    ForEach(Array(slash.matches.enumerated()), id: \.element.id) { index, command in
                        Button {
                            controller.insert(command)
                        } label: {
                            HStack(spacing: 10) {
                                CommandSymbol(level: command.headingLevel, symbol: command.symbol)
                                    .frame(width: 20)
                                    .foregroundStyle(index == slash.index ? theme.accent : theme.muted)
                                Text(command.name).foregroundStyle(theme.text)
                                Spacer(minLength: 8)
                                Text(command.detail)
                                    .font(.system(size: 11, design: .monospaced))
                                    .foregroundStyle(theme.muted)
                            }
                            .font(.system(size: 13))
                            .padding(.horizontal, 10)
                            .frame(height: 28)
                            .background {
                                if index == slash.index {
                                    RoundedRectangle(cornerRadius: 7).fill(theme.accent.opacity(0.16))
                                }
                            }
                            .contentShape(Rectangle())
                        }
                        .buttonStyle(.plain)
                        .id(command.id)
                    }
                }
                .padding(5)
            }
            .onChange(of: slash.index) { _, index in
                if slash.matches.indices.contains(index) { proxy.scrollTo(slash.matches[index].id) }
            }
        }
        .frame(width: EditorOverlays.menuSize.width)
        .frame(maxHeight: min(EditorOverlays.menuSize.height, CGFloat(slash.matches.count) * 29 + 10))
        .modifier(Panel(shape: RoundedRectangle(cornerRadius: 12)))
        .accessibilityLabel("Insert a block")
    }
}

/// Formatting for the selected text, floating just above it, as Pressroom's.
private struct SelectionBar: View {
    let theme: EditorTheme
    let controller: MarkdownEditorController

    var body: some View {
        HStack(spacing: 0) {
            ForEach(Array(MarkdownCommand.selectionKinds.enumerated()), id: \.offset) { index, command in
                if index == MarkdownCommand.textKinds.count {
                    Rectangle().fill(theme.muted.opacity(0.3)).frame(width: 1, height: 14).padding(.horizontal, 3)
                }
                let isOn = controller.active.contains(command)
                Button {
                    controller.run(command)
                } label: {
                    CommandSymbol(level: MarkdownCommand.headingLevel([command]), symbol: command.symbol)
                        .font(.system(size: 13, weight: .medium))
                        .foregroundStyle(isOn ? theme.accent : theme.text)
                        .frame(width: 30, height: 28)
                        .background { if isOn { Capsule().fill(theme.accent.opacity(0.16)) } }
                        .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .help(command.title)
                .accessibilityLabel(command.title)
                .accessibilityAddTraits(isOn ? .isSelected : [])
            }
        }
        .padding(3)
        .modifier(Panel(shape: Capsule()))
    }
}

/// The symbol of a command over the text: "H1", "H2" or "H3" for a heading, which the system has no symbol for.
private struct CommandSymbol: View {
    let level: Int?
    let symbol: String

    var body: some View {
        if let level { Text("H\(level)").fontWeight(.semibold).lineLimit(1).fixedSize() } else { Image(systemName: symbol) }
    }
}

/// Glass from OS 26, a material before. The selection's bar, the `/` menu and the keyboard's bar are on it.
struct Panel<S: Shape>: ViewModifier {
    let shape: S

    func body(content: Content) -> some View {
        if #available(anyAppleOS 26, *) {
            content.glassEffect(.regular, in: shape)
        } else {
            content.background(.regularMaterial, in: shape).shadow(color: .black.opacity(0.15), radius: 8, y: 2)
        }
    }
}
