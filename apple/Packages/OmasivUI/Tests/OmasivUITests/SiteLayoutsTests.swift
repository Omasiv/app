import Testing

@testable import OmasivUI

@Suite("Site page layouts")
struct SiteLayoutsTests {
    @Test func everySitePageHasALayoutForEveryFamily() {
        #expect(SiteLayouts.registry.missing().isEmpty)
    }

    @Test func healthAndDeploysAreFullWidthOnAPhone() {
        for screen in [SiteLayoutScreen.health, .deploys] {
            for isLandscape in [true, false] {
                #expect(SiteLayouts.registry.shape(for: screen, target: .iPhone, isLandscape: isLandscape) == .single)
                #expect(SiteLayouts.registry.shape(for: screen, target: .duoCover, isLandscape: isLandscape) == .single)
            }
        }
    }

    /// They are tabs of one page there, so changing tab must not change the width (ADR 0214).
    @Test func theThreePagesShareALayoutOnEveryPhoneAndDuoPosture() {
        for target in [LayoutTarget.iPhone, .duoCover, .duoBook, .duoFull] {
            for isLandscape in [true, false] {
                let deploys = SiteLayouts.registry.shape(for: .deploys, target: target, isLandscape: isLandscape)
                for screen in [SiteLayoutScreen.overview, .health] {
                    #expect(SiteLayouts.registry.shape(for: screen, target: target, isLandscape: isLandscape) == deploys)
                }
            }
        }
    }

    @Test func deploysReadsAtAReadableWidthOnTheOpenDuo() {
        #expect(
            SiteLayouts.registry.shape(for: .deploys, target: .duoFull, isLandscape: true) == .centred(maxWidth: 640))
        #expect(
            SiteLayouts.registry.shape(for: .deploys, target: .duoBook, isLandscape: true) == .centred(maxWidth: 560))
        #expect(SiteLayouts.registry.shape(for: .deploys, target: .duoBook, isLandscape: false) == .single)
    }
}
