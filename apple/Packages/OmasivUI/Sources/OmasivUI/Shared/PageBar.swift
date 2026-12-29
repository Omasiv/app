import SwiftUI

/// A page's bar, in the order every page has (ADR 0265): the main action, sync or refresh in a capsule of its own, the page's
/// tools, and ⋯ last.
///
/// On iOS 27 the ⋯ is the system's, which also takes the tools that do not fit, those with the lowest `barPriority` first.
/// Elsewhere it is a menu of our own in the same place.
struct PageBar<Main: ToolbarContent, Status: View, Tools: ToolbarContent, More: View>: ToolbarContent {
    /// Whether there is a sync or refresh button now. An empty one would leave a gap.
    let showsStatus: Bool
    /// Whether the ⋯ menu has anything in it.
    let hasMore: Bool
    @ToolbarContentBuilder let main: Main
    @ViewBuilder let status: Status
    @ToolbarContentBuilder let tools: Tools
    /// The menu's actions. The system's menu can't be disabled, so an action that can't run now is disabled itself.
    @ViewBuilder let more: More

    var body: some ToolbarContent {
        main.barPriority(.main)
        if showsStatus {
            ToolbarItem(placement: .primaryAction) { status }
            if #available(anyAppleOS 26, *) { ToolbarSpacer(.fixed, placement: .primaryAction) }
        }
        tools
        if hasMore { menu }
    }

    @ToolbarContentBuilder
    private var menu: some ToolbarContent {
        #if os(iOS)
            if #available(iOS 27, *) {
                // A list and the item open beside it share one menu, so each has its own part of it.
                ToolbarOverflowMenu { Section { more } }
            } else {
                ownMenu
            }
        #else
            ownMenu
        #endif
    }

    private var ownMenu: some ToolbarContent {
        ToolbarItem(placement: .primaryAction) {
            OwnMoreMenu { more }
        }
    }
}

/// The ⋯ menu where the system makes none: on the Mac, before iOS 27, and in the header over a list.
struct OwnMoreMenu<Items: View>: View {
    @ViewBuilder let items: Items

    var body: some View {
        Menu {
            items
        } label: {
            Label("More", systemImage: "ellipsis")
        }
        .menuIndicator(.hidden)
        .help("More")
    }
}

/// The main action of a page that has none.
struct NoMainAction: ToolbarContent {
    var body: some ToolbarContent {
        if false { ToolbarItem { EmptyView() } }
    }
}

extension PageBar where Main == NoMainAction {
    /// The bar of a page without a main action.
    init(
        showsStatus: Bool, hasMore: Bool, @ViewBuilder status: () -> Status,
        @ToolbarContentBuilder tools: () -> Tools, @ViewBuilder more: () -> More
    ) {
        self.init(
            showsStatus: showsStatus, hasMore: hasMore, main: NoMainAction.init, status: status, tools: tools, more: more)
    }
}

extension PageBar where Main == NoMainAction, Status == EmptyView {
    /// The bar of a page with only its tools and the menu.
    init(hasMore: Bool, @ToolbarContentBuilder tools: () -> Tools, @ViewBuilder more: () -> More) {
        self.init(showsStatus: false, hasMore: hasMore, status: { EmptyView() }, tools: tools, more: more)
    }
}

extension PageBar where Status == EmptyView {
    /// The bar of a page that has nothing to sync or refresh.
    init(
        hasMore: Bool, @ToolbarContentBuilder main: () -> Main, @ToolbarContentBuilder tools: () -> Tools,
        @ViewBuilder more: () -> More
    ) {
        self.init(showsStatus: false, hasMore: hasMore, main: main, status: { EmptyView() }, tools: tools, more: more)
    }
}

/// How long a button stays in a bar that runs out of room. The lowest goes into the ⋯ menu first.
enum BarPriority {
    case main, high, normal, low
}

extension ToolbarContent {
    @MainActor @ToolbarContentBuilder
    func barPriority(_ priority: BarPriority) -> some ToolbarContent {
        if #available(iOS 27, macOS 27, *) {
            visibilityPriority(priority.system)
        } else {
            self
        }
    }
}

@available(iOS 27, macOS 27, *)
extension BarPriority {
    var system: ToolbarItemVisibilityPriority {
        switch self {
        case .main: .init(higherThan: .high)
        case .high: .high
        case .normal: .automatic
        case .low: .low
        }
    }
}
