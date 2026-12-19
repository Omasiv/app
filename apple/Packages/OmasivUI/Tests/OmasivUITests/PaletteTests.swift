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

@Suite("Palette")
struct PaletteTests {
    @Test func textOnThePanelIsReadableInBothSchemes() {
        #expect(contrast(Swatches.text.light, Swatches.panel.light) >= 4.5)
        #expect(contrast(Swatches.text.dark, Swatches.panel.dark) >= 4.5)
    }

    @Test func mutedTextOnThePanelIsReadableInBothSchemes() {
        #expect(contrast(Swatches.muted.light, Swatches.panel.light) >= 4.5)
        #expect(contrast(Swatches.muted.dark, Swatches.panel.dark) >= 4.5)
    }

    @Test func accentOnThePanelIsReadableInBothSchemes() {
        #expect(contrast(Swatches.accent.light, Swatches.panel.light) >= 4.5)
        #expect(contrast(Swatches.accent.dark, Swatches.panel.dark) >= 4.5)
    }

    @Test func labelOnTheAccentFillIsReadableInBothSchemes() {
        #expect(contrast(Swatches.accentInk.light, Swatches.accent.light) >= 4.5)
        #expect(contrast(Swatches.accentInk.dark, Swatches.accent.dark) >= 4.5)
    }

    @Test func errorTextOnThePanelIsReadableInBothSchemes() {
        #expect(contrast(Swatches.red.light, Swatches.panel.light) >= 4.5)
        #expect(contrast(Swatches.red.dark, Swatches.panel.dark) >= 4.5)
    }

    @Test func theWhiteIconOnASwipeActionIsReadableInBothSchemes() {
        for fill in [Swatches.dangerFill, Swatches.accentFill, Swatches.neutralFill] {
            #expect(contrast(0xffffff, fill.light) >= 4.5)
            #expect(contrast(0xffffff, fill.dark) >= 4.5)
        }
    }

    @Test func accentMatchesPressroomsDefault() {
        // Pressroom ui/theme/src/tokens.ts: accent #5b54c8 (light), #a39cff (dark).
        #expect(Swatches.accent == ThemeSwatch(light: 0x5b54c8, dark: 0xa39cff))
    }
}
