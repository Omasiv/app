/// The onboarding screens laid out through the registry (ADR 0105). Screens move here one at a time; a screen not listed
/// keeps its own layout code until it moves.
enum OnboardingLayoutScreen: LayoutScreen {
    case welcome
}

enum OnboardingLayouts {
    /// Welcome is one task: a single column, except where the screen is wide. The Mac keeps its equal halves. The book
    /// splits at the hinge in landscape. The tablet and the full-open fold centre one column in landscape.
    static let registry = LayoutRegistry<OnboardingLayoutScreen>([
        .welcome: [
            .mac: FamilyLayout(landscape: .split(.fraction(0.5)), portrait: .single),
            .phone: FamilyLayout(landscape: .single, portrait: .single),
            .book: FamilyLayout(landscape: .split(.hinge), portrait: .single),
            .tablet: FamilyLayout(landscape: .centred(maxWidth: 440), portrait: .single),
        ],
    ])
}
