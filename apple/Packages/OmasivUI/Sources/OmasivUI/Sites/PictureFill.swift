import OmasivKit
import SwiftUI

/// What is behind an edited picture: nothing, a colour or a gradient. The gradients are as the core paints them.
enum PictureFill: Equatable {
    struct Stop: Equatable {
        var colour: String
        /// Percent along the gradient.
        var place: Int

        init(_ colour: String, _ place: Int) { (self.colour, self.place) = (colour, place) }
    }

    enum Kind: String, CaseIterable, Identifiable {
        case none = "None"
        case solid = "Solid"
        case linear = "Linear"
        case radial = "Radial"
        case mesh = "Mesh"
        var id: Self { self }

        var presets: [Preset] { PictureFill.presets.filter { $0.fill.kind == self } }
        /// What the kind starts with.
        var first: PictureFill { presets.first?.fill ?? .none }
    }

    /// Where a radial gradient starts.
    enum Centre: String, CaseIterable, Identifiable {
        case middle = "Middle"
        case top = "Top"
        case corner = "Corner"
        var id: Self { self }

        func point(in rect: CGRect) -> CGPoint {
            switch self {
            case .middle: CGPoint(x: rect.midX, y: rect.midY)
            case .top: CGPoint(x: rect.midX, y: rect.minY)
            case .corner: CGPoint(x: rect.minX, y: rect.minY)
            }
        }
    }

    case none
    case solid(String)
    case linear(angle: Int, [Stop])
    case radial(Centre, [Stop])
    /// Top left, top right, bottom left, bottom right.
    case mesh([String])

    struct Preset: Identifiable {
        let name: String
        let fill: PictureFill
        var id: String { fill.kind.rawValue + name }
    }

    static let presets: [Preset] = [
        Preset(name: "None", fill: .none),
        Preset(name: "White", fill: .solid("#ffffff")),
        Preset(name: "Paper", fill: .solid("#f5f1e8")),
        Preset(name: "Mist", fill: .solid("#e6e9ef")),
        Preset(name: "Ink", fill: .solid("#1d2433")),
        Preset(name: "Black", fill: .solid("#000000")),
        Preset(name: "Indigo", fill: .solid("#4f5bd5")),
        Preset(name: "Dusk", fill: .linear(angle: 160, [Stop("#f7c59f", 0), Stop("#5b6c8f", 60), Stop("#24324f", 100)])),
        Preset(name: "Sea", fill: .linear(angle: 135, [Stop("#9fe2d6", 0), Stop("#2f6f8e", 100)])),
        Preset(name: "Ember", fill: .linear(angle: 200, [Stop("#f2c36b", 0), Stop("#a1562a", 55), Stop("#3a2f6b", 100)])),
        Preset(name: "Mint", fill: .linear(angle: 90, [Stop("#d6f5e3", 0), Stop("#6fc2a0", 100)])),
        Preset(name: "Slate", fill: .linear(angle: 180, [Stop("#8b93a7", 0), Stop("#2b3140", 100)])),
        Preset(name: "Blush", fill: .linear(angle: 45, [Stop("#ffd6e0", 0), Stop("#c7b8ff", 100)])),
        Preset(name: "Glow", fill: .radial(.middle, [Stop("#ffffff", 0), Stop("#cfd6ff", 100)])),
        Preset(name: "Spotlight", fill: .radial(.middle, [Stop("#3b4466", 0), Stop("#0e1220", 100)])),
        Preset(name: "Sunrise", fill: .radial(.middle, [Stop("#ffe2a8", 0), Stop("#f08a5d", 60), Stop("#7a3e65", 100)])),
        Preset(name: "Vignette", fill: .radial(.middle, [Stop("#f5f1e8", 40), Stop("#b8ad96", 100)])),
        Preset(name: "Lagoon", fill: .radial(.middle, [Stop("#b8f0e6", 0), Stop("#1f6f78", 100)])),
        Preset(name: "Aurora", fill: .mesh(["#7ef2c8", "#5b6cf0", "#c38bff", "#1d2a6b"])),
        Preset(name: "Peach", fill: .mesh(["#ffd3b6", "#ffaaa5", "#ffe7a3", "#f48fb1"])),
        Preset(name: "Lagoon", fill: .mesh(["#a8edea", "#4fb3bf", "#fed6e3", "#2c5d8a"])),
        Preset(name: "Nebula", fill: .mesh(["#3a1c71", "#d76d77", "#ffaf7b", "#12123a"])),
        Preset(name: "Sage", fill: .mesh(["#e3eadb", "#9bb59a", "#f4efe1", "#5d7a64"])),
    ]

    var kind: Kind {
        switch self {
        case .none: .none
        case .solid: .solid
        case .linear: .linear
        case .radial: .radial
        case .mesh: .mesh
        }
    }

    // MARK: Changing

    static let mostStops = 8
    static let corners = ["Top left", "Top right", "Bottom left", "Bottom right"]

    /// The colours along a linear or radial gradient, in the order they were added. Empty for the others.
    var stops: [Stop] {
        get {
            switch self {
            case .linear(_, let list), .radial(_, let list): list
            case .none, .solid, .mesh: []
            }
        }
        set {
            switch self {
            case .linear(let angle, _): self = .linear(angle: angle, newValue)
            case .radial(let centre, _): self = .radial(centre, newValue)
            case .none, .solid, .mesh: break
            }
        }
    }

    /// Every colour of the fill, and what each is called.
    var colours: [String] {
        switch self {
        case .none: []
        case .solid(let hex): [hex]
        case .linear(_, let list), .radial(_, let list): list.map(\.colour)
        case .mesh(let list): list
        }
    }

    func colourName(_ index: Int) -> String {
        switch self {
        case .none, .solid: "Own colour"
        case .linear, .radial: "Colour \(index + 1)"
        case .mesh: Self.corners.indices.contains(index) ? Self.corners[index] : "Colour"
        }
    }

    mutating func recolour(_ index: Int, _ hex: String) {
        guard colours.indices.contains(index) else { return }
        switch self {
        case .none: break
        case .solid: self = .solid(hex)
        case .linear, .radial: stops[index].colour = hex
        case .mesh(var list):
            list[index] = hex
            self = .mesh(list)
        }
    }

    mutating func move(_ index: Int, to place: Int) {
        guard stops.indices.contains(index) else { return }
        stops[index].place = min(max(place, 0), 100)
    }

    /// Adds a colour in the middle of the widest gap, blended from its two sides, so that the gradient looks the same until
    /// the new colour is changed.
    mutating func addStop() {
        let sorted = Self.sorted(stops)
        guard sorted.count >= 2, sorted.count < Self.mostStops else { return }
        let gaps = zip(sorted, sorted.dropFirst())
        guard let (a, b) = gaps.max(by: { $0.1.place - $0.0.place < $1.1.place - $1.0.place }) else { return }
        let place = (a.place + b.place) / 2
        let share = b.place > a.place ? Double(place - a.place) / Double(b.place - a.place) : 0
        let blend = zip(Self.parts(a.colour), Self.parts(b.colour)).map { Int(($0 + ($1 - $0) * share).rounded()) }
        stops.append(Stop(String(format: "#%02x%02x%02x", blend[0], blend[1], blend[2]), place))
    }

    /// A gradient keeps at least two.
    mutating func removeStop(_ index: Int) {
        guard stops.count > 2, stops.indices.contains(index) else { return }
        stops.remove(at: index)
    }

    /// By place, and as they were where two share one, as the core sorts them.
    static func sorted(_ stops: [Stop]) -> [Stop] {
        stops.enumerated().sorted { ($0.element.place, $0.offset) < ($1.element.place, $1.offset) }.map(\.element)
    }

    var colour: String? { if case .solid(let colour) = self { colour } else { nil } }

    var gradient: MediaGradient? {
        func stops(_ list: [Stop]) -> [MediaStop] { list.map { MediaStop(color: $0.colour, pos: Int64($0.place)) } }
        return switch self {
        case .none, .solid: nil
        case .linear(let angle, let list):
            MediaGradient(kind: "linear", angle: Int64(angle), stops: stops(list), center: "", colors: [])
        case .radial(let centre, let list):
            MediaGradient(
                kind: "radial", angle: 0, stops: stops(list), center: centre.rawValue.lowercased(), colors: [])
        case .mesh(let colours): MediaGradient(kind: "mesh", angle: 0, stops: [], center: "", colors: colours)
        }
    }

    // MARK: Drawing

    func draw(in context: GraphicsContext, _ rect: CGRect) {
        let path = Path(rect)
        let middle = CGPoint(x: rect.midX, y: rect.midY)
        switch self {
        case .none: break
        case .solid(let hex): context.fill(path, with: .color(Self.color(hex)))
        case .linear(let angle, let list):
            // As in CSS: 0 runs from the bottom to the top, and 90 from the left to the right.
            let turn = Double(angle) * .pi / 180
            let (dx, dy) = (sin(turn), -cos(turn))
            let half = (abs(rect.width * dx) + abs(rect.height * dy)) / 2
            context.fill(
                path,
                with: .linearGradient(
                    Self.gradient(list), startPoint: CGPoint(x: middle.x - dx * half, y: middle.y - dy * half),
                    endPoint: CGPoint(x: middle.x + dx * half, y: middle.y + dy * half)))
        case .radial(let centre, let list):
            // It reaches the farthest corner.
            let from = centre.point(in: rect)
            context.fill(
                path,
                with: .radialGradient(
                    Self.gradient(list), center: from, startRadius: 0,
                    endRadius: hypot(max(from.x - rect.minX, rect.maxX - from.x), max(from.y - rect.minY, rect.maxY - from.y))))
        case .mesh(let colours):
            if let image = Self.mesh(colours) {
                context.draw(Image(decorative: image, scale: 1).interpolation(.high), in: rect)
            }
        }
    }

    static func gradient(_ list: [Stop]) -> Gradient {
        Gradient(stops: sorted(list).map { Gradient.Stop(color: color($0.colour), location: CGFloat($0.place) / 100) })
    }

    /// "#rrggbb" as red, green and blue from 0 to 255. Black for anything else.
    static func parts(_ hex: String) -> [Double] {
        let value = Int(hex.dropFirst(), radix: 16) ?? 0
        return [Double(value >> 16 & 255), Double(value >> 8 & 255), Double(value & 255)]
    }

    static func color(_ hex: String) -> Color {
        let p = parts(hex)
        return Color(.sRGB, red: p[0] / 255, green: p[1] / 255, blue: p[2] / 255)
    }

    static func hex(_ color: Color) -> String {
        let c = color.resolve(in: EnvironmentValues())
        func byte(_ part: Float) -> Int { Int((min(max(part, 0), 1) * 255).rounded()) }
        return String(format: "#%02x%02x%02x", byte(c.red), byte(c.green), byte(c.blue))
    }

    /// Four corners blended smoothly, small: it is drawn stretched.
    private static func mesh(_ colours: [String]) -> CGImage? {
        guard colours.count == 4 else { return nil }
        let corners = colours.map(parts)
        let side = 48
        func smooth(_ t: Double) -> Double { t * t * (3 - 2 * t) }
        var bytes: [UInt8] = []
        bytes.reserveCapacity(side * side * 4)
        for y in 0..<side {
            let v = smooth((Double(y) + 0.5) / Double(side))
            for x in 0..<side {
                let u = smooth((Double(x) + 0.5) / Double(side))
                for i in 0..<3 {
                    let top = corners[0][i] + (corners[1][i] - corners[0][i]) * u
                    let bottom = corners[2][i] + (corners[3][i] - corners[2][i]) * u
                    bytes.append(UInt8((top + (bottom - top) * v).rounded()))
                }
                bytes.append(255)
            }
        }
        guard let space = CGColorSpace(name: CGColorSpace.sRGB), let data = CGDataProvider(data: Data(bytes) as CFData)
        else { return nil }
        return CGImage(
            width: side, height: side, bitsPerComponent: 8, bitsPerPixel: 32, bytesPerRow: side * 4, space: space,
            bitmapInfo: CGBitmapInfo(rawValue: CGImageAlphaInfo.noneSkipLast.rawValue), provider: data, decode: nil,
            shouldInterpolate: true, intent: .defaultIntent)
    }
}

/// Draws an edited picture as the core will make it.
struct PicturePainter {
    let picture: EditablePicture
    let edit: PictureEdit

    var geometry: PictureGeometry { PictureGeometry(picture.size, edit) }

    /// - Parameter size: the room for the whole result, in its shape.
    func draw(in context: GraphicsContext, size: CGSize) {
        let g = geometry
        let whole = CGRect(origin: .zero, size: size)
        // A JPEG has no transparency: what is left goes onto white.
        if edit.format == .jpeg { context.fill(Path(whole), with: .color(.white)) }
        var context = context
        if edit.frameCorners > 0 {
            let radius = CGFloat(edit.frameCorners) * min(size.width, size.height) / 100
            context.clip(to: Path(roundedRect: whole, cornerRadius: radius, style: .circular))
        }
        edit.fill.draw(in: context, whole)

        let scale = size.width / CGFloat(g.out.width)
        let box = CGSize(width: CGFloat(g.box.width) * scale, height: CGFloat(g.box.height) * scale)
        let place = CGRect(
            x: whole.midX - box.width / 2, y: whole.midY - box.height / 2, width: box.width, height: box.height)
        context.clip(
            to: Path(
                roundedRect: place, cornerRadius: CGFloat(edit.pictureCorners) * min(box.width, box.height) / 100,
                style: .circular))
        // From the last step back to the first: the size, the crop, the flip, the turn.
        context.translateBy(x: place.minX, y: place.minY)
        context.scaleBy(x: box.width / g.cut.width, y: box.height / g.cut.height)
        context.translateBy(
            x: CGFloat(g.turned.width) / 2 - g.cut.minX, y: CGFloat(g.turned.height) / 2 - g.cut.minY)
        context.scaleBy(x: edit.flipH ? -1 : 1, y: edit.flipV ? -1 : 1)
        context.rotate(by: .degrees(Double(edit.turns) * 90))
        let (w, h) = (CGFloat(picture.size.width), CGFloat(picture.size.height))
        context.draw(
            Image(decorative: picture.image, scale: 1).interpolation(.high),
            in: CGRect(x: -w / 2, y: -h / 2, width: w, height: h))
    }
}
