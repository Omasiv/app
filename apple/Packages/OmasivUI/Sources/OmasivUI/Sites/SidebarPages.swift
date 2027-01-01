import SwiftUI

#if os(macOS)
    import AppKit
#endif

/// The sidebar as Craft's: the site's page and, while a post is open, the post's page beside it (ADR 0185). Dots at the
/// foot and a sideways swipe move between them; opening a post moves to its page.
///
/// The pages sit side by side and follow the swipe as it goes, then settle on one. They are never in a scroll view: a
/// sidebar list kept in one loses the sidebar's look, and the Mac's trackpad does not snap its pages.
struct SidebarPages<Site: View, Post: View>: View {
    let post: PostPanel?
    @ViewBuilder let site: () -> Site
    @ViewBuilder let postPage: (PostPanel) -> Post

    @State private var swipe = Swipe()
    @State private var width: CGFloat = 0
    @State private var isHovering = false

    var body: some View {
        if let post {
            HStack(spacing: 0) {
                site().frame(width: width)
                postPage(post).frame(width: width)
            }
            .frame(width: width, alignment: .leading)
            .offset(x: Swipe.offset(page: swipe.page, drag: swipe.drag, width: width))
            // The pages are as wide as the sidebar was last. Without a least width of its own, it could then only get wider.
            .frame(minWidth: 0, maxWidth: .infinity, maxHeight: .infinity, alignment: .leading)
            .clipped()
            .onGeometryChange(for: CGRect.self) { $0.frame(in: .global) } action: {
                width = $0.width
                swipe.frame = $0
            }
            .safeAreaInset(edge: .bottom, spacing: 0) { dots }
            .modifier(SideSwipe(swipe: swipe))
            .onAppear { swipe.page = 1 }
            .onChange(of: ObjectIdentifier(post)) { swipe.settle(on: 1) }
            // Find is on the post's page (ADR 0281).
            .onChange(of: post.editor.search.asked) { swipe.settle(on: 1) }
        } else {
            site()
        }
    }

    /// Which page shows, as Craft's pair of dots; under the pointer they open into the pages' icons.
    private var dots: some View {
        HStack(spacing: isHovering ? 2 : 8) {
            ForEach(0..<2, id: \.self) { one in
                let isOn = swipe.page == one
                Button {
                    swipe.settle(on: one)
                } label: {
                    Group {
                        if isHovering {
                            Image(systemName: one == 0 ? "folder" : "doc.text")
                                .font(.system(size: 13, weight: .medium))
                                .foregroundStyle(Palette.text)
                                .frame(width: 34, height: 26)
                                .background { if isOn { Capsule().fill(Palette.text.opacity(0.14)) } }
                        } else {
                            Circle()
                                .fill(isOn ? Palette.text : Palette.muted.opacity(0.5))
                                .frame(width: 7, height: 7)
                                .padding(4)
                        }
                    }
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityLabel(one == 0 ? "Site" : "Post")
                .help(one == 0 ? "The site" : "This post")
            }
        }
        .padding(.horizontal, isHovering ? 3 : 8)
        .padding(.vertical, 3)
        .modifier(GlassCapsule())
        .onHover { hovering in withAnimation(.snappy(duration: 0.2)) { isHovering = hovering } }
        .padding(.vertical, 8)
    }
}

/// The Mac draws a sidebar's symbols and its selection in the accent of the app's file, and takes no tint for either. So
/// each row draws its own, in the user's accent (ADR 0274). An iPad's sidebar follows the tint.
private struct SidebarSymbols: LabelStyle {
    var isSelected = false

    func makeBody(configuration: Configuration) -> some View {
        Label {
            configuration.title
        } icon: {
            configuration.icon.foregroundStyle(isSelected ? .white : Palette.accent)
        }
    }
}

extension View {
    /// The symbols of a sidebar's rows, on the list.
    @ViewBuilder
    func sidebarSymbols() -> some View {
        #if os(macOS)
            labelStyle(SidebarSymbols())
        #else
            self
        #endif
    }

    /// A sidebar row's tag and its look while it is selected. The fill is the deep accent, on which white can be read.
    @ViewBuilder
    func sidebarTag<Tag: Hashable>(_ tag: Tag, selected: Tag?) -> some View {
        #if os(macOS)
            let isSelected = tag == selected
            self.tag(tag)
                .labelStyle(SidebarSymbols(isSelected: isSelected))
                .foregroundStyle(isSelected ? AnyShapeStyle(.white) : AnyShapeStyle(.primary))
                // Always there, and clear while the row is not selected: one that is added on selection goes under the
                // system's highlight.
                .listRowBackground(
                    RoundedRectangle(cornerRadius: 8).fill(isSelected ? Palette.accentFill : .clear)
                        .padding(.horizontal, 10))
        #else
            self.tag(tag)
        #endif
    }
}

/// The page shown and the swipe in progress. A reference, so the Mac's event monitor sees it as it is now.
@MainActor @Observable
final class Swipe {
    /// 0 the site's page, 1 the post's.
    var page = 0
    /// How far the pages have been dragged, in points; leftwards is negative.
    var drag: CGFloat = 0
    @ObservationIgnored var frame = CGRect.zero

    /// Where the pages sit: the page's place plus the drag, held back past either end.
    static func offset(page: Int, drag: CGFloat, width: CGFloat) -> CGFloat {
        let base = -CGFloat(page) * width
        let x = base + drag
        let lowest = -width
        if x > 0 { return x / 3 }
        if x < lowest { return lowest + (x - lowest) / 3 }
        return x
    }

    /// The page a swipe lands on: past a quarter of the width, or flicked that way.
    static func landing(page: Int, drag: CGFloat, flick: CGFloat, width: CGFloat) -> Int {
        let goes = abs(drag) > width / 4 || abs(flick) > 8
        guard goes, drag != 0 else { return page }
        return min(1, max(0, page + (drag < 0 ? 1 : -1)))
    }

    func end(flick: CGFloat) {
        settle(on: Self.landing(page: page, drag: drag, flick: flick, width: frame.width))
    }

    func settle(on next: Int) {
        withAnimation(.snappy(duration: 0.3)) {
            page = next
            drag = 0
        }
    }
}

/// A sideways swipe over the sidebar: on the Mac a two-finger trackpad swipe, elsewhere a drag. The first movements say
/// whether it is sideways; an up-and-down one is left to the lists.
private struct SideSwipe: ViewModifier {
    let swipe: Swipe

    #if os(macOS)
        @MainActor private final class Tracker {
            var monitor: Any?
            /// nil until the gesture says which way it goes.
            var sideways: Bool?
            var early = CGSize.zero
            var last: CGFloat = 0
        }
        @State private var tracker = Tracker()

        func body(content: Content) -> some View {
            content
                .onAppear { start() }
                .onDisappear { stop() }
        }

        private func start() {
            stop()
            let tracker = tracker
            let swipe = swipe
            tracker.monitor = NSEvent.addLocalMonitorForEvents(matching: .scrollWheel) { event in
                let kept = MainActor.assumeIsolated { Self.handle(event, tracker, swipe) }
                return kept ? nil : event
            }
        }

        private func stop() {
            if let monitor = tracker.monitor { NSEvent.removeMonitor(monitor) }
            tracker.monitor = nil
        }

        /// Whether the event was the swipe's, and so kept from the lists.
        private static func handle(_ event: NSEvent, _ t: Tracker, _ swipe: Swipe) -> Bool {
            // The glide after the fingers lift is not part of the swipe.
            guard event.momentumPhase.isEmpty, event.hasPreciseScrollingDeltas else { return t.sideways == true }
            if event.phase.contains(.began) || event.phase.contains(.mayBegin) {
                guard let window = event.window, let view = window.contentView else { return false }
                let p = event.locationInWindow
                let inside = swipe.frame.contains(CGPoint(x: p.x, y: view.bounds.height - p.y))
                t.sideways = inside ? nil : false
                t.early = .zero
                t.last = 0
            }
            if event.phase.contains(.ended) || event.phase.contains(.cancelled) {
                defer { t.sideways = nil }
                guard t.sideways == true else { return false }
                swipe.end(flick: t.last)
                return true
            }
            guard event.phase.contains(.changed) else { return t.sideways == true }
            if t.sideways == nil {
                t.early.width += event.scrollingDeltaX
                t.early.height += event.scrollingDeltaY
                guard abs(t.early.width) + abs(t.early.height) > 6 else { return false }
                t.sideways = abs(t.early.width) > abs(t.early.height)
                guard t.sideways == true else { return false }
                swipe.drag = t.early.width
                return true
            }
            guard t.sideways == true else { return false }
            t.last = event.scrollingDeltaX
            swipe.drag += event.scrollingDeltaX
            return true
        }
    #else
        func body(content: Content) -> some View {
            content.simultaneousGesture(
                DragGesture(minimumDistance: 15)
                    .onChanged { drag in
                        let s = drag.translation
                        if abs(s.width) > abs(s.height) { swipe.drag = s.width }
                    }
                    .onEnded { drag in
                        guard abs(drag.translation.width) > abs(drag.translation.height) else { return swipe.settle(on: swipe.page) }
                        swipe.end(flick: (drag.predictedEndTranslation.width - drag.translation.width) / 10)
                    })
        }
    #endif
}
