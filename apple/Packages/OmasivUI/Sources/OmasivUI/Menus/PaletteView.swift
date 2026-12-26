import OmasivKit
import SwiftUI

extension View {
    /// The command palette over the window, near its top (ADR 0237). `onChoose` runs once it has closed.
    func commandPalette(model: AppModel, onChoose: @escaping (CommandPalette.Choice) -> Void) -> some View {
        modifier(PalettePlace(model: model, onChoose: onChoose))
    }
}

private struct PalettePlace: ViewModifier {
    let model: AppModel
    let onChoose: (CommandPalette.Choice) -> Void
    @Environment(MenuBoard.self) private var menus: MenuBoard?

    func body(content: Content) -> some View {
        content
            .overlay {
                if let menus, let palette = menus.palette {
                    ZStack(alignment: .top) {
                        Color.black.opacity(0.12)
                            .ignoresSafeArea()
                            .contentShape(Rectangle())
                            .onTapGesture { menus.closePalette() }
                            .accessibilityHidden(true)
                        PaletteView(model: model, palette: palette, pages: menus.pages, onClose: menus.closePalette) {
                            menus.choose($0, else: onChoose)
                        }
                        .frame(maxWidth: 580)
                        .padding(.horizontal, 20)
                        .padding(.top, 48)
                    }
                    .transition(.opacity)
                }
            }
            .animation(.easeOut(duration: 0.12), value: menus?.palette == nil)
            // ⇧⌘K works everywhere. In the text the menu item has it, as ⌘K is Link there.
            .background {
                Button(AppCommand.palette.title) { menus?.run(.palette) }
                    .keyboardShortcut(MenuBoard.paletteInText)
                    .disabled(menus?.canRun(.palette) != true || menus?.isInText == true)
                    .opacity(0)
                    .accessibilityHidden(true)
            }
    }
}

private struct PaletteView: View {
    let model: AppModel
    @Bindable var palette: CommandPalette
    let pages: [MenuBoard.Page]
    let onClose: () -> Void
    let onChoose: (CommandPalette.Choice) -> Void

    @State private var height: CGFloat = 0
    @FocusState private var isTyping: Bool

    private var content: CommandPalette.Content {
        CommandPalette.Content(
            pages: pages, sites: model.sites, notes: model.notes ?? [], links: model.savedItems ?? [], maps: model.maps ?? [])
    }

    var body: some View {
        let groups = palette.groups(content)
        let current = palette.current(in: groups)
        VStack(spacing: 0) {
            HStack(spacing: 10) {
                Image(systemName: "magnifyingglass").foregroundStyle(Palette.muted).accessibilityHidden(true)
                TextField(
                    "Command palette", text: $palette.typed,
                    prompt: Text("Search commands, posts and your Library").foregroundStyle(.secondary)
                )
                .labelsHidden()
                .textFieldStyle(.plain)
                .font(.title3)
                .autocorrectionDisabled()
                #if os(iOS)
                    .textInputAutocapitalization(.never)
                #endif
                .submitLabel(.go)
                .focused($isTyping)
                .onSubmit { if let current { onChoose(current.choice) } }
                .onKeyPress(keys: [.upArrow, .downArrow]) { press in
                    palette.move(by: press.key == .downArrow ? 1 : -1, in: groups)
                    if let now = palette.current(in: groups) { AccessibilityNotification.Announcement(now.title).post() }
                    return .handled
                }
                .onKeyPress(.escape) {
                    onClose()
                    return .handled
                }
                if palette.posts.isRunning { ProgressView().controlSize(.small) }
            }
            .padding(.horizontal, 18)
            .padding(.vertical, 14)
            Divider()
            list(groups, current: current)
        }
        #if os(macOS)
            .onExitCommand(perform: onClose)
        #endif
        .modifier(GlassPanel())
        .shadow(color: .black.opacity(0.2), radius: 24, y: 8)
        .accessibilityAddTraits(.isModal)
        .task { isTyping = true }
        // The Library may not have been opened yet.
        .task { if model.notes == nil || model.savedItems == nil || model.maps == nil { await model.readLibrary() } }
        .task(id: palette.posts.words) {
            let (model, limit) = (model, CommandPalette.postLimit)
            await palette.posts.run {
                try await model.client.search(model.sites.filter { model.client.hasClone($0) }, text: $0, limit: limit)
            }
        }
    }

    private func list(_ groups: [CommandPalette.Group], current: CommandPalette.Row?) -> some View {
        ScrollViewReader { scroll in
            ScrollView {
                VStack(alignment: .leading, spacing: 2) {
                    ForEach(groups) { group in
                        Text(group.title)
                            .font(.footnote.weight(.semibold))
                            .foregroundStyle(Palette.muted)
                            .padding(.horizontal, 10)
                            .padding(.top, 8)
                            .accessibilityAddTraits(.isHeader)
                        ForEach(group.rows) { row in
                            PaletteRow(row: row, isPicked: row.id == current?.id) { onChoose(row.choice) }.id(row.id)
                        }
                    }
                    if groups.isEmpty, !palette.posts.isRunning {
                        Text("Nothing found").foregroundStyle(Palette.muted).frame(maxWidth: .infinity).padding(20)
                    }
                    ForEach(notes, id: \.self) {
                        Text($0).font(.footnote).foregroundStyle(Palette.muted).padding(.horizontal, 10).padding(.top, 6)
                    }
                }
                .padding(8)
                .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { height = $0 }
            }
            // As tall as its rows, up to a limit, and shorter over a keyboard.
            .frame(maxHeight: min(height, 420))
            .onChange(of: current?.id) { _, id in if let id { scroll.scrollTo(id) } }
        }
    }

    /// What the search for posts left out, or why it failed.
    private var notes: [String] {
        guard palette.posts.isOn, !palette.posts.isRunning else { return [] }
        if let problem = palette.posts.problem { return ["The posts couldn't be searched: \(problem)"] }
        return SitesSearch.notes(
            palette.posts.page, sites: model.sites, missing: model.sites.filter { !model.client.hasClone($0) })
    }
}

private struct PaletteRow: View {
    let row: CommandPalette.Row
    let isPicked: Bool
    let onChoose: () -> Void

    var body: some View {
        Button(action: onChoose) {
            HStack(spacing: 10) {
                Image(systemName: row.symbol).foregroundStyle(Palette.accent).frame(width: 22)
                Text(row.title).foregroundStyle(Palette.text).lineLimit(1).layoutPriority(1)
                Spacer(minLength: 8)
                if let shortcut = row.shortcut {
                    Text(shortcut.signs).foregroundStyle(Palette.muted)
                } else if !row.detail.isEmpty {
                    Text(row.detail).font(.footnote).foregroundStyle(Palette.muted).lineLimit(1)
                }
            }
            .padding(.horizontal, 10)
            #if os(iOS)
                .frame(minHeight: 44)
            #else
                .padding(.vertical, 7)
            #endif
            .background(isPicked ? Palette.accent.opacity(0.18) : .clear, in: RoundedRectangle(cornerRadius: 10))
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
        .accessibilityAddTraits(isPicked ? .isSelected : [])
    }
}

extension KeyboardShortcut {
    /// The keys as a menu writes them: "⇧⌘P".
    var signs: String {
        [(EventModifiers.control, "⌃"), (.option, "⌥"), (.shift, "⇧"), (.command, "⌘")]
            .filter { modifiers.contains($0.0) }.map(\.1).joined() + String(key.character).uppercased()
    }
}
