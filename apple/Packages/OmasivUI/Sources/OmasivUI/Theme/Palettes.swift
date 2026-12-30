/// The palettes the user can choose (ADR 0274). The light values are Pressroom's (`ui/theme/src/tokens.ts`, ADR 0127), and
/// the dark page is black (ADR 0273).
public enum PaletteName: String, CaseIterable, Identifiable, Sendable {
    case standard = "default"
    case contrast

    public var id: String { rawValue }

    var title: String {
        switch self {
        case .standard: "Default"
        case .contrast: "High Contrast"
        }
    }

    var swatches: SwatchSet {
        switch self {
        case .standard: .standard
        case .contrast: .contrast
        }
    }

    /// The palette with another accent, made darker in light and lighter in dark until it can be read (ADR 0274). Nil keeps
    /// the palette's own.
    func swatches(accent: ThemeSwatch?) -> SwatchSet {
        guard let accent else { return swatches }
        let own = swatches
        let least = self == .contrast ? 7 : 4.5
        return SwatchSet(
            panel: own.panel, sunk: own.sunk, line: own.line, text: own.text, muted: own.muted,
            accent: ThemeSwatch(
                light: ThemeSwatch.readable(accent.light, on: [own.panel.light, own.sunk.light], least, toward: 0x000000),
                dark: ThemeSwatch.readable(
                    accent.dark, on: [own.panel.dark, own.sunk.dark, own.sunk.raised ?? own.sunk.dark], least, toward: 0xffffff)),
            accentInk: ThemeSwatch(light: 0xffffff, dark: 0x000000))
    }
}

/// Where the accent comes from (ADR 0274).
public enum AccentChoice: String, CaseIterable, Identifiable, Sendable {
    /// The palette's own.
    case standard = "default"
    /// The one in the Mac's System Settings. An iPhone and an iPad have none.
    case system
    case custom

    public var id: String { rawValue }

    var title: String {
        switch self {
        case .standard: "Default"
        case .system: "System"
        case .custom: "Custom"
        }
    }

    static var offered: [AccentChoice] {
        #if os(macOS)
            allCases
        #else
            [.standard, .custom]
        #endif
    }
}

/// One palette's colours.
struct SwatchSet: Hashable, Sendable {
    /// The page: one surface, as Pressroom's flat design language (ADR 0084) has it.
    let panel: ThemeSwatch
    /// A recessed surface for cards on the page.
    let sunk: ThemeSwatch
    let line: ThemeSwatch
    let text: ThemeSwatch
    let muted: ThemeSwatch
    let accent: ThemeSwatch
    let accentInk: ThemeSwatch
    /// Problems look the same in every palette.
    let red = ThemeSwatch(light: 0xb42318, dark: 0xffa199)

    /// Behind a white icon on a swipe action, so it is the deep accent in both schemes.
    var accentFill: ThemeSwatch { ThemeSwatch(light: accent.light, dark: accent.light) }

    /// Dark is true black with neutral greys, and lilac only for highlights (ADR 0273).
    static let standard = SwatchSet(
        panel: ThemeSwatch(light: 0xfaf7f0, dark: 0x000000), sunk: ThemeSwatch(light: 0xefe9dd, dark: 0x141416, raised: 0x2a2a2e),
        line: ThemeSwatch(light: 0xddd5c5, dark: 0x2c2c31, raised: 0x45454c), text: ThemeSwatch(light: 0x1e1b26, dark: 0xf2f2f4),
        muted: ThemeSwatch(light: 0x58546a, dark: 0xa8a8b0), accent: ThemeSwatch(light: 0x5b54c8, dark: 0xa39cff),
        accentInk: ThemeSwatch(light: 0xffffff, dark: 0x0f0d1c))
    static let contrast = SwatchSet(
        panel: ThemeSwatch(light: 0xffffff, dark: 0x000000), sunk: ThemeSwatch(light: 0xf0f0f0, dark: 0x121212, raised: 0x2a2a2a),
        line: ThemeSwatch(light: 0x000000, dark: 0xffffff), text: ThemeSwatch(light: 0x000000, dark: 0xffffff),
        muted: ThemeSwatch(light: 0x1a1a1a, dark: 0xf0f0f0), accent: ThemeSwatch(light: 0x0000b8, dark: 0xffff4d),
        accentInk: ThemeSwatch(light: 0xffffff, dark: 0x000000))
}
