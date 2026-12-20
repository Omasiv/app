import OmasivSync
import SwiftUI

#if os(macOS)
    import AppKit
#else
    import UIKit
#endif

/// How the text the user reads is set: a saved copy, its highlights and notes (ADR 0134). Menus and lists keep the system's
/// type.
public struct ReadingStyle: Equatable, Sendable {
    public enum Typeface: String, CaseIterable, Identifiable, Sendable {
        case system, serif, rounded, mono

        public var id: String { rawValue }
        var title: String { rawValue.capitalized }

        #if os(macOS)
            var design: NSFontDescriptor.SystemDesign {
                switch self {
                case .system: .default
                case .serif: .serif
                case .rounded: .rounded
                case .mono: .monospaced
                }
            }
        #else
            var design: UIFontDescriptor.SystemDesign {
                switch self {
                case .system: .default
                case .serif: .serif
                case .rounded: .rounded
                case .mono: .monospaced
                }
            }
        #endif
    }

    public enum Spacing: String, CaseIterable, Identifiable, Sendable {
        case compact, normal, relaxed

        public var id: String { rawValue }
        var title: String { rawValue.capitalized }
        /// The space between two lines.
        var points: CGFloat {
            switch self {
            case .compact: 0
            case .normal: 3
            case .relaxed: 9
            }
        }
    }

    public enum Width: String, CaseIterable, Identifiable, Sendable {
        case narrow, normal, wide

        public var id: String { rawValue }
        var title: String { rawValue.capitalized }
        /// The widest a column of text is.
        var points: CGFloat {
            switch self {
            case .narrow: 540
            case .normal: 720
            case .wide: 960
            }
        }
    }

    static let sizes = -2...4

    /// Steps from the size the system gives, which follows the user's own text size setting.
    public private(set) var size = 0
    public var typeface = Typeface.system
    public var spacing = Spacing.normal
    public var width = Width.normal

    public init() {}

    /// What the settings hold. A value this build does not know is the default.
    init(_ settings: DeviceSettings) {
        size = min(max(settings.readingSize ?? 0, Self.sizes.lowerBound), Self.sizes.upperBound)
        typeface = settings.readingFont.flatMap(Typeface.init(rawValue:)) ?? .system
        spacing = settings.readingSpacing.flatMap(Spacing.init(rawValue:)) ?? .normal
        width = settings.readingWidth.flatMap(Width.init(rawValue:)) ?? .normal
    }

    var canGrow: Bool { size < Self.sizes.upperBound }
    var canShrink: Bool { size > Self.sizes.lowerBound }
    /// From 80 to 140 per cent of the system's size.
    var scale: CGFloat { 1 + CGFloat(size) / 10 }

    var percent: String { "\(Int((scale * 100).rounded()))%" }

    /// On a narrow screen the text always fills the width, so there is nothing to choose.
    static func offersWidth(_ target: LayoutTarget) -> Bool { [.mac, .iPad, .duoFull].contains(target) }

    mutating func resize(by steps: Int) {
        size = min(max(size + steps, Self.sizes.lowerBound), Self.sizes.upperBound)
    }

    /// The system's font for a kind of text, in the user's typeface and size.
    func font(_ style: PlatformFont.TextStyle, mono: Bool = false) -> PlatformFont {
        let base = PlatformFont.preferredFont(forTextStyle: style)
        let points = base.pointSize * scale
        if mono { return PlatformFont.monospacedSystemFont(ofSize: points, weight: .regular) }
        let descriptor = base.fontDescriptor.withDesign(typeface.design) ?? base.fontDescriptor
        #if os(macOS)
            return NSFont(descriptor: descriptor, size: points) ?? base.withSize(points)
        #else
            return UIFont(descriptor: descriptor, size: points)
        #endif
    }
}

extension DeviceSettings {
    /// Writes only what changed, so that a value from a newer build stays in the file.
    mutating func setReading(_ new: ReadingStyle, from old: ReadingStyle) {
        if new.size != old.size { readingSize = new.size }
        if new.typeface != old.typeface { readingFont = new.typeface.rawValue }
        if new.spacing != old.spacing { readingSpacing = new.spacing.rawValue }
        if new.width != old.width { readingWidth = new.width.rawValue }
    }

    mutating func resetReading() {
        (readingSize, readingFont, readingSpacing, readingWidth) = (nil, nil, nil, nil)
    }
}

extension View {
    /// Sets text the user reads in their own style.
    func readingText(_ style: ReadingStyle, _ kind: PlatformFont.TextStyle = .body) -> some View {
        modifier(ReadingText(style: style, kind: kind))
    }
}

private struct ReadingText: ViewModifier {
    let style: ReadingStyle
    let kind: PlatformFont.TextStyle
    /// Read so that the font is made again when the system's text size changes.
    @Environment(\.dynamicTypeSize) private var dynamicTypeSize

    func body(content: Content) -> some View {
        content
            .font(Font(style.font(kind) as CTFont))
            .lineSpacing(style.spacing.points)
    }
}
