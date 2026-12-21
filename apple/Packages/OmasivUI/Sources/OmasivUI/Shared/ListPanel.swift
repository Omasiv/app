import SwiftUI

extension EnvironmentValues {
    /// The page is beside a list's panel, under a bar that shows no title (ADR 0137).
    @Entry var isBesidePanel = false
}

/// The pane of a list when the open item is beside it. It is flat, with a line after it, and the list goes on behind its header
/// and the bar, which are glass over it (ADR 0149).
struct ListPanel<Header: View, Content: View>: View {
    /// The pane reaches the screen's corners, which are round, so its content keeps away from them.
    let isAtScreenEdge: Bool
    /// The keyboard is for the pane's own search. Only then does the pane make room for it.
    var isSearching = false
    var hasHeader = true
    @ViewBuilder let header: Header
    @ViewBuilder let content: Content

    private var edge: CGFloat { isAtScreenEdge ? 10 : 0 }
    private static var foot: CGFloat {
        #if os(macOS)
            0
        #else
            10
        #endif
    }

    var body: some View {
        // The panel reaches the screen's edge, so the glass of its bar does too. What is in it keeps away from the corner by
        // its margins, not by padding the panel.
        bars
            .contentMargins(.leading, edge, for: .scrollContent)
            .padding(.bottom, Self.foot)
            .background(Palette.page)
            .clipShape(OpenAtTop())
            .ignoresSafeArea(.container, edges: isAtScreenEdge ? [.top, .leading] : [])
            // At the bottom the gap is enough, also over the iPad's home indicator. The open note's keyboard does not move the pane.
            // Both are in one step: the iPad can keep some of the keyboard's space after it closes, and the indicator's is then in it.
            .ignoresSafeArea(isSearching ? .container : .all, edges: .bottom)
    }

    @ViewBuilder
    private var bars: some View {
        if #available(anyAppleOS 26, *) {
            content
                .scrollEdgeEffectStyle(.hard, for: .top)
                .safeAreaBar(edge: .top, spacing: 0) { if hasHeader { top } }
        } else {
            VStack(spacing: 0) {
                if hasHeader { top }
                content.clipped()
            }
        }
    }

    private var top: some View {
        VStack(spacing: 12) { header }
            .padding(.horizontal, isAtScreenEdge ? 18 : 14)
            .padding(.leading, edge)
            .padding(.top, edge + (isAtScreenEdge ? 18 : 10))
            .padding(.bottom, 8)
    }
}

/// Clips the other sides. What is in a pane goes on behind the bar.
struct OpenAtTop: Shape {
    /// It goes on at the foot too, behind the player's pill.
    var isOpenAtFoot = false

    func path(in rect: CGRect) -> Path {
        let foot: CGFloat = isOpenAtFoot ? 1000 : 0
        return Path(CGRect(x: rect.minX, y: rect.minY - 1000, width: rect.width, height: rect.height + 1000 + foot))
    }
}

/// The search field of a list on a panel. The system's would go over the open item.
struct PanelSearchField: View {
    let prompt: String
    @Binding var text: String
    let isFocused: FocusState<Bool>.Binding

    var body: some View {
        HStack(spacing: 8) {
            Image(systemName: "magnifyingglass").foregroundStyle(Palette.muted).accessibilityHidden(true)
            TextField("Search", text: $text, prompt: Text(prompt).foregroundStyle(Palette.muted))
                .labelsHidden()
                .textFieldStyle(.plain)
                .foregroundStyle(Palette.text)
                .focused(isFocused)
                .submitLabel(.search)
                .autocorrectionDisabled()
            if !text.isEmpty {
                Button {
                    text = ""
                } label: {
                    Image(systemName: "xmark.circle.fill").foregroundStyle(Palette.muted).contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityLabel("Clear the search")
            }
        }
        .padding(.horizontal, 12)
        #if os(macOS)
            .padding(.vertical, 6)
        #else
            .frame(minHeight: 40)
        #endif
        .modifier(GlassCapsule())
    }
}

/// A page's own buttons, as symbols in one glass capsule.
struct PageButtons<Content: View>: View {
    @ViewBuilder let content: Content

    var body: some View {
        HStack(spacing: 0) { content }
            .labelStyle(.iconOnly)
            .menuStyle(.button)
            .buttonStyle(PageButtonStyle())
            .menuIndicator(.hidden)
            .modifier(GlassCapsule())
            .fixedSize()
    }
}

private struct PageButtonStyle: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .foregroundStyle(Palette.text)
            #if os(macOS)
                .frame(width: 36, height: 36)
            #else
                .frame(width: 44, height: 44)
            #endif
            .contentShape(Rectangle())
            .opacity(configuration.isPressed ? 0.6 : 1)
    }
}

/// A panel's title with the list's own buttons.
struct PanelTitle<Buttons: View>: View {
    let title: String
    /// Leaves what is open, where the panel is the only way back.
    var back: (title: String, run: () -> Void)?
    /// A button that is a word, such as Select, in a capsule of its own before the others, as the system's bar shows one.
    var word: (title: String, isEnabled: Bool, run: () -> Void)?
    @ViewBuilder let buttons: Buttons

    var body: some View {
        HStack(spacing: 10) {
            if let back {
                PageButtons {
                    Button(action: back.run) { Label(back.title, systemImage: "chevron.backward") }
                }
            }
            Text(title)
                .font(.title2.weight(.bold))
                .foregroundStyle(Palette.text)
                .lineLimit(1)
                .minimumScaleFactor(0.8)
                .accessibilityAddTraits(.isHeader)
            Spacer(minLength: 0)
            if let word {
                Button(action: word.run) {
                    Text(word.title)
                        .padding(.horizontal, 16)
                        #if os(macOS)
                            .frame(height: 36)
                        #else
                            .frame(height: 44)
                        #endif
                        .contentShape(Capsule())
                }
                .buttonStyle(.plain)
                .foregroundStyle(word.isEnabled ? Palette.accent : Palette.muted)
                .disabled(!word.isEnabled)
                .modifier(GlassCapsule())
                .fixedSize()
            }
            if Buttons.self != EmptyView.self { PageButtons { buttons } }
        }
    }
}

extension View {
    /// The highlight of a list's open row, or a fill that sets a row apart.
    func panelRowBackground(_ color: Color) -> some View {
        listRowBackground(
            RoundedRectangle(cornerRadius: 12).fill(color).padding(.horizontal, 8).padding(.vertical, 2))
    }
}

extension View {
    /// The bar over a panel and the page beside it. The open Duo shows its buttons in the side rail. The panel has the title and
    /// reaches the top of the screen, so the bar shows nothing else (ADR 0137).
    /// - Parameter isTitleLarge: the bar keeps the title, as a page's header at its leading side, and needs no row for it.
    func barBesidePanel(_ isOn: Bool = true, isTitleLarge: Bool = false) -> some View {
        modifier(BarBesidePanel(isOn: isOn, isTitleLarge: isTitleLarge))
    }

    /// The title of a page that has no header of its own. Beside a panel it is in the page, where the bar shows none.
    func pageTitle(_ title: String) -> some View { modifier(PageTitle(title: title)) }
}

private struct BarBesidePanel: ViewModifier {
    let isOn: Bool
    let isTitleLarge: Bool

    func body(content: Content) -> some View {
        #if os(iOS)
            hidingTitle(content)
                .toolbarTitleDisplayMode(isOn ? .inline : isTitleLarge ? .inlineLarge : .automatic)
                .toolbarBackground(isOn ? .hidden : .automatic, for: .navigationBar)
        #else
            content
        #endif
    }

    #if os(iOS)
        /// An older system does not run on the Duo.
        @ViewBuilder
        private func hidingTitle(_ content: Content) -> some View {
            if #available(iOS 18, *) {
                content.toolbar(removing: isOn ? .title : nil)
            } else {
                content
            }
        }
    #endif
}

private struct PageTitle: ViewModifier {
    let title: String
    @Environment(\.isBesidePanel) private var isBesidePanel

    func body(content: Content) -> some View {
        content
            .navigationTitle(title)
            .safeAreaInset(edge: .top, spacing: 0) {
                if isBesidePanel {
                    Text(title)
                        .font(.title2.weight(.bold))
                        .foregroundStyle(Palette.text)
                        .accessibilityAddTraits(.isHeader)
                        .frame(maxWidth: .infinity, minHeight: 44, alignment: .leading)
                        .padding(.horizontal, 20)
                        .padding(.vertical, 8)
                        .background(Palette.page)
                }
            }
    }
}
