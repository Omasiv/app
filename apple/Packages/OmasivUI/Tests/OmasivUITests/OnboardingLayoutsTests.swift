import Testing
@testable import OmasivUI

@Suite("Onboarding layouts")
struct OnboardingLayoutsTests {
    @Test func everyMigratedScreenHasALayoutForEveryFamily() {
        #expect(OnboardingLayouts.registry.missing().isEmpty)
    }

    @Test func welcomeOnAPhoneIsOneColumnInBothOrientations() {
        for isLandscape in [true, false] {
            #expect(OnboardingLayouts.registry.shape(for: .welcome, target: .iPhone, isLandscape: isLandscape) == .single)
            #expect(OnboardingLayouts.registry.shape(for: .welcome, target: .duoCover, isLandscape: isLandscape) == .single)
        }
    }

    @Test func welcomeOnTheBookSplitsAtTheHingeInLandscape() {
        #expect(OnboardingLayouts.registry.shape(for: .welcome, target: .duoBook, isLandscape: true) == .split(.hinge))
    }

    @Test func welcomeOnTheBookIsOneColumnInPortrait() {
        #expect(OnboardingLayouts.registry.shape(for: .welcome, target: .duoBook, isLandscape: false) == .single)
    }

    @Test func welcomeOnTheTabletIsCentredInLandscape() {
        #expect(OnboardingLayouts.registry.shape(for: .welcome, target: .duoFull, isLandscape: true) == .centred(maxWidth: 440))
        #expect(OnboardingLayouts.registry.shape(for: .welcome, target: .iPad, isLandscape: true) == .centred(maxWidth: 440))
    }

    @Test func welcomeOnTheTabletIsOneColumnInPortrait() {
        #expect(OnboardingLayouts.registry.shape(for: .welcome, target: .iPad, isLandscape: false) == .single)
    }
}
