/// A screen the registry lays out. Every case must have an entry for every family, which `LayoutRegistry.missing()` checks.
public protocol LayoutScreen: CaseIterable, Hashable {}

/// The shape a family uses in each orientation. Portrait is a single column on every family for now (ADR 0105, decision 4).
public struct FamilyLayout: Equatable, Sendable {
    public let landscape: LayoutShape
    public let portrait: LayoutShape

    public init(landscape: LayoutShape, portrait: LayoutShape) {
        self.landscape = landscape
        self.portrait = portrait
    }
}

/// Each screen's layout for each family (ADR 0105, decision 1). Views ask the registry; they never check the device.
public struct LayoutRegistry<Screen: LayoutScreen>: Sendable where Screen: Sendable {
    private let entries: [Screen: [LayoutFamily: FamilyLayout]]

    public init(_ entries: [Screen: [LayoutFamily: FamilyLayout]]) {
        self.entries = entries
    }

    /// The shape for a screen on a target, or nil when the screen has no entry for the target's family.
    public func shape(for screen: Screen, target: LayoutTarget, isLandscape: Bool) -> LayoutShape? {
        guard let layout = entries[screen]?[target.family] else { return nil }
        return isLandscape ? layout.landscape : layout.portrait
    }

    /// Every screen and family without an entry. Empty when the registry is complete.
    public func missing() -> [(Screen, LayoutFamily)] {
        Screen.allCases.flatMap { screen in
            LayoutFamily.allCases.compactMap { family in
                entries[screen]?[family] == nil ? (screen, family) : nil
            }
        }
    }
}
