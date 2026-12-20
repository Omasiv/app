import Observation
import OmasivSync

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

    init() {}

    /// Shows what the settings hold. A value this build does not know shows as the default.
    func show(_ settings: DeviceSettings) {
        theme = settings.theme.flatMap(ThemeMode.init(rawValue:)) ?? .system
        palette = settings.palette.flatMap(PaletteName.init(rawValue:)) ?? .standard
        reading = ReadingStyle(settings)
    }
}
