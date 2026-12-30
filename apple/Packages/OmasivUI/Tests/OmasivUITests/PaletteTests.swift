import Foundation
import Testing

@testable import OmasivUI

/// WCAG relative luminance and contrast ratio, for checking the palette. Pressroom keeps 4.5:1 for text and accent on
/// the panel in every palette, and the same bar applies here.
private func luminance(_ hex: UInt32) -> Double {
    func channel(_ value: UInt32) -> Double {
        let c = Double(value) / 255
        return c <= 0.03928 ? c / 12.92 : Foundation.pow((c + 0.055) / 1.055, 2.4)
    }
    let r = channel((hex >> 16) & 0xff)
    let g = channel((hex >> 8) & 0xff)
    let b = channel(hex & 0xff)
    return 0.2126 * r + 0.7152 * g + 0.0722 * b
}

private func contrast(_ a: UInt32, _ b: UInt32) -> Double {
    let (hi, lo) = (max(luminance(a), luminance(b)), min(luminance(a), luminance(b)))
    return (hi + 0.05) / (lo + 0.05)
}

@Suite("Palettes")
struct PaletteTests {
    @Test(arguments: PaletteName.allCases)
    func everyPaletteIsReadable(_ name: PaletteName) {
        let colors = name.swatches
        for surface in [colors.panel, colors.sunk] {
            for ink in [colors.text, colors.muted, colors.accent, colors.red] {
                #expect(contrast(ink.light, surface.light) >= 4.5)
                #expect(contrast(ink.dark, surface.dark) >= 4.5)
            }
        }
        #expect(contrast(colors.accentInk.light, colors.accent.light) >= 4.5)
        #expect(contrast(colors.accentInk.dark, colors.accent.dark) >= 4.5)
        for fill in [colors.accentFill, Swatches.dangerFill, Swatches.neutralFill] {
            #expect(contrast(0xffffff, fill.light) >= 4.5)
            #expect(contrast(0xffffff, fill.dark) >= 4.5)
        }
    }

    /// A card in a sheet lies on dark glass, which is a grey of about 0x1c1c1e at full height. It is lighter than that, and
    /// everything on it can still be read (ADR 0275).
    @Test(arguments: PaletteName.allCases)
    func aCardInASheetStandsOutAndIsReadable(_ name: PaletteName) throws {
        for accent in [nil, 0x5b54c8, 0xff0000, 0x808080] as [UInt32?] {
            let colors = name.swatches(accent: accent.map { ThemeSwatch(light: $0, dark: $0) })
            let card = try #require(colors.sunk.raised)
            #expect(contrast(card, 0x1c1c1e) >= 1.15)
            #expect(contrast(colors.line.raised ?? colors.line.dark, card) >= 1.25)
            for ink in [colors.text, colors.muted, colors.accent, colors.red] {
                #expect(contrast(ink.dark, card) >= 4.5)
            }
        }
    }

    /// Whatever the user picks can be read: 4.5:1 on the page and on cards, and 7:1 with high contrast (ADR 0274).
    @Test(arguments: [0x000000, 0xffffff, 0xffff00, 0x808080, 0xff0000, 0x00ff00, 0x0000ff, 0x5b54c8, 0xff2d55] as [UInt32])
    func aPickedAccentIsReadableInBothPalettes(_ hex: UInt32) {
        for (name, least) in [(PaletteName.standard, 4.5), (.contrast, 7)] {
            let colors = name.swatches(accent: ThemeSwatch(light: hex, dark: hex))
            for surface in [colors.panel, colors.sunk] {
                #expect(contrast(colors.accent.light, surface.light) >= least)
                #expect(contrast(colors.accent.dark, surface.dark) >= least)
            }
            #expect(contrast(colors.accentInk.light, colors.accent.light) >= 4.5)
            #expect(contrast(colors.accentInk.dark, colors.accent.dark) >= 4.5)
            #expect(contrast(0xffffff, colors.accentFill.dark) >= 4.5)
            #expect(colors.panel == name.swatches.panel && colors.text == name.swatches.text)
        }
    }

    @Test func aPickedAccentThatCanBeReadStaysAsItIs() {
        let mine = ThemeSwatch(light: 0x5b54c8, dark: 0xa39cff)
        #expect(PaletteName.standard.swatches(accent: mine).accent == mine)
        #expect(PaletteName.standard.swatches(accent: nil) == .standard)
    }

    /// Pressroom's values, from ui/theme/src/tokens.ts, but the dark pages and greys (ADR 0273): panel, sunk, line, text, muted, accent, accentInk.
    @Test(
        arguments: [
            (
                PaletteName.standard, [0xfaf7f0, 0xefe9dd, 0xddd5c5, 0x1e1b26, 0x58546a, 0x5b54c8, 0xffffff],
                [0x000000, 0x141416, 0x2c2c31, 0xf2f2f4, 0xa8a8b0, 0xa39cff, 0x0f0d1c]
            ),
            (
                .contrast, [0xffffff, 0xf0f0f0, 0x000000, 0x000000, 0x1a1a1a, 0x0000b8, 0xffffff],
                [0x000000, 0x121212, 0xffffff, 0xffffff, 0xf0f0f0, 0xffff4d, 0x000000]
            ),
        ] as [(PaletteName, [UInt32], [UInt32])])
    func thePalettesHaveTheirValues(_ name: PaletteName, light: [UInt32], dark: [UInt32]) {
        let c = name.swatches
        let all = [c.panel, c.sunk, c.line, c.text, c.muted, c.accent, c.accentInk]
        #expect(all.map(\.light) == light)
        #expect(all.map(\.dark) == dark)
        #expect(c.red == ThemeSwatch(light: 0xb42318, dark: 0xffa199))
    }
}
