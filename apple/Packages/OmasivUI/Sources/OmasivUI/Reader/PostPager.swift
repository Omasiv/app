import OmasivKit
import SwiftUI

#if os(iOS)
    import UIKit
#endif

/// The posts before and after an open one in its list, and the ways to them (ADR 0280).
struct PostSteps {
    let previous: ReaderItem?
    let next: ReaderItem?
    /// The post is the last of its list, and not merely gone from it.
    let isLast: Bool
    /// Goes to the next post with 1 and to the one before with -1.
    let go: (Int) -> Void
    let toList: () -> Void
}

/// The arrows in the bar of an open post, as in Mail.
struct PostStepButtons: View {
    let steps: PostSteps

    var body: some View {
        Button("Previous post", systemImage: "chevron.up") { steps.go(-1) }
            .help("Previous post")
            .disabled(steps.previous == nil)
        Button("Next post", systemImage: "chevron.down") { steps.go(1) }
            .help("Next post")
            .disabled(steps.next == nil)
    }
}

/// What comes after a post, at the end of its text.
struct NextPostRow: View {
    let reader: ReaderModel
    let steps: PostSteps

    var body: some View {
        if let next = steps.next {
            let feed = reader.feed(next.sourceId)
            let isFollowing = feed?.isFollowing == true
            let row = PostRow(next, feed: isFollowing ? next.author : feed.map(ReaderModel.name) ?? "")
            Divider().overlay(Palette.line).padding(.top, 6)
            OpeningRow(isOpen: false, isSplit: false, onOpen: { steps.go(1) }) {
                Text("Next").font(.footnote.weight(.semibold)).foregroundStyle(Palette.accent)
                PostByline(row: row, feed: isFollowing ? nil : feed)
                Text(row.title)
                    .fontWeight(.semibold)
                    .foregroundStyle(Palette.text)
                    .lineLimit(2)
                    .multilineTextAlignment(.leading)
            }
            .accessibilityHint("Opens the next post")
        } else if steps.isLast {
            Divider().overlay(Palette.line).padding(.top, 6)
            RowWithActions {
                Text("That was the last post in this list.").foregroundStyle(Palette.muted)
            } actions: {
                Button("Back to the List", action: steps.toList)
            }
        }
    }
}

/// An open post that covers its list. The next and the previous one take its place, so the user need not go back for them.
struct PostPager: View {
    let model: AppModel
    /// Says which post is shown now, for the list under it.
    let onReach: (PostID) -> Void
    @State private var current: PostID
    @State private var offset: CGFloat = 0
    @State private var width: CGFloat = 0
    @State private var isMoving = false
    @Environment(\.dismiss) private var dismiss
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    init(model: AppModel, start: PostID, onReach: @escaping (PostID) -> Void) {
        self.model = model
        self.onReach = onReach
        _current = State(initialValue: start)
    }

    private var steps: PostSteps {
        let reader = model.reader
        let next = reader.neighbour(of: current, 1)
        return PostSteps(
            previous: reader.neighbour(of: current, -1), next: next, isLast: next == nil && reader.isListed(current),
            go: go, toList: { dismiss() })
    }

    var body: some View {
        PostView(model: model, post: current, steps: steps)
            .offset(x: offset)
            .onGeometryChange(for: CGFloat.self) { $0.size.width } action: { width = $0 }
            #if os(iOS)
                .modifier(SideSwipe(canGo: { !isMoving && model.reader.neighbour(of: current, $0) != nil }, onMove: { offset = $0 }) {
                    if $0 == 0 { withAnimation(.snappy) { offset = 0 } } else { go($0) }
                })
            #endif
    }

    private func go(_ step: Int) {
        guard !isMoving, let target = model.reader.neighbour(of: current, step).map({ PostID($0) }) else { return }
        #if os(iOS)
            guard !reduceMotion, width > 0 else { return show(target) }
            isMoving = true
            withAnimation(.easeOut(duration: 0.15)) {
                offset = CGFloat(-step) * width
            } completion: {
                show(target)
                offset = CGFloat(step) * width
                Task {
                    // The new post must be drawn at the side first, or it would come from where the old one left.
                    try? await Task.sleep(for: .milliseconds(30))
                    withAnimation(.snappy(duration: 0.25)) { offset = 0 }
                    isMoving = false
                }
            }
        #else
            show(target)
        #endif
    }

    private func show(_ post: PostID) {
        offset = 0
        current = post
        onReach(post)
    }
}

#if os(iOS)
    /// A swipe to the side anywhere on a page.
    private struct SideSwipe: ViewModifier {
        /// Whether there is something in a direction: 1 is the next, -1 the one before.
        let canGo: (Int) -> Bool
        let onMove: (CGFloat) -> Void
        /// The direction, or 0 when the swipe was given up.
        let onEnd: (Int) -> Void

        func body(content: Content) -> some View {
            if #available(iOS 18, *) {
                content.gesture(SideSwipeGesture(canGo: canGo, onMove: onMove, onEnd: onEnd))
            } else {
                content
            }
        }
    }

    @available(iOS 18, *)
    private struct SideSwipeGesture: UIGestureRecognizerRepresentable {
        let canGo: (Int) -> Bool
        let onMove: (CGFloat) -> Void
        let onEnd: (Int) -> Void

        /// Lets everything else that goes sideways have its touch: the way back from the edge, a wide table, and a selection.
        final class Coordinator: NSObject, UIGestureRecognizerDelegate {
            var canGo: (Int) -> Bool = { _ in false }
            /// Where the system's way back starts.
            private static let edge: CGFloat = 30

            func gestureRecognizer(_ gesture: UIGestureRecognizer, shouldReceive touch: UITouch) -> Bool {
                if let window = touch.window, touch.location(in: window).x < Self.edge { return false }
                var view = touch.view
                while let now = view {
                    if let text = now as? UITextView, text.selectedRange.length > 0 { return false }
                    if let scroll = now as? UIScrollView, scroll.isScrollEnabled,
                        scroll.contentSize.width > scroll.bounds.width + 1
                    {
                        return false
                    }
                    view = now.superview
                }
                return true
            }

            func gestureRecognizerShouldBegin(_ gesture: UIGestureRecognizer) -> Bool {
                guard let pan = gesture as? UIPanGestureRecognizer else { return false }
                let speed = pan.velocity(in: pan.view)
                return abs(speed.x) > 2 * abs(speed.y) && canGo(speed.x < 0 ? 1 : -1)
            }

            /// A page scrolls, and goes back with a swipe on its middle, only when this is not a swipe to a post.
            func gestureRecognizer(
                _ gesture: UIGestureRecognizer, shouldBeRequiredToFailBy other: UIGestureRecognizer
            ) -> Bool {
                other is UIPanGestureRecognizer && !(other is UIScreenEdgePanGestureRecognizer)
            }
        }

        func makeCoordinator(converter: CoordinateSpaceConverter) -> Coordinator { Coordinator() }

        func makeUIGestureRecognizer(context: Context) -> UIPanGestureRecognizer {
            let pan = UIPanGestureRecognizer()
            pan.maximumNumberOfTouches = 1
            pan.delegate = context.coordinator
            context.coordinator.canGo = canGo
            return pan
        }

        func updateUIGestureRecognizer(_ pan: UIPanGestureRecognizer, context: Context) {
            context.coordinator.canGo = canGo
        }

        func handleUIGestureRecognizerAction(_ pan: UIPanGestureRecognizer, context: Context) {
            let x = pan.translation(in: pan.view).x
            switch pan.state {
            case .changed: onMove(x)
            case .ended:
                let step = PostSwipe.step(x, speed: pan.velocity(in: pan.view).x)
                onEnd(step != 0 && canGo(step) ? step : 0)
            case .cancelled, .failed: onEnd(0)
            default: break
            }
        }
    }
#endif

enum PostSwipe {
    /// Which way a swipe went: 1 for the next post, -1 for the one before, 0 when it was too short or turned back.
    static func step(_ distance: CGFloat, speed: CGFloat) -> Int {
        guard abs(distance) > 60, distance * speed >= 0 else { return 0 }
        return distance < 0 ? 1 : -1
    }
}
