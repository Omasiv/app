import Testing

@testable import OmasivUI

@Suite("The sidebar's pages")
@MainActor
struct SidebarPagesTests {
    @Test func aSwipeLandsPastAQuarterOrOnAFlick() {
        #expect(Swipe.landing(page: 0, drag: -80, flick: 0, width: 280) == 1)
        #expect(Swipe.landing(page: 0, drag: -40, flick: 0, width: 280) == 0)
        #expect(Swipe.landing(page: 0, drag: -40, flick: -12, width: 280) == 1)
        #expect(Swipe.landing(page: 1, drag: 90, flick: 0, width: 280) == 0)
        #expect(Swipe.landing(page: 1, drag: -200, flick: 0, width: 280) == 1)
    }

    @Test func thePagesFollowTheDragAndHoldBackAtTheEnds() {
        #expect(Swipe.offset(page: 1, drag: 0, width: 280) == -280)
        #expect(Swipe.offset(page: 1, drag: 100, width: 280) == -180)
        #expect(Swipe.offset(page: 0, drag: 90, width: 280) == 30)
        #expect(Swipe.offset(page: 1, drag: -90, width: 280) == -310)
    }
}
