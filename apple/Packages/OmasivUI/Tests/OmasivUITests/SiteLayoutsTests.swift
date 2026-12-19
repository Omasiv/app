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

    @Test func healthAndDeploysReadAtAReadableWidthOnTheTablet() {
        for screen in [SiteLayoutScreen.health, .deploys] {
            #expect(
                SiteLayouts.registry.shape(for: screen, target: .iPad, isLandscape: true) == .centred(maxWidth: 640))
            #expect(
                SiteLayouts.registry.shape(for: screen, target: .duoFull, isLandscape: true) == .centred(maxWidth: 640))
        }
    }

    @Test func healthAndDeploysNarrowToTheBookHalfInLandscape() {
        #expect(
            SiteLayouts.registry.shape(for: .health, target: .duoBook, isLandscape: true) == .centred(maxWidth: 560))
        #expect(SiteLayouts.registry.shape(for: .deploys, target: .duoBook, isLandscape: false) == .single)
    }
}
