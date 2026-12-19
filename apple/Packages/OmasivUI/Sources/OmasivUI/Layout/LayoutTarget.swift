/// The platform the app runs on, as the layout framework sees it. The iOS shell reports `.phone` or `.pad`.
public enum LayoutPlatform: Sendable {
    case mac
    case phone
    case pad
}

/// The posture of a folding iPhone (iPhone Duo). Only a phone can have a hinge; other devices use `.none`.
public enum HingePosture: Sendable {
    /// No hinge, or a hinge that is not reported.
    case none
    /// Closed: the outer (cover) display is in use.
    case cover
    /// Half open: the two halves of the inner display.
    case book
    /// Fully open: the inner display as one surface.
    case fullOpen
}

/// A device and posture the screens are laid out for (ADR 0105, decision 2).
public enum LayoutTarget: Hashable, CaseIterable, Sendable {
    case mac
    case iPhone
    case duoCover
    case duoBook
    case duoFull
    case iPad

    /// The target for a platform and posture. Pad and Mac ignore the posture, and an unknown posture is treated as no hinge.
    public static func resolve(platform: LayoutPlatform, posture: HingePosture) -> LayoutTarget {
        switch platform {
        case .mac:
            return .mac
        case .pad:
            return .iPad
        case .phone:
            switch posture {
            case .none: return .iPhone
            case .cover: return .duoCover
            case .book: return .duoBook
            case .fullOpen: return .duoFull
            }
        }
    }

    /// The family whose layouts this target shares (ADR 0105, decision 2).
    public var family: LayoutFamily {
        switch self {
        case .mac: return .mac
        case .iPhone, .duoCover: return .phone
        case .duoBook: return .book
        case .duoFull, .iPad: return .tablet
        }
    }
}

/// The groups of targets that share one registry entry: iPhone with the Duo cover, the Duo book alone, and the Duo full
/// open with iPad.
public enum LayoutFamily: Hashable, CaseIterable, Sendable {
    case mac
    case phone
    case book
    case tablet
}

extension LayoutPlatform {
    /// The platform a window is laid out as (ADR 0108). An iPad window at iPhone width is laid out as an iPhone.
    public static func forWindow(_ platform: LayoutPlatform, compactWidth: Bool) -> LayoutPlatform {
        platform == .pad && compactWidth ? .phone : platform
    }
}
