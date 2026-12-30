import Observation
import OmasivSync
import SwiftUI

#if os(macOS)
    import AppKit
#else
    import UIKit
#endif

/// Light, dark, or whatever the system shows.
public enum ThemeMode: String, CaseIterable, Identifiable, Sendable {
    case system
    case light
    case dark

    public var id: String { rawValue }

    var title: String {
        switch self {
        case .system: "System"
        case .light: "Light"
        case .dark: "Dark"
        }
    }

    /// Sets the theme on the app's windows, so that menus, sheets and the keyboard follow it too (ADR 0127).
    @MainActor
    func apply() {
        #if os(macOS)
            switch self {
            case .system: NSApplication.shared.appearance = nil
            case .light: NSApplication.shared.appearance = NSAppearance(named: .aqua)
            case .dark: NSApplication.shared.appearance = NSAppearance(named: .darkAqua)
            }
        #else
            let style: UIUserInterfaceStyle =
                switch self {
                case .system: .unspecified
                case .light: .light
                case .dark: .dark
                }
            for scene in UIApplication.shared.connectedScenes {
                for window in (scene as? UIWindowScene)?.windows ?? [] { window.overrideUserInterfaceStyle = style }
            }
        #endif
    }
}

/// How the app looks on this device. `Palette` reads the shared one, so there is one look for the whole app. `AppModel`
/// reads the saved choice into it and saves a new one.
@MainActor
@Observable
public final class Appearance {
    public static let shared = Appearance()

    public private(set) var theme: ThemeMode = .system
    public private(set) var palette: PaletteName = .standard
    public private(set) var reading = ReadingStyle()
    public private(set) var accent: AccentChoice = .standard
    /// The colour the user picked, or the default accent until then.
    public private(set) var accentColour = Appearance.firstColour
    /// The palette's colours with the accent.
    private(set) var swatches = SwatchSet.standard

    private static let firstColour = SwatchSet.standard.accent.hex(.light)
    private let systemAccent: @MainActor () -> ThemeSwatch?

    init(systemAccent: @escaping @MainActor () -> ThemeSwatch? = Appearance.macAccent) {
        self.systemAccent = systemAccent
        #if os(macOS)
            // The object lives as long as the app, so nothing takes this away.
            NotificationCenter.default.addObserver(
                forName: NSColor.systemColorsDidChangeNotification, object: nil, queue: .main
            ) { [weak self] _ in
                MainActor.assumeIsolated { self?.systemAccentChanged() }
            }
        #endif
    }

    func systemAccentChanged() { swatches = swatches(of: palette) }

    /// A palette with the accent as it is now, for its preview too.
    func swatches(of palette: PaletteName) -> SwatchSet {
        switch accent {
        case .standard: palette.swatches
        case .system: palette.swatches(accent: systemAccent())
        case .custom: palette.swatches(accent: ThemeSwatch(hex: accentColour))
        }
    }

    /// The accent in the Mac's System Settings. With Multicolour it is the app's own.
    static func macAccent() -> ThemeSwatch? {
        #if os(macOS)
            func value(_ name: NSAppearance.Name) -> UInt32? {
                var found: NSColor?
                NSAppearance(named: name)?.performAsCurrentDrawingAppearance {
                    found = NSColor.controlAccentColor.usingColorSpace(.sRGB)
                }
                return found.map { color in
                    [color.redComponent, color.greenComponent, color.blueComponent].reduce(0) {
                        $0 << 8 | UInt32((min(max($1, 0), 1) * 255).rounded())
                    }
                }
            }
            guard let light = value(.aqua), let dark = value(.darkAqua) else { return nil }
            return ThemeSwatch(light: light, dark: dark)
        #else
            return nil
        #endif
    }

    /// Shows what the settings hold. A value this build does not know shows as the default.
    func show(_ settings: DeviceSettings) {
        theme = settings.theme.flatMap(ThemeMode.init(rawValue:)) ?? .system
        palette = settings.palette.flatMap(PaletteName.init(rawValue:)) ?? .standard
        reading = ReadingStyle(settings)
        accent = settings.accent.flatMap(AccentChoice.init(rawValue:)) ?? .standard
        accentColour = settings.accentColour ?? Self.firstColour
        swatches = swatches(of: palette)
    }
}
