import SwiftUI

/// Light or dark, and the palette. Both stay on this device (ADR 0127).
struct AppearancePage: View {
    let model: AppModel
    @Environment(\.layoutTarget) private var layoutTarget
    @State private var problem: String?

    /// The wide targets show the palettes as a grid of cards, and the others as a list.
    private var hasGrid: Bool { [.mac, .iPad, .duoFull].contains(layoutTarget) }

    var body: some View {
        Form {
            Section("Theme") {
                #if os(macOS)
                    LabeledContent("Appearance") { themes.fixedSize() }
                #else
                    themes
                #endif
            }
            .listRowBackground(Palette.sunk)
            Section {
                if hasGrid {
                    LazyVGrid(columns: [GridItem(spacing: 12), GridItem(spacing: 12)], spacing: 12) {
                        ForEach(PaletteName.allCases) { card($0) }
                    }
                    .padding(.vertical, 4)
                } else {
                    ForEach(PaletteName.allCases) { row($0) }
                }
                if let problem { Text(problem).foregroundStyle(Palette.red) }
            } header: {
                Text("Palette")
            } footer: {
                Text("These settings apply to this device only.")
            }
            .listRowBackground(Palette.sunk)
            Section {
                ReadingOptions(model: model)
                Text("The old lighthouse keeper read by the window, one page for every turn of the lamp.")
                    .readingText(model.appearance.reading)
                    .foregroundStyle(Palette.text)
                    .padding(.vertical, 4)
            } header: {
                Text("Reading")
            } footer: {
                Text("For what you read, such as saved copies. Menus and lists keep the system's text.")
            }
            .listRowBackground(Palette.sunk)
        }
        .settingsForm()
        .navigationTitle("Appearance")
        #if os(iOS)
            .navigationBarTitleDisplayMode(.inline)
        #endif
    }

    private var themes: some View { ThemeSegments(model: model) { problem = $0 } }

    private func card(_ palette: PaletteName) -> some View {
        let isSelected = model.appearance.palette == palette
        return Button {
            choose(palette)
        } label: {
            VStack(alignment: .leading, spacing: 8) {
                PalettePreview(palette: palette)
                    .frame(height: 72)
                    .clipShape(RoundedRectangle(cornerRadius: 8))
                    .overlay {
                        RoundedRectangle(cornerRadius: 8)
                            .strokeBorder(isSelected ? Palette.accent : Palette.line, lineWidth: isSelected ? 2 : 1)
                    }
                name(palette, isSelected: isSelected)
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(isSelected ? .isSelected : [])
    }

    private func row(_ palette: PaletteName) -> some View {
        let isSelected = model.appearance.palette == palette
        return Button {
            choose(palette)
        } label: {
            HStack(spacing: 12) {
                PalettePreview(palette: palette)
                    .frame(width: 64, height: 36)
                    .clipShape(RoundedRectangle(cornerRadius: 6))
                    .overlay { RoundedRectangle(cornerRadius: 6).strokeBorder(Palette.line) }
                name(palette, isSelected: isSelected)
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(isSelected ? .isSelected : [])
    }

    private func name(_ palette: PaletteName, isSelected: Bool) -> some View {
        HStack {
            Text(palette.title)
                .foregroundStyle(Palette.text)
            Spacer()
            if isSelected {
                Image(systemName: "checkmark")
                    .fontWeight(.semibold)
                    .foregroundStyle(Palette.accent)
                    .accessibilityHidden(true)
            }
        }
    }

    private func choose(_ palette: PaletteName) { save { try model.setPalette(palette) } }

    private func save(_ change: () throws -> Void) {
        do {
            try change()
            problem = nil
        } catch {
            problem = AppModel.describe(error)
        }
    }
}

/// A palette's page with a title, a line of text and the accent: light on the left, dark on the right.
private struct PalettePreview: View {
    let palette: PaletteName

    var body: some View {
        HStack(spacing: 0) {
            half(.light)
            half(.dark)
        }
        .accessibilityHidden(true)
    }

    private func half(_ scheme: ColorScheme) -> some View {
        let colors = palette.swatches
        return GeometryReader { proxy in
            VStack(alignment: .leading, spacing: proxy.size.height * 0.12) {
                Capsule().fill(colors.text.fixed(scheme)).frame(width: proxy.size.width * 0.6)
                Capsule().fill(colors.muted.fixed(scheme)).frame(width: proxy.size.width * 0.75)
                Capsule().fill(colors.accent.fixed(scheme)).frame(width: proxy.size.width * 0.35)
            }
            .padding(proxy.size.height * 0.2)
        }
        .background(colors.panel.fixed(scheme))
    }
}
