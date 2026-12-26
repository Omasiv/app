import SwiftUI

/// The whole map, small, in the corner of a large screen, with the part that shows (ADR 0252). A press or a drag in it moves
/// the map there.
struct MapMinimap: View {
    static let size = CGSize(width: 168, height: 112)

    let picture: MapPicture
    let camera: MapCamera
    /// The part of the canvas that nothing covers.
    let shown: CGRect
    let place: (String) -> CGPoint?
    let onMove: (CGPoint) -> Void
    let onDragging: (Bool) -> Void

    var body: some View {
        let places = picture.order.compactMap(place)
        let small = Self.camera(places)
        Canvas { context, _ in
            var dots = Path()
            for place in places {
                let at = small.screen(place)
                dots.addEllipse(in: CGRect(x: at.x - 1.5, y: at.y - 1.5, width: 3, height: 3))
            }
            context.fill(dots, with: .color(Palette.muted))
            let part = Path(roundedRect: Self.part(shown, of: camera, in: small), cornerRadius: 3)
            context.fill(part, with: .color(Palette.accent.opacity(0.15)))
            context.stroke(part, with: .color(Palette.accent), lineWidth: 1.5)
        }
        .frame(width: Self.size.width, height: Self.size.height)
        .background(Palette.sunk)
        // As the open item's card.
        .clipShape(RoundedRectangle(cornerRadius: 20))
        .overlay { RoundedRectangle(cornerRadius: 20).strokeBorder(Palette.line) }
        .contentShape(Rectangle())
        .gesture(
            DragGesture(minimumDistance: 0)
                .onChanged {
                    onDragging(true)
                    onMove(small.map($0.location))
                }
                .onEnded { _ in onDragging(false) }
        )
        // VoiceOver has every item as a list already.
        .accessibilityHidden(true)
    }

    /// Fits every place in the box, however far apart they are.
    static func camera(_ places: [CGPoint], in size: CGSize = size, margin: CGFloat = 14) -> MapCamera {
        guard let box = MapCamera.box(places) else { return MapCamera() }
        let scale = min(
            (size.width - 2 * margin) / max(box.width, 1), (size.height - 2 * margin) / max(box.height, 1), 1)
        return MapCamera(
            scale: scale,
            origin: CGPoint(x: size.width / 2 - box.midX * scale, y: size.height / 2 - box.midY * scale))
    }

    /// Where the part of the map that shows is in the small one.
    static func part(_ shown: CGRect, of camera: MapCamera, in small: MapCamera) -> CGRect {
        let (a, b) = (
            small.screen(camera.map(CGPoint(x: shown.minX, y: shown.minY))),
            small.screen(camera.map(CGPoint(x: shown.maxX, y: shown.maxY)))
        )
        return CGRect(x: a.x, y: a.y, width: b.x - a.x, height: b.y - a.y)
    }

    /// There is room beside the open item's card, and some of the map is out of sight.
    static func isNeeded(_ places: [CGPoint], camera: MapCamera, shown: CGRect) -> Bool {
        guard shown.width >= 640, shown.height >= 320, let box = MapCamera.box(places) else { return false }
        return !shown.contains(camera.screen(CGPoint(x: box.minX, y: box.minY)))
            || !shown.contains(camera.screen(CGPoint(x: box.maxX, y: box.maxY)))
    }
}
