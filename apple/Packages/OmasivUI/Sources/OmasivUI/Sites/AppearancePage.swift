import SwiftUI

/// Light or dark, the palette and the accent. They stay on this device (ADR 0127, 0274).
struct AppearancePage: View {
    let model: AppModel
    @Environment(\.layoutTarget) private var layoutTarget
    @Environment(\.colorScheme) private var scheme
    @State private var problem: String?
    #if os(iOS)
        @State private var picksColour = false
    #endif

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
            }
            .listRowBackground(Palette.sunk)
            Section {
                #if os(macOS)
                    LabeledContent("Accent") { accents.fixedSize() }
                    ColorPicker(
                        "Colour",
                        selection: Binding(
                            get: { PictureFill.color(shownAccent) }, set: { pick(PictureFill.hex($0)) }),
                        supportsOpacity: false)
                #else
                    accents
                    LabeledContent("Colour") {
                        Button {
                            picksColour = true
                        } label: {
                            FillCircle(fill: .solid(shownAccent))
                        }
                        .buttonStyle(.plain)
                        .accessibilityLabel("Accent colour")
                        .accessibilityValue(shownAccent)
                        .accessibilityHint("Opens the colours")
                    }
                #endif
            } header: {
                Text("Accent")
            } footer: {
                #if os(macOS)
                    Text(
                        "System is the accent in System Settings. A colour that is hard to read is made darker or lighter. The theme, palette and accent apply to this device only."
                    )
                #else
                    Text(
                        "A colour that is hard to read is made darker or lighter. The theme, palette and accent apply to this device only."
                    )
                #endif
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
            .sheet(isPresented: $picksColour) {
                ColourSheet(title: "Accent", hex: shownAccent) { pick($0) }
            }
        #endif
    }

    private var themes: some View { ThemeSegments(model: model) { problem = $0 } }

    private var accents: some View {
        PillSegments(
            title: "Accent", options: AccentChoice.offered, label: \.title,
            selection: Binding(
                get: { model.appearance.accent }, set: { choice in save { try model.setAccent(choice) } }))
    }

    /// The colour the user picked, as picked; otherwise the accent on screen.
    private var shownAccent: String {
        let look = model.appearance
        return look.accent == .custom ? look.accentColour : look.swatches.accent.hex(scheme)
    }

    private func pick(_ hex: String) { save { try model.setAccentColour(hex) } }

    private func card(_ palette: PaletteName) -> some View {
        let isSelected = model.appearance.palette == palette
        return Button {
            choose(palette)
        } label: {
            VStack(alignment: .leading, spacing: 8) {
                PalettePreview(colors: model.appearance.swatches(of: palette))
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
                PalettePreview(colors: model.appearance.swatches(of: palette))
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
    let colors: SwatchSet

    var body: some View {
        HStack(spacing: 0) {
            half(.light)
            half(.dark)
        }
        .accessibilityHidden(true)
    }

    private func half(_ scheme: ColorScheme) -> some View {
        GeometryReader { proxy in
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
