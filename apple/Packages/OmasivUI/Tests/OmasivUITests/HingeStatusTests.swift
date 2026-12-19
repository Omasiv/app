import Testing

@testable import OmasivUI

@Suite("Hinge status updates")
struct HingeStatusTests {
    @Test func aReportedStatusReplacesTheCurrentOne() {
        #expect(HingeStatusUpdate.next(current: 2, reported: 3) == 3)
    }

    @Test func anUpdateWithoutAHingeKeepsTheLastStatus() {
        #expect(HingeStatusUpdate.next(current: 2, reported: nil) == 2)
    }

    @Test func staysUnknownUntilAStatusIsReported() {
        #expect(HingeStatusUpdate.next(current: nil, reported: nil) == nil)
        #expect(HingeStatusUpdate.next(current: nil, reported: 2) == 2)
    }
}
