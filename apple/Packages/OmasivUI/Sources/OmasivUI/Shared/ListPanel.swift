import SwiftUI

extension EnvironmentValues {
    /// The page shows its own buttons, because the window's would go to the Duo's side rail, away from what they act on
    /// (ADR 0137).
    @Entry var hasButtonsInPage = false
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

/// A page's one button. It is in the window's toolbar, or at the top of the page beside a panel (ADR 0137).
struct PageAction: Equatable {
    let title: String
    /// Nil shows the title, for a button that a symbol would not explain.
    var symbol: String?
    var isEnabled = true
    let run: @MainActor () -> Void

    static func == (a: PageAction, b: PageAction) -> Bool {
        (a.title, a.symbol, a.isEnabled) == (b.title, b.symbol, b.isEnabled)
    }

    fileprivate struct Key: PreferenceKey {
        static var defaultValue: PageAction? { nil }
        static func reduce(value: inout PageAction?, nextValue: () -> PageAction?) { value = nextValue() ?? value }
    }

    @MainActor
    @ViewBuilder
    fileprivate var button: some View {
        if let symbol {
            Button(title, systemImage: symbol, action: run).help(title).disabled(!isEnabled)
        } else {
            Button(title, action: run).keyboardShortcut(.defaultAction).disabled(!isEnabled)
        }
    }
}

/// The measures of the row at the top of a page that shows its own button.
enum PageRow {
    static let height: CGFloat = 44
    static let padding: CGFloat = 8
    /// What the row leaves free at the right for a symbol.
    static let buttonSpace: CGFloat = 72
}

extension View {
    /// Nil leaves the button to a page inside this one.
    func pageAction(_ action: PageAction?) -> some View { modifier(PageActionModifier(action: action)) }

    /// The title of a page that has no header of its own.
    func pageTitle(_ title: String) -> some View { modifier(PageTitleModifier(title: title)) }

    /// Shows the button of the page inside at the top right.
    func showsPageAction() -> some View {
        overlayPreferenceValue(PageAction.Key.self, alignment: .topTrailing) { action in
            if let action {
                Group {
                    if action.symbol == nil {
                        action.button.pillStyle().frame(height: PageRow.height)
                    } else {
                        PageButtons { action.button }
                    }
                }
                .padding(.top, PageRow.padding)
                .padding(.trailing, 16)
            }
        }
    }
}

private struct PageActionModifier: ViewModifier {
    let action: PageAction?
    @Environment(\.hasButtonsInPage) private var hasButtonsInPage

    func body(content: Content) -> some View {
        content
            .toolbar {
                if let action, !hasButtonsInPage {
                    ToolbarItem(placement: .primaryAction) { action.button }
                }
            }
            .transformPreference(PageAction.Key.self) { found in
                if let action, hasButtonsInPage { found = action }
            }
    }
}

private struct PageTitleModifier: ViewModifier {
    let title: String
    @Environment(\.hasButtonsInPage) private var hasButtonsInPage

    func body(content: Content) -> some View {
        content
            .navigationTitle(title)
            .safeAreaInset(edge: .top, spacing: 0) {
                if hasButtonsInPage {
                    Text(title)
                        .font(.title2.weight(.bold))
                        .foregroundStyle(Palette.text)
                        .accessibilityAddTraits(.isHeader)
                        .frame(maxWidth: .infinity, minHeight: PageRow.height, alignment: .leading)
                        .padding(.leading, 20)
                        .padding(.trailing, PageRow.buttonSpace)
                        .padding(.vertical, PageRow.padding)
                        .background(Palette.page)
                }
            }
    }
}
