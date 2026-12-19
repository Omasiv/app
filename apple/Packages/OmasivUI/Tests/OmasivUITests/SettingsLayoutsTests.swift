import Testing

@testable import OmasivUI

@Suite("Settings layouts")
struct SettingsLayoutsTests {
    @Test func theRootHasALayoutForEveryFamily() {
        #expect(SettingsLayouts.registry.missing().isEmpty)
    }

    @Test func theDuoBookSplitsTheRootAtTheHingeInLandscape() {
        #expect(SettingsLayouts.registry.shape(for: .root, target: .duoBook, isLandscape: true) == .split(.hinge))
        #expect(SettingsLayouts.registry.shape(for: .root, target: .duoBook, isLandscape: false) == .single)
    }

    @Test func theDuoFullOpenSplitsTheRootWithTheListAsAThird() {
        #expect(
            SettingsLayouts.registry.shape(for: .root, target: .duoFull, isLandscape: true)
                == .split(.fraction(1.0 / 3.0)))
        #expect(SettingsLayouts.registry.shape(for: .root, target: .duoFull, isLandscape: false) == .single)
    }

    @Test func thePhoneAndTheDuoCoverPushInOneColumn() {
        #expect(SettingsLayouts.registry.shape(for: .root, target: .iPhone, isLandscape: true) == .single)
        #expect(SettingsLayouts.registry.shape(for: .root, target: .iPhone, isLandscape: false) == .single)
    }
}
