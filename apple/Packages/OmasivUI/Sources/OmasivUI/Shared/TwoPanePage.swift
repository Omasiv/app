import SwiftUI

extension View {
    /// The bar of a page that has a list beside the open item (ADR 0149). The list's title and buttons are over the list, and the
    /// open item adds its own. On the open Duo the list's are in its pane.
    /// - Parameters:
    ///   - listWidth: nil where the page has one column.
    ///   - textEdge: where the text of the rows starts in the list. The title is in line with it.
    ///   - showsStatus: there is a sync or refresh button now, in a capsule of its own (ADR 0265).
    ///   - hasMore: the ⋯ menu has something in it.
    func twoPaneBar(
        target: LayoutTarget, listWidth: CGFloat?, textEdge: CGFloat, subtitle: String = "", showsButtons: Bool,
        showsStatus: Bool, hasMore: Bool, @ViewBuilder title: () -> some View, @ViewBuilder status: () -> some View,
        @ViewBuilder buttons: () -> some View, @ViewBuilder more: () -> some View
    ) -> some View {
        modifier(
            TwoPaneBar(
                target: target, listWidth: listWidth, textEdge: textEdge, subtitle: subtitle,
                showsButtons: showsButtons, showsStatus: showsStatus, hasMore: hasMore, title: title(), status: status(),
                buttons: buttons(), more: more()))
    }

    /// The top of the open item, beside a list. On the Mac and the iPad it goes on behind the bar, which is glass over it, as it
    /// is over the list.
    /// - Parameters:
    ///   - isOpen: something is open, and not only the words that say so.
    ///   - isBehindBar: it is behind the bar without the glass, as a map is.
    @ViewBuilder
    func openPaneEdges(target: LayoutTarget, isOpen: Bool, isBehindBar: Bool = false) -> some View {
        if #available(anyAppleOS 26, *) {
            #if os(macOS)
                // The system's own effect is see-through only over the first pane. Over the second it is solid or not there.
                clipShape(OpenAtTop(isOpenAtFoot: true))
                    .scrollEdgeEffectHidden(true, for: .top)
                    .overlay { if isOpen { BarGlass() } }
            #else
                clipShape(OpenAtTop(isOpenAtFoot: true))
                    .scrollEdgeEffectStyle(target == .iPad && !isBehindBar ? .hard : nil, for: .top)
            #endif
        } else {
            // The bar has no glass of its own over one pane, so a page stops at its foot.
            #if os(macOS)
                clipped()
            #else
                clipShape(Rectangle().inset(by: -1000).offset(y: target == .iPad && !isBehindBar ? 1000 : 0))
            #endif
        }
    }

    /// A line from the top of the window to its foot.
    func paneDivider(at width: CGFloat?) -> some View {
        overlay(alignment: .leading) {
            if let width {
                Palette.line
                    .frame(width: 1)
                    .ignoresSafeArea(edges: .vertical)
                    .offset(x: width - 1)
                    .allowsHitTesting(false)
                    .accessibilityHidden(true)
            }
        }
    }
}

#if os(macOS)
    /// The glass over the part of a pane that is behind the window's bar.
    @available(macOS 26, *)
    private struct BarGlass: View {
        var body: some View {
            GeometryReader { proxy in
                let height = proxy.safeAreaInsets.top
                ZStack(alignment: .bottom) {
                    Color.clear.glassEffect(.regular, in: .rect)
                    // Keeps the bar's buttons clear over a white picture.
                    Palette.page.opacity(0.5)
                    Palette.line.frame(height: 1)
                }
                .frame(height: height)
                .offset(y: -height)
            }
            .allowsHitTesting(false)
            .accessibilityHidden(true)
        }
    }
#endif

private struct TwoPaneBar<Title: View, Status: View, Buttons: View, More: View>: ViewModifier {
    let target: LayoutTarget
    let listWidth: CGFloat?
    let textEdge: CGFloat
    let subtitle: String
    let showsButtons: Bool
    let showsStatus: Bool
    let hasMore: Bool
    let title: Title
    let status: Status
    let buttons: Buttons
    let more: More

    /// Where the page starts in the window.
    @State private var start: CGFloat?

    private var isOpenDuo: Bool { listWidth != nil && [.duoBook, .duoFull].contains(target) }
    private var hasHeader: Bool { listWidth != nil && [.mac, .iPad].contains(target) }

    @ViewBuilder
    func body(content: Content) -> some View {
        #if os(macOS)
            // From macOS 26 the bar's glass is the list's, and goes with the bar's background when that is hidden. Before, the list
            // does not reach the bar, which is then grey.
            if #available(macOS 26, *) {
                bar(content)
            } else {
                bar(content).toolbarBackground(listWidth != nil ? .hidden : .automatic, for: .windowToolbar)
            }
        #else
            bar(content)
        #endif
    }

    @ViewBuilder
    private func bar(_ content: Content) -> some View {
        if #available(anyAppleOS 26, *), hasHeader, let listWidth {
            content
                .background { WindowEdgeReader { start = $0 } }
                .toolbar(removing: .title)
                .toolbar {
                    ToolbarItem(placement: Self.leading) {
                        PaneHeader(
                            subtitle: subtitle, showsButtons: showsButtons, textEdge: start.map { $0 + textEdge },
                            end: start.map { $0 + listWidth },
                            listWidth: listWidth, showsStatus: showsStatus
                        ) {
                            title
                        } status: {
                            status
                        } buttons: {
                            buttons
                            if hasMore { OwnMoreMenu { more } }
                        }
                    }
                    .sharedBackgroundVisibility(.hidden)
                }
                #if os(iOS)
                    // Both panes share one bar, so its title must have a fixed position independent of either scroll edge.
                    .toolbarTitleDisplayMode(.inline)
                    .toolbarBackground(.hidden, for: .navigationBar)
                #endif
        } else {
            content
                .barBesidePanel(isOpenDuo, isTitleLarge: listWidth != nil)
                .toolbar {
                    // The open Duo has them in its rail with the open item's, where the closed Duo has them (ADR 0174).
                    if showsButtons {
                        PageBar(showsStatus: showsStatus, hasMore: hasMore) {
                            status
                        } tools: {
                            ToolbarItemGroup(placement: .primaryAction) { buttons }
                        } more: {
                            more
                        }
                    }
                }
        }
    }

    private static var leading: ToolbarItemPlacement {
        #if os(macOS)
            .navigation
        #else
            .topBarLeading
        #endif
    }
}

/// The buttons of what is open, in groups as in Mail: what it is for, its marks, and how it is read, with the ⋯ menu last
/// (ADR 0149, 0265). A small screen has saving and the last group, with the others in the menu.
struct OpenItemTools<Main: View, Marks: View, Reading: View, More: View>: ToolbarContent {
    let isShown: Bool
    /// The arrows to the items beside it (ADR 0280). Where there is no room they are the first in the menu.
    var steps: PostSteps?
    @ViewBuilder let main: Main
    @ViewBuilder let marks: Marks
    @ViewBuilder let reading: Reading
    @ViewBuilder let more: More

    var body: some ToolbarContent {
        if isShown {
            PageBar(hasMore: true) {
                ToolbarItemGroup(placement: .primaryAction) { main }.barPriority(.high)
                space
                ToolbarItemGroup(placement: .primaryAction) { marks }.barPriority(.low)
                space
                if let steps {
                    ToolbarItemGroup(placement: .primaryAction) { PostStepButtons(steps: steps) }.barPriority(.low)
                    space
                }
                ToolbarItemGroup(placement: .primaryAction) { reading }
            } more: {
                more
            }
        }
    }

    @ToolbarContentBuilder
    private var space: some ToolbarContent {
        if #available(anyAppleOS 26, *) { ToolbarSpacer(.fixed, placement: .primaryAction) }
    }
}

extension LayoutTarget {
    /// The bar has room for the buttons of an open item, and not only for its menu.
    var hasWideBar: Bool { self == .mac || self == .iPad }
}

/// Where the rows of a list start. Their text is in one line with the title over it.
enum PaneRow {
    #if os(macOS)
        /// What the system adds before a row.
        private static let margin: CGFloat = 16
        private static let text: CGFloat = 32
    #else
        private static let margin: CGFloat = 0
        private static let text: CGFloat = 20
    #endif

    /// - Parameter mark: the space of what is before the text. On the Mac the rows have room for it at their start.
    static func textEdge(mark: CGFloat = 0) -> CGFloat { margin + insets(mark: mark).leading + mark }

    static func insets(mark: CGFloat = 0) -> EdgeInsets {
        #if os(macOS)
            let leading = text - margin - mark
        #else
            let leading = text
        #endif
        return EdgeInsets(top: 6, leading: leading, bottom: 6, trailing: text - margin)
    }
}

/// A row of a list that opens an item. Beside the open item it has a rounded highlight.
struct OpeningRow<Content: View, Footer: View>: View {
    let isOpen: Bool
    let isSplit: Bool
    /// It stands out from the rows under it.
    var isCard = false
    /// What is before the text, such as a dot. The lines start after it.
    var mark: CGFloat = 0
    let onOpen: () -> Void
    @ViewBuilder let content: Content
    /// Buttons of the row's own, under what opens it.
    @ViewBuilder let footer: Footer

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            Button {
                if !isOpen { onOpen() }
            } label: {
                VStack(alignment: .leading, spacing: 3) { content }
                    .padding(.vertical, isCard ? 8 : 4)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .contentShape(Rectangle())
                    .accessibilityElement(children: .combine)
            }
            .buttonStyle(.plain)
            .accessibilityAddTraits(isOpen && isSplit ? .isSelected : [])
            footer
        }
        .alignmentGuide(.listRowSeparatorLeading) { _ in mark }
        .alignmentGuide(.listRowSeparatorTrailing) { $0.width }
        .listRowSeparator(isCard ? .hidden : .automatic)
        .listRowInsets(PaneRow.insets(mark: mark))
        .panelRowBackground(
            isOpen && isSplit
                ? Palette.accent.opacity(0.18) : isCard ? Palette.sunk : Color.clear)
    }
}

extension OpeningRow where Footer == EmptyView {
    init(
        isOpen: Bool, isSplit: Bool, isCard: Bool = false, mark: CGFloat = 0, onOpen: @escaping () -> Void,
        @ViewBuilder content: () -> Content
    ) {
        self.init(
            isOpen: isOpen, isSplit: isSplit, isCard: isCard, mark: mark, onOpen: onOpen, content: content,
            footer: { EmptyView() })
    }
}
