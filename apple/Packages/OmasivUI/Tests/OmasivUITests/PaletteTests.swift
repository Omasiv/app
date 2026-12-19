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

    /// Pressroom's values, from ui/theme/src/tokens.ts: panel, sunk, line, text, muted, accent, accentInk.
    @Test(
        arguments: [
            (
                PaletteName.standard, [0xfaf7f0, 0xefe9dd, 0xddd5c5, 0x1e1b26, 0x58546a, 0x5b54c8, 0xffffff],
                [0x1e1b26, 0x272431, 0x383445, 0xefeae0, 0xb5b0c0, 0xa39cff, 0x17142b]
            ),
            (
                .paper, [0xf5eedf, 0xece4d1, 0xcfc2a2, 0x2b2317, 0x5b4d38, 0x8a4b1f, 0xffffff],
                [0x211d15, 0x2b261c, 0x433b2c, 0xeee5d2, 0xbdb29b, 0xe6aa72, 0x1f1408]
            ),
            (
                .slate, [0xf3f6fa, 0xe5ebf3, 0xc6d1df, 0x16202e, 0x475567, 0x2a5bd7, 0xffffff],
                [0x141a23, 0x1c2430, 0x2f3b4d, 0xe3eaf3, 0xa7b4c5, 0x93b8ff, 0x0c1730]
            ),
            (
                .contrast, [0xffffff, 0xf0f0f0, 0x000000, 0x000000, 0x1a1a1a, 0x0000b8, 0xffffff],
                [0x000000, 0x121212, 0xffffff, 0xffffff, 0xf0f0f0, 0xffff4d, 0x000000]
            ),
        ] as [(PaletteName, [UInt32], [UInt32])])
    func thePalettesArePressrooms(_ name: PaletteName, light: [UInt32], dark: [UInt32]) {
        let c = name.swatches
        let all = [c.panel, c.sunk, c.line, c.text, c.muted, c.accent, c.accentInk]
        #expect(all.map(\.light) == light)
        #expect(all.map(\.dark) == dark)
        #expect(c.red == ThemeSwatch(light: 0xb42318, dark: 0xffa199))
    }
}
