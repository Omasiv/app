import SwiftUI

/// The app's menus on the Mac, and on the iPad with their keys (ADR 0236). What they can do is on the front window's
/// `MenuBoard`.
public struct AppCommands: Commands {
    @FocusedValue(MenuBoard.self) private var board

    public init() {}

    public var body: some Commands {
        CommandGroup(replacing: .appSettings) { MenuItem(command: .settings, board: board) }
        // In place of New Window: the app has one window on the Mac.
        CommandGroup(replacing: .newItem) { MenuItems(commands: AppCommand.file, board: board) }
        CommandGroup(after: .textEditing) { MenuItem(command: .searchSites, board: board) }
        SidebarCommands()
        CommandGroup(after: .sidebar) { MenuItems(commands: AppCommand.view, board: board) }
        CommandMenu("Format") {
            MenuItems(commands: AppCommand.text, board: board)
            Divider()
            Menu("Turn Into") { MenuItems(commands: AppCommand.blocks, board: board) }
        }
        CommandMenu("Go") {
            MenuItems(commands: AppCommand.go, board: board)
            SitePages(board: board)
        }
        CommandMenu("Post") { MenuItems(commands: AppCommand.post, board: board) }
    }
}

private struct MenuItems: View {
    let commands: [AppCommand?]
    let board: MenuBoard?

    var body: some View {
        ForEach(Array(commands.enumerated()), id: \.offset) { _, command in
            if let command { MenuItem(command: command, board: board) } else { Divider() }
        }
    }
}

private struct MenuItem: View {
    let command: AppCommand
    let board: MenuBoard?

    /// Two items never have the same key, also with no window.
    private var shortcut: KeyboardShortcut? {
        if let board { return board.shortcut(for: command) }
        return MenuBoard.shortcut(for: command, focuses: false, isInText: false)
    }

    var body: some View {
        Button(command.title, systemImage: command.symbol) { board?.run(command) }
            .keyboardShortcut(shortcut)
            .disabled(board?.canRun(command) != true)
    }
}

/// The open site's pages, under the app's own.
private struct SitePages: View {
    let board: MenuBoard?

    var body: some View {
        if let board, !board.pages.isEmpty {
            Divider()
            ForEach(board.pages) { page in
                Button(page.title, systemImage: page.symbol) { board.run(.page(page.destination)) }
                    .disabled(!board.canRun(.page(page.destination)))
            }
        }
    }
}
