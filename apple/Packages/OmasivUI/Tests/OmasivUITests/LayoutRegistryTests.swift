import Testing

@testable import OmasivUI

private enum TestScreen: LayoutScreen {
    case list
    case form
}

@Suite("Layout registry")
struct LayoutRegistryTests {
    private let listSplit = FamilyLayout(landscape: .split(.fraction(1.0 / 3.0)), portrait: .single)
    private let single = FamilyLayout(landscape: .single, portrait: .single)
    private let centred = FamilyLayout(landscape: .centred(maxWidth: 440), portrait: .centred(maxWidth: 440))

    private var complete: [TestScreen: [LayoutFamily: FamilyLayout]] {
        [
            .list: [.mac: listSplit, .phone: single, .book: listSplit, .tablet: listSplit],
            .form: [.mac: centred, .phone: centred, .book: centred, .tablet: centred],
        ]
    }

    @Test func landscapeAndPortraitComeFromTheFamilyEntry() {
        let registry = LayoutRegistry<TestScreen>(complete)
        #expect(registry.shape(for: .list, target: .iPad, isLandscape: true) == .split(.fraction(1.0 / 3.0)))
        #expect(registry.shape(for: .list, target: .iPad, isLandscape: false) == .single)
    }

    @Test func targetsOfOneFamilyGetTheSameShape() {
        let registry = LayoutRegistry<TestScreen>(complete)
        #expect(
            registry.shape(for: .list, target: .iPhone, isLandscape: true)
                == registry.shape(for: .list, target: .duoCover, isLandscape: true))
    }

    @Test func missingEntryReturnsNil() {
        let partial = LayoutRegistry<TestScreen>([.list: [.phone: single]])
        #expect(partial.shape(for: .list, target: .duoBook, isLandscape: true) == nil)
    }

    @Test func missingListsEveryGap() {
        let partial = LayoutRegistry<TestScreen>([.list: [.phone: single]])
        #expect(partial.missing().count == 3 + 4)  // list lacks book, tablet, mac; form lacks all four
    }

    @Test func completeRegistryHasNoGaps() {
        #expect(LayoutRegistry<TestScreen>(complete).missing().isEmpty)
    }
}
