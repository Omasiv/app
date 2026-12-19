/// The palettes the user can choose, with Pressroom's names and values (`ui/theme/src/tokens.ts`, ADR 0127).
public enum PaletteName: String, CaseIterable, Identifiable, Sendable {
    case standard = "default"
    case paper
    case slate
    case contrast

    public var id: String { rawValue }

    var title: String {
        switch self {
        case .standard: "Default"
        case .paper: "Paper"
        case .slate: "Slate"
        case .contrast: "Contrast"
        }
    }

    var swatches: SwatchSet {
        switch self {
        case .standard: .standard
        case .paper: .paper
        case .slate: .slate
        case .contrast: .contrast
        }
    }
}

/// One palette's colours.
struct SwatchSet: Equatable, Sendable {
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

    static let standard = SwatchSet(
        panel: ThemeSwatch(light: 0xfaf7f0, dark: 0x1e1b26), sunk: ThemeSwatch(light: 0xefe9dd, dark: 0x272431),
        line: ThemeSwatch(light: 0xddd5c5, dark: 0x383445), text: ThemeSwatch(light: 0x1e1b26, dark: 0xefeae0),
        muted: ThemeSwatch(light: 0x58546a, dark: 0xb5b0c0), accent: ThemeSwatch(light: 0x5b54c8, dark: 0xa39cff),
        accentInk: ThemeSwatch(light: 0xffffff, dark: 0x17142b))
    static let paper = SwatchSet(
        panel: ThemeSwatch(light: 0xf5eedf, dark: 0x211d15), sunk: ThemeSwatch(light: 0xece4d1, dark: 0x2b261c),
        line: ThemeSwatch(light: 0xcfc2a2, dark: 0x433b2c), text: ThemeSwatch(light: 0x2b2317, dark: 0xeee5d2),
        muted: ThemeSwatch(light: 0x5b4d38, dark: 0xbdb29b), accent: ThemeSwatch(light: 0x8a4b1f, dark: 0xe6aa72),
        accentInk: ThemeSwatch(light: 0xffffff, dark: 0x1f1408))
    static let slate = SwatchSet(
        panel: ThemeSwatch(light: 0xf3f6fa, dark: 0x141a23), sunk: ThemeSwatch(light: 0xe5ebf3, dark: 0x1c2430),
        line: ThemeSwatch(light: 0xc6d1df, dark: 0x2f3b4d), text: ThemeSwatch(light: 0x16202e, dark: 0xe3eaf3),
        muted: ThemeSwatch(light: 0x475567, dark: 0xa7b4c5), accent: ThemeSwatch(light: 0x2a5bd7, dark: 0x93b8ff),
        accentInk: ThemeSwatch(light: 0xffffff, dark: 0x0c1730))
    static let contrast = SwatchSet(
        panel: ThemeSwatch(light: 0xffffff, dark: 0x000000), sunk: ThemeSwatch(light: 0xf0f0f0, dark: 0x121212),
        line: ThemeSwatch(light: 0x000000, dark: 0xffffff), text: ThemeSwatch(light: 0x000000, dark: 0xffffff),
        muted: ThemeSwatch(light: 0x1a1a1a, dark: 0xf0f0f0), accent: ThemeSwatch(light: 0x0000b8, dark: 0xffff4d),
        accentInk: ThemeSwatch(light: 0xffffff, dark: 0x000000))
}
