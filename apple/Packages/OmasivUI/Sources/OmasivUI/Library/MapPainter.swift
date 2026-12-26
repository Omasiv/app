import SwiftUI

/// Draws a map, on the screen and for a picture of it (ADR 0142, 0146).
@MainActor
struct MapPainter {
    struct Mark {
        let item: MapItem
        let at: CGPoint
        let radius: CGFloat
    }

    let picture: MapPicture
    let camera: MapCamera
    let selected: String?
    let isConnecting: Bool
    /// The item that is being moved.
    let moving: String?
    let labelSize: CGFloat
    let hasGrid: Bool
    /// Every item, the ones with the most connections first.
    let marks: [Mark]

    /// - Parameter at: where an item is on the screen.
    init(
        picture: MapPicture, camera: MapCamera, selected: String? = nil, isConnecting: Bool = false,
        moving: String? = nil, labelSize: CGFloat = 12, hasGrid: Bool, at: (String) -> CGPoint?
    ) {
        self.picture = picture
        self.camera = camera
        self.selected = selected
        self.isConnecting = isConnecting
        self.moving = moving
        self.labelSize = labelSize
        self.hasGrid = hasGrid
        marks = picture.order.compactMap { key in
            guard let item = picture.nodes[key], let point = at(key) else { return nil }
            let connections = picture.connections[key]?.count ?? 0
            return Mark(
                item: item, at: point, radius: MapDrawing.radius(connections: connections, scale: camera.scale))
        }
    }

    /// A line that was found, and one the user drew.
    static let foundLine = (width: CGFloat(1), opacity: 0.45)
    static let drawnLine = (width: CGFloat(2.5), opacity: 0.7)

    private func isBright(_ key: String) -> Bool {
        guard let selected, !isConnecting else { return true }
        return key == selected || picture.isConnected(selected, to: key)
    }

    func draw(in context: GraphicsContext, size: CGSize) {
        if hasGrid { drawGrid(in: context, size: size) }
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
        let plain = Palette.muted.opacity(isDim ? 0.15 : Self.foundLine.opacity)
        context.stroke(found, with: .color(plain), lineWidth: Self.foundLine.width)
        context.stroke(
            drawn, with: .color(Palette.muted.opacity(isDim ? 0.2 : Self.drawnLine.opacity)),
            lineWidth: Self.drawnLine.width)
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
        if mark.item.id == selected || mark.item.id == moving {
            let halo = Self.box(mark.at, mark.radius + 5)
            let path = Self.isAddress(mark.item.kind) ? Path(roundedRect: halo, cornerRadius: mark.radius * 0.5 + 5) : Path(ellipseIn: halo)
            context.fill(path, with: .color(Palette.accent.opacity(0.3)))
        }
        Self.draw(mark.item.kind, isMissing: mark.item.isMissing, at: mark.at, radius: mark.radius, in: context)
    }

    private static func box(_ center: CGPoint, _ radius: CGFloat) -> CGRect {
        CGRect(x: center.x - radius, y: center.y - radius, width: 2 * radius, height: 2 * radius)
    }

    private static func isAddress(_ kind: MapItemKind) -> Bool { [.saved, .url].contains(kind) }

    /// The shape of an item, on the map and where the shapes are explained.
    static func draw(
        _ kind: MapItemKind, isMissing: Bool, at center: CGPoint, radius: CGFloat, in context: GraphicsContext
    ) {
        let box = box(center, radius)
        let shape =
            isAddress(kind)
            ? Path(roundedRect: box, cornerRadius: radius * 0.5)
            : kind == .entry ? diamond(box.insetBy(dx: -1.5, dy: -1.5)) : Path(ellipseIn: box)
        let color = isAddress(kind) ? Palette.muted : Palette.accent
        let isOutline = isMissing || [.url, .tag, .plan].contains(kind)
        context.fill(shape, with: .color(isOutline ? Palette.page : color))
        context.stroke(
            shape, with: .color(isOutline ? color : Palette.page),
            style: StrokeStyle(
                lineWidth: isOutline ? 2 : 1, dash: isMissing || kind == .plan ? [3, 3] : []))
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
        let first = moving ?? selected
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
