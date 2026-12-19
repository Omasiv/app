import SwiftUI

#if os(macOS)
    import AppKit
#else
    import UIKit
#endif

/// One colour with a value for each appearance. Values are Pressroom's palettes (`ui/theme/src/tokens.ts`), which
/// the brand README matches. A swatch is a fixed pair of hex values, so it can be checked without a display.
public struct ThemeSwatch: Equatable, Sendable {
    public let light: UInt32
    public let dark: UInt32

    public init(light: UInt32, dark: UInt32) {
        self.light = light
        self.dark = dark
    }

    /// The colour for one scheme, whatever the app shows. For the previews of the palettes.
    func fixed(_ scheme: ColorScheme) -> Color {
        let hex = scheme == .dark ? dark : light
        return Color(
            .sRGB, red: Double((hex >> 16) & 0xff) / 255, green: Double((hex >> 8) & 0xff) / 255,
            blue: Double(hex & 0xff) / 255)
    }

    /// The colour that follows the system appearance.
    public var color: Color {
        #if os(macOS)
            Color(
                nsColor: NSColor(name: nil) { appearance in
                    Self.rgb(appearance.bestMatch(from: [.darkAqua, .aqua]) == .darkAqua ? dark : light)
                })
        #else
            Color(
                uiColor: UIColor { trait in
                    Self.rgb(trait.userInterfaceStyle == .dark ? dark : light)
                })
        #endif
    }

    #if os(macOS)
        private static func rgb(_ hex: UInt32) -> NSColor {
            NSColor(
                srgbRed: CGFloat((hex >> 16) & 0xff) / 255,
                green: CGFloat((hex >> 8) & 0xff) / 255,
                blue: CGFloat(hex & 0xff) / 255,
                alpha: 1)
        }
    #else
        private static func rgb(_ hex: UInt32) -> UIColor {
            UIColor(
                red: CGFloat((hex >> 16) & 0xff) / 255,
                green: CGFloat((hex >> 8) & 0xff) / 255,
                blue: CGFloat(hex & 0xff) / 255,
                alpha: 1)
        }
    #endif
}

/// The fills behind the white icons the system draws on swipe actions. They are deep in both schemes: the dark scheme's red
/// is pale, for text, and a white icon is lost on it. They are the same in every palette.
public enum Swatches {
    public static let dangerFill = ThemeSwatch(light: 0xb42318, dark: 0xc4321f)
    public static let neutralFill = ThemeSwatch(light: 0x58546a, dark: 0x6b6780)
}

/// The app's colours, in the palette the user chose (ADR 0127). Screens take their colours from here, not from hex values or
/// system defaults. A view that reads one is drawn again when the palette changes.
@MainActor
public enum Palette {
    private static var swatches: SwatchSet { Appearance.shared.palette.swatches }

    public static var page: Color { swatches.panel.color }
    public static var sunk: Color { swatches.sunk.color }
    public static var line: Color { swatches.line.color }
    public static var text: Color { swatches.text.color }
    public static var muted: Color { swatches.muted.color }
    public static var accent: Color { swatches.accent.color }
    public static var accentInk: Color { swatches.accentInk.color }
    public static var red: Color { swatches.red.color }
    public static var accentFill: Color { swatches.accentFill.color }
    public static var dangerFill: Color { Swatches.dangerFill.color }
    public static var neutralFill: Color { Swatches.neutralFill.color }
}
