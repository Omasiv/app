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

    /// The Mac and the iPad take their column from the split view (ADR 0111), so the registry is read on phones only.
    @Test func healthIsOneFullWidthColumnOnEveryDuoPosture() {
        for target in [LayoutTarget.duoCover, .duoBook, .duoFull] {
            for isLandscape in [true, false] {
                #expect(SiteLayouts.registry.shape(for: .health, target: target, isLandscape: isLandscape) == .single)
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
