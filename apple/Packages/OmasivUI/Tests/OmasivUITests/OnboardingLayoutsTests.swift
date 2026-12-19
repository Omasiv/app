import Testing

@testable import OmasivUI

@Suite("Onboarding layouts")
struct OnboardingLayoutsTests {
    @Test func everyMigratedScreenHasALayoutForEveryFamily() {
        #expect(OnboardingLayouts.registry.missing().isEmpty)
    }

    @Test func welcomeOnAPhoneIsOneColumnInBothOrientations() {
        for isLandscape in [true, false] {
            #expect(
                OnboardingLayouts.registry.shape(for: .welcome, target: .iPhone, isLandscape: isLandscape) == .single)
            #expect(
                OnboardingLayouts.registry.shape(for: .welcome, target: .duoCover, isLandscape: isLandscape) == .single)
        }
    }

    @Test func welcomeOnTheBookSplitsAtTheHingeInLandscape() {
        #expect(OnboardingLayouts.registry.shape(for: .welcome, target: .duoBook, isLandscape: true) == .split(.hinge))
    }

    @Test func welcomeOnTheBookIsOneColumnInPortrait() {
        #expect(OnboardingLayouts.registry.shape(for: .welcome, target: .duoBook, isLandscape: false) == .single)
    }

    @Test func welcomeOnTheTabletIsCentredInLandscape() {
        #expect(
            OnboardingLayouts.registry.shape(for: .welcome, target: .duoFull, isLandscape: true)
                == .centred(maxWidth: 440))
        #expect(
            OnboardingLayouts.registry.shape(for: .welcome, target: .iPad, isLandscape: true) == .centred(maxWidth: 440)
        )
    }

    @Test func welcomeOnTheTabletIsOneColumnInPortrait() {
        #expect(OnboardingLayouts.registry.shape(for: .welcome, target: .iPad, isLandscape: false) == .single)
    }

    @Test func deviceSignInOnAPhoneIsOneColumnInBothOrientations() {
        for isLandscape in [true, false] {
            #expect(
                OnboardingLayouts.registry.shape(for: .deviceSignIn, target: .iPhone, isLandscape: isLandscape)
                    == .single)
            #expect(
                OnboardingLayouts.registry.shape(for: .deviceSignIn, target: .duoCover, isLandscape: isLandscape)
                    == .single)
        }
    }

    @Test func deviceSignInOnTheBookSplitsAtTheHingeInLandscape() {
        #expect(
            OnboardingLayouts.registry.shape(for: .deviceSignIn, target: .duoBook, isLandscape: true) == .split(.hinge))
        #expect(OnboardingLayouts.registry.shape(for: .deviceSignIn, target: .duoBook, isLandscape: false) == .single)
    }

    @Test func deviceSignInOnTheTabletIsCentredInLandscapeAndOneColumnInPortrait() {
        #expect(
            OnboardingLayouts.registry.shape(for: .deviceSignIn, target: .duoFull, isLandscape: true)
                == .centred(maxWidth: 440))
        #expect(OnboardingLayouts.registry.shape(for: .deviceSignIn, target: .iPad, isLandscape: false) == .single)
    }

    @Test func deviceSignInOnTheMacSplitsInLandscape() {
        #expect(
            OnboardingLayouts.registry.shape(for: .deviceSignIn, target: .mac, isLandscape: true)
                == .split(.fraction(0.5)))
        #expect(OnboardingLayouts.registry.shape(for: .deviceSignIn, target: .mac, isLandscape: false) == .single)
    }

    @Test func tokenSignInOnAPhoneIsOneColumn() {
        for isLandscape in [true, false] {
            #expect(
                OnboardingLayouts.registry.shape(for: .tokenSignIn, target: .iPhone, isLandscape: isLandscape)
                    == .single)
        }
    }

    @Test func tokenSignInIsAFormColumnOnTheLargerTargets() {
        for target: LayoutTarget in [.mac, .duoBook, .duoFull, .iPad] {
            for isLandscape in [true, false] {
                #expect(
                    OnboardingLayouts.registry.shape(for: .tokenSignIn, target: target, isLandscape: isLandscape)
                        == .centred(maxWidth: 440))
            }
        }
    }

    @Test func addSiteOnAPhoneIsOneColumn() {
        for isLandscape in [true, false] {
            #expect(
                OnboardingLayouts.registry.shape(for: .addSite, target: .iPhone, isLandscape: isLandscape) == .single)
        }
    }

    @Test func addSiteSplitsAListFromItsFieldsInLandscapeOnTheBookAndTablet() {
        #expect(OnboardingLayouts.registry.shape(for: .addSite, target: .duoBook, isLandscape: true) == .split(.hinge))
        #expect(
            OnboardingLayouts.registry.shape(for: .addSite, target: .duoFull, isLandscape: true)
                == .split(.fraction(1.0 / 3.0)))
        #expect(
            OnboardingLayouts.registry.shape(for: .addSite, target: .iPad, isLandscape: true)
                == .split(.fraction(1.0 / 3.0)))
    }

    @Test func addSiteIsOneColumnInPortraitOnEveryTarget() {
        for target: LayoutTarget in [.mac, .duoCover, .duoBook, .duoFull, .iPad] {
            #expect(OnboardingLayouts.registry.shape(for: .addSite, target: target, isLandscape: false) == .single)
        }
    }
}
