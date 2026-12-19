import SwiftUI

#if os(macOS)
    import AppKit
#else
    import UIKit
#endif

/// One colour with a value for each appearance. Values are Pressroom's default palette (`ui/theme/src/tokens.ts`), which
/// the brand README matches. A swatch is a fixed pair of hex values, so it can be checked without a display.
public struct ThemeSwatch: Equatable, Sendable {
    public let light: UInt32
    public let dark: UInt32

    public init(light: UInt32, dark: UInt32) {
        self.light = light
        self.dark = dark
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

/// The colours the app uses. Screens take their colours from here, not from hex values or system defaults.
public enum Swatches {
    /// The page: one surface, as Pressroom's flat design language (ADR 0084) has it.
    public static let panel = ThemeSwatch(light: 0xfaf7f0, dark: 0x1e1b26)
    /// A recessed surface for cards on the page.
    public static let sunk = ThemeSwatch(light: 0xefe9dd, dark: 0x272431)
    public static let line = ThemeSwatch(light: 0xddd5c5, dark: 0x383445)
    public static let text = ThemeSwatch(light: 0x1e1b26, dark: 0xefeae0)
    public static let muted = ThemeSwatch(light: 0x58546a, dark: 0xb5b0c0)
    public static let accent = ThemeSwatch(light: 0x5b54c8, dark: 0xa39cff)
    public static let accentInk = ThemeSwatch(light: 0xffffff, dark: 0x17142b)
    public static let red = ThemeSwatch(light: 0xb42318, dark: 0xffa199)

    // Fills behind the white icons the system draws on swipe actions. They are deep in both schemes: the dark scheme's
    // accent and red are pale, for text, and a white icon is lost on them.
    public static let dangerFill = ThemeSwatch(light: 0xb42318, dark: 0xc4321f)
    public static let accentFill = ThemeSwatch(light: 0x5b54c8, dark: 0x5b54c8)
    public static let neutralFill = ThemeSwatch(light: 0x58546a, dark: 0x6b6780)
}

/// The app's colours as SwiftUI colours.
public enum Palette {
    public static var page: Color { Swatches.panel.color }
    public static var sunk: Color { Swatches.sunk.color }
    public static var line: Color { Swatches.line.color }
    public static var text: Color { Swatches.text.color }
    public static var muted: Color { Swatches.muted.color }
    public static var accent: Color { Swatches.accent.color }
    public static var accentInk: Color { Swatches.accentInk.color }
    public static var red: Color { Swatches.red.color }
    public static var dangerFill: Color { Swatches.dangerFill.color }
    public static var accentFill: Color { Swatches.accentFill.color }
    public static var neutralFill: Color { Swatches.neutralFill.color }
}
