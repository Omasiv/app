import OmasivEditor
import SwiftUI

extension EditorTheme {
    /// The app's palette and the user's reading options (ADR 0134).
    @MainActor
    static func app(_ appearance: Appearance, size: DynamicTypeSize) -> EditorTheme {
        struct Name: Hashable {
            let palette: PaletteName
            let size: DynamicTypeSize
            let reading: [String]
        }
        let reading = appearance.reading
        return EditorTheme(
            name: Name(
                palette: appearance.palette, size: size,
                reading: [
                    reading.percent, reading.typeface.rawValue, reading.spacing.rawValue, reading.width.rawValue,
                ]),
            body: reading.font(.body),
            headings: [reading.font(.title2), reading.font(.title3), reading.font(.headline)],
            code: reading.font(.callout, mono: true), lineSpacing: reading.spacing.points,
            column: reading.width.points, text: Palette.text, muted: Palette.muted, accent: Palette.accent,
            shade: Palette.sunk, page: Palette.page)
    }
}
