import SwiftUI

#if os(macOS)
    import AppKit
#else
    import UIKit
#endif

/// One colour with a value for each appearance. The values are in `PaletteName`. A swatch is a fixed pair of hex values, so it can be checked without a display.
public struct ThemeSwatch: Hashable, Sendable {
    public let light: UInt32
    public let dark: UInt32
    /// The dark value in a sheet, which lies above the page and is lighter than it (ADR 0275). Nil is the same as `dark`. The
    /// Mac has no such level.
    public let raised: UInt32?

    public init(light: UInt32, dark: UInt32, raised: UInt32? = nil) {
        self.light = light
        self.dark = dark
        self.raised = raised
    }

    /// The colour for one scheme, whatever the app shows. For the previews of the palettes.
    func fixed(_ scheme: ColorScheme) -> Color {
        let hex = scheme == .dark ? dark : light
        return Color(
            .sRGB, red: Double((hex >> 16) & 0xff) / 255, green: Double((hex >> 8) & 0xff) / 255,
            blue: Double(hex & 0xff) / 255)
    }

    /// One value for both schemes, from "#rrggbb". Nil for anything else.
    init?(hex: String) {
        guard hex.count == 7, hex.hasPrefix("#"), let value = UInt32(hex.dropFirst(), radix: 16) else { return nil }
        self.init(light: value, dark: value)
    }

    func hex(_ scheme: ColorScheme) -> String { String(format: "#%06x", scheme == .dark ? dark : light) }

    /// A colour moved toward black or white, by as little as it takes to have a contrast of `least` on every surface.
    static func readable(_ hex: UInt32, on surfaces: [UInt32], _ least: Double, toward end: UInt32) -> UInt32 {
        for step in 0..<50 {
            let mixed = mix(hex, end, Double(step) / 50)
            if surfaces.allSatisfy({ contrast(mixed, $0) >= least }) { return mixed }
        }
        return end
    }

    private static func parts(_ hex: UInt32) -> [Double] { [16, 8, 0].map { Double((hex >> $0) & 0xff) } }

    private static func mix(_ a: UInt32, _ b: UInt32, _ share: Double) -> UInt32 {
        zip(parts(a), parts(b)).reduce(0) { $0 << 8 | UInt32(($1.0 + ($1.1 - $1.0) * share).rounded()) }
    }

    /// WCAG's contrast ratio.
    private static func contrast(_ a: UInt32, _ b: UInt32) -> Double {
        func luminance(_ hex: UInt32) -> Double {
            let c = parts(hex).map { part -> Double in
                let c = part / 255
                return c <= 0.04045 ? c / 12.92 : pow((c + 0.055) / 1.055, 2.4)
            }
            return 0.2126 * c[0] + 0.7152 * c[1] + 0.0722 * c[2]
        }
        let (x, y) = (luminance(a), luminance(b))
        return (max(x, y) + 0.05) / (min(x, y) + 0.05)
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
                    guard trait.userInterfaceStyle == .dark else { return Self.rgb(light) }
                    return Self.rgb(trait.userInterfaceLevel == .elevated ? raised ?? dark : dark)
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
    public static let neutralFill = ThemeSwatch(light: 0x58546a, dark: 0x636369)
}

/// The app's colours, in the palette and with the accent the user chose (ADR 0127, 0274). Screens take their colours from here, not from hex values or
/// system defaults. A view that reads one is drawn again when the palette changes.
@MainActor
public enum Palette {
    private static var swatches: SwatchSet { Appearance.shared.swatches }

    public static var page: Color { swatches.panel.color }
    public static var sunk: Color { swatches.sunk.color }
    /// `sunk` for a box that can also be in a Mac dialog. The Mac has no raised level, so in dark the box lightens what is
    /// behind it: the same as `sunk` on the black page, and lighter than the dialog's grey (ADR 0276). A form's rows do so
    /// by themselves.
    static var card: Color {
        #if os(macOS)
            let light = NSColor(swatches.sunk.fixed(.light))
            return Color(
                nsColor: NSColor(name: nil) { appearance in
                    appearance.bestMatch(from: [.darkAqua, .aqua]) == .darkAqua ? NSColor(white: 1, alpha: 0.08) : light
                })
        #else
            sunk
        #endif
    }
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
