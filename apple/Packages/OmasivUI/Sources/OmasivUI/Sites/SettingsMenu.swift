import OmasivKit

/// The settings' groups, for the sidebar of the Mac and the iPad and for the list on the iPhone and the Duo.
enum SettingsMenu {
    struct Item: Identifiable {
        let route: SettingsRoute
        let title: String
        let symbol: String

        var id: SettingsRoute { route }
    }

    struct Group: Identifiable {
        let title: String
        let items: [Item]

        var id: String { title }
    }

    /// Only the Mac has a key for every app (ADR 0261).
    private static var capture: [Item] {
        #if os(macOS)
            [Item(route: .capture, title: "Capture", symbol: "square.and.pencil")]
        #else
            []
        #endif
    }

    static var groups: [Group] {
        [
            Group(
                title: "Accounts",
                items: [
                    Item(route: .accounts, title: "Git accounts", symbol: "person.crop.circle"),
                    Item(route: .repositories, title: "Library & Reader", symbol: "books.vertical"),
                ]),
            Group(
                title: "Services",
                items: Service.shown.map { Item(route: .service($0), title: $0.title, symbol: $0.symbol) }
                    + [Item(route: .deployHosts, title: "Deploy hosts", symbol: "paperplane")]),
            Group(
                title: "App",
                items: [
                    Item(route: .appearance, title: "Appearance", symbol: "paintpalette"),
                    Item(route: .notifications, title: "Notifications", symbol: "bell"),
                    Item(route: .spotlight, title: "Spotlight", symbol: "magnifyingglass"),
                    Item(route: .widgets, title: "Widgets", symbol: "square.grid.2x2"),
                ] + capture + [
                    Item(route: .sync, title: "Sync & offline", symbol: "arrow.triangle.2.circlepath"),
                    Item(route: .about, title: "About", symbol: "info.circle"),
                ]),
        ]
    }
}
