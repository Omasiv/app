/// The onboarding screens laid out through the registry (ADR 0105). Screens move here one at a time; a screen not listed
/// keeps its own layout code until it moves.
enum OnboardingLayoutScreen: LayoutScreen {
    case welcome
    case deviceSignIn
    case tokenSignIn
    case addSite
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
        // Sign-in follows welcome: the same shape for each target, so the two screens feel like one flow.
        .deviceSignIn: [
            .mac: FamilyLayout(landscape: .split(.fraction(0.5)), portrait: .single),
            .phone: FamilyLayout(landscape: .single, portrait: .single),
            .book: FamilyLayout(landscape: .split(.hinge), portrait: .single),
            .tablet: FamilyLayout(landscape: .centred(maxWidth: 440), portrait: .single),
        ],
        // The token form is one column on a phone and a centred form on the larger screens, in either orientation.
        .tokenSignIn: [
            .mac: FamilyLayout(landscape: .centred(maxWidth: 440), portrait: .centred(maxWidth: 440)),
            .phone: FamilyLayout(landscape: .single, portrait: .single),
            .book: FamilyLayout(landscape: .centred(maxWidth: 440), portrait: .centred(maxWidth: 440)),
            .tablet: FamilyLayout(landscape: .centred(maxWidth: 440), portrait: .centred(maxWidth: 440)),
        ],
        // Add site is a list-to-detail screen: the repositories on one side, the site fields on the other. The book
        // splits at the hinge and the full-open fold and iPad take a one-third sidebar (ADR 0105).
        .addSite: [
            .mac: FamilyLayout(landscape: .split(.fraction(0.5)), portrait: .single),
            .phone: FamilyLayout(landscape: .single, portrait: .single),
            .book: FamilyLayout(landscape: .split(.hinge), portrait: .single),
            .tablet: FamilyLayout(landscape: .split(.fraction(1.0 / 3.0)), portrait: .single),
        ],
    ])
}
