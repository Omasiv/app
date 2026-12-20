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

    private struct Mark {
        let item: MapItem
        let at: CGPoint
        let radius: CGFloat
    }

    #if os(macOS)
        private static let reach: CGFloat = 6
        private static let slop: CGFloat = 3
    #else
        private static let reach: CGFloat = 16
        private static let slop: CGFloat = 8
    #endif

    var body: some View {
        let marks = marks
        Canvas { context, size in draw(marks, in: &context, size: size) }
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
            at: point, in: marks.lazy.map { (key: $0.item.id, at: $0.at, radius: $0.radius) }, reach: Self.reach)
    }

    // MARK: Drawing

    private func at(_ key: String) -> CGPoint? {
        if let touch, touch.item == key, case .moving(let place) = touch.kind { return camera.screen(place) }
        return session.place(key).map(camera.screen)
    }

    /// Every item, the ones with the most connections first.
    private var marks: [Mark] {
        picture.order.compactMap { key in
            guard let item = picture.nodes[key], let point = at(key) else { return nil }
            let connections = picture.connections[key]?.count ?? 0
            return Mark(
                item: item, at: point, radius: MapDrawing.radius(connections: connections, scale: camera.scale))
        }
    }

    private func isBright(_ key: String) -> Bool {
        guard let selected, !isConnecting else { return true }
        return key == selected || picture.isConnected(selected, to: key)
    }

    private func draw(_ marks: [Mark], in context: inout GraphicsContext, size: CGSize) {
        drawGrid(in: context, size: size)
        let points = Dictionary(marks.map { ($0.item.id, $0.at) }, uniquingKeysWith: { first, _ in first })
        // The ones that the user drew are thicker.
        var (found, drawn, bright) = (Path(), Path(), (found: Path(), drawn: Path()))
        for line in picture.lines {
            guard let from = points[line.from], let to = points[line.to] else { continue }
            func add(_ path: inout Path) {
                path.move(to: from)
                path.addLine(to: to)
            }
            switch (isSelected(line), line.isManual) {
            case (true, true): add(&bright.drawn)
            case (true, false): add(&bright.found)
            case (false, true): add(&drawn)
            case (false, false): add(&found)
            }
        }
        let isDim = selected != nil && !isConnecting
        let plain = Palette.muted.opacity(isDim ? 0.15 : 0.45)
        context.stroke(found, with: .color(plain), lineWidth: 1)
        context.stroke(drawn, with: .color(Palette.muted.opacity(isDim ? 0.2 : 0.7)), lineWidth: 2.5)
        context.stroke(bright.found, with: .color(Palette.accent), lineWidth: 2)
        context.stroke(bright.drawn, with: .color(Palette.accent), lineWidth: 3.5)

        let shown = CGRect(origin: .zero, size: size).insetBy(dx: -40, dy: -40)
        let visible = marks.filter { shown.contains($0.at) }
        // The dim ones are under the others.
        for mark in visible where !isBright(mark.item.id) { draw(mark, in: context, opacity: 0.25) }
        for mark in visible where isBright(mark.item.id) { draw(mark, in: context, opacity: 1) }
        drawNames(visible, points: points, shown: shown, in: context)
    }

    private func drawGrid(in context: GraphicsContext, size: CGSize) {
        let (step, strength) = MapDrawing.grid(scale: camera.scale)
        // The first dot's number, counted from the map's origin, so that a dot stays the same one when the map moves.
        let first = (x: Int((-camera.origin.x / step).rounded(.up)), y: Int((-camera.origin.y / step).rounded(.up)))
        let count = (x: Int(size.width / step) + 1, y: Int(size.height / step) + 1)
        var (main, between) = (Path(), Path())
        for row in first.y..<(first.y + count.y) {
            for column in first.x..<(first.x + count.x) {
                let dot = CGRect(
                    x: camera.origin.x + CGFloat(column) * step - 1, y: camera.origin.y + CGFloat(row) * step - 1,
                    width: 2, height: 2)
                if row.isMultiple(of: 2), column.isMultiple(of: 2) {
                    main.addEllipse(in: dot)
                } else {
                    between.addEllipse(in: dot)
                }
            }
        }
        context.fill(main, with: .color(Palette.muted.opacity(0.3)))
        context.fill(between, with: .color(Palette.muted.opacity(0.3 * strength)))
    }

    private func isSelected(_ line: MapLine) -> Bool {
        selected != nil && (line.from == selected || line.to == selected)
    }

    private func draw(_ mark: Mark, in context: GraphicsContext, opacity: Double) {
        var context = context
        context.opacity = opacity
        let box = CGRect(
            x: mark.at.x - mark.radius, y: mark.at.y - mark.radius, width: 2 * mark.radius, height: 2 * mark.radius)
        let isAddress = [.saved, .url].contains(mark.item.kind)
        let shape =
            isAddress
            ? Path(roundedRect: box, cornerRadius: mark.radius * 0.5)
            : mark.item.kind == .entry ? Self.diamond(box.insetBy(dx: -1.5, dy: -1.5)) : Path(ellipseIn: box)
        let color = isAddress ? Palette.muted : Palette.accent
        let isOutline = mark.item.isMissing || [.url, .tag, .plan].contains(mark.item.kind)
        if mark.item.id == selected || mark.item.id == movingKey {
            let halo = box.insetBy(dx: -5, dy: -5)
            let path = isAddress ? Path(roundedRect: halo, cornerRadius: mark.radius * 0.5 + 5) : Path(ellipseIn: halo)
            context.fill(path, with: .color(Palette.accent.opacity(0.3)))
        }
        context.fill(shape, with: .color(isOutline ? Palette.page : color))
        context.stroke(
            shape, with: .color(isOutline ? color : Palette.page),
            style: StrokeStyle(
                lineWidth: isOutline ? 2 : 1, dash: mark.item.isMissing || mark.item.kind == .plan ? [3, 3] : []))
    }

    private static func diamond(_ box: CGRect) -> Path {
        Path { path in
            path.move(to: CGPoint(x: box.midX, y: box.minY))
            path.addLine(to: CGPoint(x: box.maxX, y: box.midY))
            path.addLine(to: CGPoint(x: box.midX, y: box.maxY))
            path.addLine(to: CGPoint(x: box.minX, y: box.midY))
            path.closeSubpath()
        }
    }

    private func drawNames(
        _ marks: [Mark], points: [String: CGPoint], shown: CGRect, in context: GraphicsContext
    ) {
        var labels = MapLabels()
        // A name may cover a dim item.
        for mark in marks where isBright(mark.item.id) {
            labels.block(CGRect(origin: mark.at, size: .zero).insetBy(dx: -mark.radius, dy: -mark.radius))
        }
        func name(_ mark: Mark, always: Bool) {
            let text = MapDrawing.label(mark.item.title)
            let top = CGPoint(x: mark.at.x, y: mark.at.y + mark.radius + 3)
            // A guess first: laying out a name that does not fit costs more than all the rest.
            let guess = CGRect(
                x: top.x - CGFloat(text.count) * labelSize * 0.2, y: top.y,
                width: CGFloat(text.count) * labelSize * 0.4, height: labelSize)
            guard always || labels.isFree(guess) else { return }
            let drawn = context.resolve(
                Text(text).font(.system(size: labelSize, weight: always ? .semibold : .regular))
                    .foregroundStyle(Palette.text))
            let size = drawn.measure(in: CGSize(width: 400, height: 100))
            let box = CGRect(x: top.x - size.width / 2, y: top.y, width: size.width, height: size.height)
            guard labels.take(box) || always else { return }
            context.fill(
                Path(roundedRect: box.insetBy(dx: -3, dy: 0), cornerRadius: 4),
                with: .color(Palette.page.opacity(0.85)))
            context.draw(drawn, in: box)
        }
        let first = movingKey ?? selected
        if let mark = marks.first(where: { $0.item.id == first }) { name(mark, always: true) }
        for mark in marks where mark.item.id != first && isBright(mark.item.id) { name(mark, always: false) }

        // The user's words for a line, where there is room on it.
        for line in picture.lines where !line.label.isEmpty {
            let isNear = isSelected(line)
            guard isNear || (camera.scale >= 0.6 && (selected == nil || isConnecting)), let from = points[line.from],
                let to = points[line.to]
            else { continue }
            let middle = CGPoint(x: (from.x + to.x) / 2, y: (from.y + to.y) / 2)
            guard shown.contains(middle) else { continue }
            let drawn = context.resolve(
                Text(MapDrawing.label(line.label)).font(.system(size: labelSize - 1).italic())
                    .foregroundStyle(isNear ? Palette.text : Palette.muted))
            let size = drawn.measure(in: CGSize(width: 400, height: 100))
            let box = CGRect(
                x: middle.x - size.width / 2, y: middle.y - size.height / 2, width: size.width, height: size.height)
            guard labels.take(box) else { continue }
            context.fill(
                Path(roundedRect: box.insetBy(dx: -4, dy: -1), cornerRadius: 5), with: .color(Palette.page.opacity(0.9))
            )
            context.draw(drawn, in: box)
        }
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
