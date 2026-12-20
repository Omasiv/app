import Testing

@testable import OmasivUI

@Suite("Closing a form sheet")
struct FormSheetTests {
    @Test func anUntouchedFormClosesEitherWay() {
        let state = FormSheetState()
        #expect(state.canSwipeAway)
        #expect(state.canCancel)
    }

    @Test func typedTextIsLostOnlyOnPurpose() {
        let state = FormSheetState(hasInput: true)
        #expect(!state.canSwipeAway)
        #expect(state.canCancel)
    }

    @Test(arguments: [true, false])
    func aSaveIsNotInterrupted(hasInput: Bool) {
        let state = FormSheetState(hasInput: hasInput, isSaving: true)
        #expect(!state.canSwipeAway)
        #expect(!state.canCancel)
    }
}
