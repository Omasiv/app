import SwiftUI

extension EnvironmentValues {
    /// The page is beside a list's panel, under a bar that shows no title (ADR 0137).
    @Entry var isBesidePanel = false
}

/// The panel that a list is on when the open item is beside it.
struct ListPanel<Header: View, Content: View>: View {
    /// The panel fills the screen's corners, with the same gap at each outer side, and its corners follow the device's.
    let isAtScreenEdge: Bool
    @ViewBuilder let header: Header
    @ViewBuilder let content: Content

    private static var gap: CGFloat { 10 }
    private static var radius: CGFloat { 20 }

    var body: some View {
        VStack(spacing: 0) {
            VStack(spacing: 12) { header }
                .padding(.horizontal, isAtScreenEdge ? 18 : 14)
                .padding(.top, isAtScreenEdge ? 18 : 14)
                .padding(.bottom, 8)
            content
        }
        .background(Palette.sunk)
        .clipShape(shape)
        .padding(.leading, Self.gap)
        .padding(.vertical, Self.gap)
        // Only the device's own margins. The keyboard still makes the panel shorter.
        .ignoresSafeArea(.container, edges: isAtScreenEdge ? [.top, .bottom, .leading] : [])
    }

    private var shape: AnyShape {
        if isAtScreenEdge, #available(anyAppleOS 26, *) {
            return AnyShape(
                ConcentricRectangle(
                    topLeadingCorner: .concentric(minimum: .fixed(Self.radius)),
                    topTrailingCorner: .fixed(Self.radius),
                    bottomLeadingCorner: .concentric(minimum: .fixed(Self.radius)),
                    bottomTrailingCorner: .fixed(Self.radius)))
        }
        return AnyShape(RoundedRectangle(cornerRadius: Self.radius))
    }
}

/// The search field of a list on a panel. The system's would go over the open item.
struct PanelSearchField: View {
    let prompt: String
    @Binding var text: String

    var body: some View {
        HStack(spacing: 8) {
            Image(systemName: "magnifyingglass").foregroundStyle(Palette.muted).accessibilityHidden(true)
            TextField("Search", text: $text, prompt: Text(prompt).foregroundStyle(Palette.muted))
                .labelsHidden()
                .textFieldStyle(.plain)
                .foregroundStyle(Palette.text)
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
        .background(Palette.page, in: Capsule())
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
            .frame(width: 44, height: 44)
            .contentShape(Rectangle())
            .opacity(configuration.isPressed ? 0.6 : 1)
    }
}

/// A panel's title with the list's own buttons.
struct PanelTitle<Buttons: View>: View {
    let title: String
    /// Leaves what is open, where the panel is the only way back.
    var back: (title: String, run: () -> Void)?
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
            PageButtons { buttons }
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
    func barBesidePanel(_ isOn: Bool = true) -> some View { modifier(BarBesidePanel(isOn: isOn)) }

    /// The title of a page that has no header of its own. Beside a panel it is in the page, where the bar shows none.
    func pageTitle(_ title: String) -> some View { modifier(PageTitle(title: title)) }
}

private struct BarBesidePanel: ViewModifier {
    let isOn: Bool

    func body(content: Content) -> some View {
        #if os(iOS)
            hidingTitle(content)
                .navigationBarTitleDisplayMode(isOn ? .inline : .automatic)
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
