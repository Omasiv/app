import Testing

@testable import OmasivUI

@Suite("Sites layouts")
struct SitesLayoutsTests {
    @Test func everySitesScreenHasALayoutForEveryFamily() {
        #expect(SitesLayouts.registry.missing().isEmpty)
    }

    @Test func theSitesListIsOneColumnOnAPhoneAndTheCover() {
        for isLandscape in [true, false] {
            #expect(SitesLayouts.registry.shape(for: .siteList, target: .iPhone, isLandscape: isLandscape) == .single)
            #expect(SitesLayouts.registry.shape(for: .siteList, target: .duoCover, isLandscape: isLandscape) == .single)
        }
    }

    @Test func theSitesListSplitsAtTheHingeOnTheBookInLandscapeOnly() {
        #expect(SitesLayouts.registry.shape(for: .siteList, target: .duoBook, isLandscape: true) == .split(.hinge))
        #expect(SitesLayouts.registry.shape(for: .siteList, target: .duoBook, isLandscape: false) == .single)
    }

    @Test func theSitesListTakesOneThirdOnTheFullOpenFoldAndIPad() {
        #expect(
            SitesLayouts.registry.shape(for: .siteList, target: .duoFull, isLandscape: true)
                == .split(.fraction(1.0 / 3.0)))
        #expect(
            SitesLayouts.registry.shape(for: .siteList, target: .iPad, isLandscape: true)
                == .split(.fraction(1.0 / 3.0)))
        #expect(SitesLayouts.registry.shape(for: .siteList, target: .iPad, isLandscape: false) == .single)
    }
}
