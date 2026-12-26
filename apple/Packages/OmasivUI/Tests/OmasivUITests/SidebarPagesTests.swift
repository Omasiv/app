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

#if os(macOS)
    import AppKit
    import OmasivEditor
    import OmasivKit
    import SwiftUI

    @Suite("The width of the sidebar's two pages")
    @MainActor
    struct SidebarPagesWidthTests {
        @Test func aWidenedSidebarCanBeMadeNarrowAgain() async throws {
            let post = PostPanel(
                site: Site(name: "blog", url: "https://example.com/a/blog.git"), editor: MarkdownEditorController())
            var page: CGFloat = 0
            let host = NSHostingController(
                rootView: SidebarPages(post: post) {
                    Color.clear.onGeometryChange(for: CGFloat.self) { $0.size.width } action: { page = $0 }
                } postPage: { _ in Color.clear })
            let window = NSWindow(
                contentRect: CGRect(x: 0, y: 0, width: 380, height: 600), styleMask: [.titled], backing: .buffered,
                defer: false)
            window.isReleasedWhenClosed = false
            window.contentViewController = host
            window.setContentSize(CGSize(width: 380, height: 600))
            window.orderBack(nil)
            defer { window.close() }
            // The pages take the sidebar's width after the first layout.
            for _ in 0..<50 where page != 380 { try await Task.sleep(for: .milliseconds(20)) }
            #expect(page == 380)
            #expect(host.sizeThatFits(in: CGSize(width: 200, height: 600)).width == 200)
        }
    }
#endif
