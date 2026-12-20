import SwiftUI

extension View {
    /// The bar and the edges of a page that has a list on a panel beside the open item (ADR 0137, 0144).
    /// - Parameter title: the iPad's title, at the leading side of its bar.
    func twoPaneBar(
        target: LayoutTarget, isSplit: Bool, @ViewBuilder title: () -> some View
    ) -> some View {
        let isOpenDuo = isSplit && [.duoBook, .duoFull].contains(target)
        return
            self
            #if os(iOS)
                .modifier(
                    SplitHeader(
                        isEnabled: target == .iPad && isSplit, isOpenDuo: isOpenDuo, isSplit: isSplit, title: title()))
            #else
                .barBesidePanel(isOpenDuo, isTitleLarge: isSplit)
                // The list scrolls in its panel and does not reach the bar, and then the system's bar is grey. A colour
                // for the bar would cover the sidebar's part of it too, so it has none, and the page shows.
                .toolbarBackground(isSplit ? .hidden : .automatic, for: .windowToolbar)
            #endif
    }

    /// - Parameter isBehindBar: what is open goes on behind the iPad's bar, as a map does.
    func twoPaneEdges(target: LayoutTarget, isSplit: Bool, isBehindBar: Bool = false) -> some View {
        #if os(macOS)
            // Nothing hides what would scroll behind the title.
            clipShape(Rectangle().inset(by: isSplit ? 0 : -1000))
        #else
            // The bar has no background on the iPad, so a page stops at its foot. The other sides are free, and a map goes
            // on behind the bar.
            clipShape(
                Rectangle().inset(by: -1000).offset(y: target == .iPad && isSplit && !isBehindBar ? 1000 : 0))
        #endif
    }
}

#if os(iOS)
    /// Both panes share one toolbar, so its title must have a fixed position independent of either scroll edge.
    private struct SplitHeader<Title: View>: ViewModifier {
        let isEnabled: Bool
        let isOpenDuo: Bool
        let isSplit: Bool
        let title: Title

        @ViewBuilder
        func body(content: Content) -> some View {
            if #available(anyAppleOS 26, *), isEnabled {
                content
                    .toolbarTitleDisplayMode(.inline)
                    .toolbar(removing: .title)
                    .toolbar {
                        ToolbarItem(placement: .topBarLeading) {
                            title
                                .font(.title2.weight(.bold))
                                .foregroundStyle(Palette.text)
                                .accessibilityAddTraits(.isHeader)
                                // The bar makes a text narrower than its words.
                                .fixedSize()
                        }
                        .sharedBackgroundVisibility(.hidden)
                    }
                    .toolbarBackground(.hidden, for: .navigationBar)
                    .scrollEdgeEffectHidden(true, for: .top)
            } else {
                content.barBesidePanel(isOpenDuo, isTitleLarge: isSplit)
            }
        }
    }
#endif

/// A row of a list that opens an item. Beside the open item it has a rounded highlight and no lines.
struct OpeningRow<Content: View>: View {
    let isOpen: Bool
    let isSplit: Bool
    /// It stands out from the rows under it.
    var isCard = false
    let onOpen: () -> Void
    @ViewBuilder let content: Content

    var body: some View {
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
        // The lines start at the same place, also under a row that starts with a symbol.
        .alignmentGuide(.listRowSeparatorLeading) { _ in 0 }
        .listRowSeparator(isSplit || isCard ? .hidden : .automatic)
        .listRowInsets(EdgeInsets(top: 6, leading: 20, bottom: 6, trailing: 20))
        .panelRowBackground(
            isOpen && isSplit
                ? Palette.accent.opacity(0.18) : isCard ? (isSplit ? Palette.page : Palette.sunk) : Color.clear)
    }
}
