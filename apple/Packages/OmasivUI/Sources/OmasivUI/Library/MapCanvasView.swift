import OmasivKit
import SwiftUI

#if os(macOS)
    import AppKit
#endif

/// A map that can be moved, zoomed and rearranged (ADR 0142). It is one drawing, not a view for each item, so that a map with 500
/// items stays smooth.
struct MapCanvasView: View {
    let session: MapSession
    let picture: MapPicture
    let selected: String?
    /// The next press chooses what the selected item is connected to, so nothing is dim.
    let isConnecting: Bool
    /// Each new number shows the whole map again.
    let fits: Int
    /// How much of each side is under something else: the bar, the list, the title and the open item's card.
    let covered: EdgeInsets
    /// Where the small map in the corner sits: over the bar or the player at the foot, beside the open item's card. Nil
    /// leaves it out.
    var minimapEdges: EdgeInsets?
    /// An item, or no item and a place on the map.
    let onPress: (String?, CGPoint) -> Void
    /// A free place of the map was held, or double-clicked on the Mac.
    let onAdd: (CGPoint) -> Void
    let onMoved: () -> Void

    @State private var camera = MapCamera()
    @State private var size = CGSize.zero
    /// Until the user moves the map, it shows everything, also when the space changes.
    @State private var isMoved = false
    @State private var touch: Touch?
    /// The small map is being dragged in, so it stays.
    @State private var isInMinimap = false
    /// Each new number is a free place that was held.
    @State private var holds = 0
    /// How far the fingers have zoomed, and where they started. A pinch that the system stopped has no end.
    @State private var pinch = (start: CGPoint.zero, magnification: CGFloat(1))
    @ScaledMetric(relativeTo: .footnote) private var labelSize: CGFloat = 12

    /// A finger or the pointer, from when it goes down.
    private struct Touch: Equatable {
        let start: CGPoint
        let item: String?
        var kind = Kind.waiting
        var last = CGSize.zero

        enum Kind: Equatable {
            case waiting, panning
            /// The item is at this place of the map.
            case moving(CGPoint)
            /// It was held, and did what it does.
            case done
        }
    }

    #if os(macOS)
        private static let reach: CGFloat = 6
        private static let slop: CGFloat = 3
    #else
        private static let reach: CGFloat = 16
        private static let slop: CGFloat = 8
    #endif

    var body: some View {
        let painter = painter
        Canvas { context, size in painter.draw(in: context, size: size) }
            .contentShape(Rectangle())
            .gesture(press.simultaneously(with: magnify))
            #if os(macOS)
                .background(ScrollReader(covered: covered, onScroll: scroll))
            #endif
            .background {
                GeometryReader { proxy in
                    Color.clear.onChange(of: proxy.size, initial: true) { _, new in resize(new) }
                }
            }
            .clipped()
            .onChange(of: fits) {
                isMoved = false
                fit()
            }
            .onChange(of: selected) {
                isMoved = true
                reveal()
            }
            .onChange(of: covered) { if isMoved { reveal() } else { fit() } }
            .task(id: holding) {
                guard holding != nil else { return }
                // A free place takes longer, because a finger rests there before it moves the map.
                try? await Task.sleep(for: .milliseconds(touch?.item == nil ? 500 : 300))
                if !Task.isCancelled { pickUp() }
            }
            .sensoryFeedback(.impact, trigger: movingKey) { _, new in new != nil }
            .sensoryFeedback(.impact, trigger: holds)
            .accessibilityLabel(session.title.isEmpty ? "Map" : "Map, \(session.title)")
            .accessibilityChildren {
                MapOutline(picture: picture, isConnecting: isConnecting) { onPress($0, .zero) }.equatable()
            }
            .overlay(alignment: .bottomTrailing) { minimap }
    }

    @ViewBuilder
    private var minimap: some View {
        if let edges = minimapEdges {
            let area = CGRect(
                x: 0, y: covered.top, width: max(size.width - edges.trailing, 0),
                height: max(size.height - covered.top - edges.bottom, 0))
            if isInMinimap
                || MapMinimap.isNeeded(picture.order.compactMap { session.place($0) }, camera: camera, shown: area)
            {
                MapMinimap(
                    picture: picture, camera: camera, shown: area, place: session.place,
                    onMove: {
                        isMoved = true
                        camera.center($0, at: CGPoint(x: area.midX, y: area.midY))
                    }, onDragging: { isInMinimap = $0 }
                )
                .padding(.trailing, edges.trailing + 12)
                .padding(.bottom, edges.bottom + 12)
            }
        }
    }

    // MARK: The camera

    private func resize(_ new: CGSize) {
        guard new.width > 0, new.height > 0 else { return }
        let old = size
        size = new
        if !isMoved {
            fit()
        } else {
            camera.pan(CGSize(width: (new.width - old.width) / 2, height: (new.height - old.height) / 2))
        }
    }

    private func fit() {
        camera = .fitting(picture.order.compactMap { session.place($0) }, in: shown)
    }

    /// The part that nothing covers.
    private var shown: CGRect {
        CGRect(
            x: covered.leading, y: covered.top, width: max(size.width - covered.leading - covered.trailing, 0),
            height: max(size.height - covered.top - covered.bottom, 0))
    }

    private func reveal() {
        guard let selected, let place = session.place(selected) else { return }
        let area = shown
        camera.reveal(place, in: area.insetBy(dx: min(40, area.width / 2.5), dy: min(40, area.height / 2.5)))
    }

    private func scroll(_ by: CGSize, zooms: Bool, at point: CGPoint) {
        isMoved = true
        if zooms { camera.zoom(exp(by.height * 0.01), around: point) } else { camera.pan(by) }
    }

    // MARK: Pressing

    /// On a touch screen an item moves after it is held, because a finger that moves the map often starts on an item.
    private var holding: CGPoint? {
        #if os(macOS)
            return nil
        #else
            guard let touch, touch.kind == .waiting, touch.item != nil || !isConnecting else { return nil }
            return touch.start
        #endif
    }

    private var movingKey: String? {
        guard let touch, case .moving = touch.kind else { return nil }
        return touch.item
    }

    private func pickUp() {
        guard let touch, touch.kind == .waiting else { return }
        if let key = touch.item {
            if let place = session.place(key) { self.touch?.kind = .moving(place) }
        } else {
            self.touch?.kind = .done
            holds += 1
            onAdd(camera.map(touch.start))
        }
    }

    private var press: some Gesture {
        DragGesture(minimumDistance: 0)
            .onChanged { value in
                if touch?.start != value.startLocation {
                    touch = Touch(start: value.startLocation, item: item(at: value.startLocation))
                }
                guard var now = touch, now.kind != .done else { return }
                let by = CGSize(
                    width: value.translation.width - now.last.width,
                    height: value.translation.height - now.last.height)
                if now.kind == .waiting {
                    guard hypot(by.width, by.height) >= Self.slop else { return }
                    now.kind = .panning
                    #if os(macOS)
                        if let key = now.item, let place = session.place(key) { now.kind = .moving(place) }
                    #endif
                }
                now.last = value.translation
                isMoved = true
                switch now.kind {
                case .waiting, .done: break
                case .panning: camera.pan(by)
                case .moving(let place):
                    now.kind = .moving(
                        CGPoint(x: place.x + by.width / camera.scale, y: place.y + by.height / camera.scale))
                }
                touch = now
            }
            .onEnded { _ in
                defer { touch = nil }
                guard let touch else { return }
                switch touch.kind {
                case .waiting:
                    #if os(macOS)
                        if touch.item == nil, !isConnecting, NSApp.currentEvent?.clickCount == 2 {
                            onAdd(camera.map(touch.start))
                            return
                        }
                    #endif
                    onPress(touch.item, camera.map(touch.start))
                case .panning, .done: break
                case .moving(let place):
                    // Held and let go without a move.
                    guard let key = touch.item else { return }
                    if touch.last == .zero {
                        onPress(key, place)
                    } else {
                        session.move(key, to: place)
                        onMoved()
                    }
                }
            }
    }

    private var magnify: some Gesture {
        MagnifyGesture()
            .onChanged { value in
                // The fingers mean the map now, not the item under the first of them.
                if touch?.kind != .panning { touch?.kind = .panning }
                isMoved = true
                let before = pinch.start == value.startLocation ? pinch.magnification : 1
                camera.zoom(value.magnification / before, around: value.startLocation)
                pinch = (value.startLocation, value.magnification)
            }
            .onEnded { _ in pinch = (.zero, 1) }
    }

    private func item(at point: CGPoint) -> String? {
        MapDrawing.item(
            at: point, in: painter.marks.lazy.map { (key: $0.item.id, at: $0.at, radius: $0.radius) }, reach: Self.reach
        )
    }

    // MARK: Drawing

    private var painter: MapPainter {
        MapPainter(
            picture: picture, camera: camera, selected: selected, isConnecting: isConnecting, moving: movingKey,
            labelSize: labelSize, hasGrid: true, at: at)
    }

    private func at(_ key: String) -> CGPoint? {
        if let touch, touch.item == key, case .moving(let place) = touch.kind { return camera.screen(place) }
        return session.place(key).map(camera.screen)
    }
}

/// The map as a list, for VoiceOver. It does not depend on the camera, so moving the map does not build it again.
private struct MapOutline: View, Equatable {
    let picture: MapPicture
    /// A press does something else then.
    let isConnecting: Bool
    let onSelect: (String) -> Void

    nonisolated static func == (a: Self, b: Self) -> Bool {
        a.picture == b.picture && a.isConnecting == b.isConnecting
    }

    var body: some View {
        VStack {
            ForEach(picture.order.compactMap { picture.nodes[$0] }) { item in
                Button(picture.spoken(item)) { onSelect(item.id) }
            }
        }
    }
}

#if os(macOS)
    /// Two fingers on a trackpad, or a wheel, move the map. With Command they zoom. SwiftUI gives a drawing no scroll events.
    private struct ScrollReader: NSViewRepresentable {
        let covered: EdgeInsets
        let onScroll: (CGSize, Bool, CGPoint) -> Void

        func makeNSView(context: Context) -> Reader { Reader() }
        func updateNSView(_ view: Reader, context: Context) {
            view.onScroll = onScroll
            view.leading = covered.leading
        }
        static func dismantleNSView(_ view: Reader, coordinator: ()) { view.stop() }

        final class Reader: NSView {
            var onScroll: (CGSize, Bool, CGPoint) -> Void = { _, _, _ in }
            /// How much of the left is under the list.
            var leading: CGFloat = 0
            private var monitor: Any?
            override var isFlipped: Bool { true }

            override func viewDidMoveToWindow() {
                super.viewDidMoveToWindow()
                stop()
                guard window != nil else { return }
                monitor = NSEvent.addLocalMonitorForEvents(matching: .scrollWheel) { [weak self] event in
                    MainActor.assumeIsolated { self?.take(event) ?? false } ? nil : event
                }
            }

            func stop() {
                if let monitor { NSEvent.removeMonitor(monitor) }
                monitor = nil
            }

            private func take(_ event: NSEvent) -> Bool {
                // A dialog over the map has a window of its own.
                guard let window, event.window === window, window.attachedSheet == nil, !isHiddenOrHasHiddenAncestor
                else { return false }
                let point = convert(event.locationInWindow, from: nil)
                guard bounds.contains(point), point.x >= leading else { return false }
                // The card over the map scrolls itself.
                if let hit = window.contentView?.hitTest(event.locationInWindow), hit.enclosingScrollView != nil {
                    return false
                }
                let step: CGFloat = event.hasPreciseScrollingDeltas ? 1 : 10
                onScroll(
                    CGSize(width: event.scrollingDeltaX * step, height: event.scrollingDeltaY * step),
                    event.modifierFlags.contains(.command), point)
                return true
            }
        }
    }
#endif
