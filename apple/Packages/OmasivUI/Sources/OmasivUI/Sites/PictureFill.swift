import OmasivKit
import SwiftUI

/// What is behind an edited picture: nothing, a colour or a gradient. The gradients are as the core paints them.
enum PictureFill: Equatable {
    struct Stop: Equatable {
        let colour: String
        let place: Int

        init(_ colour: String, _ place: Int) { (self.colour, self.place) = (colour, place) }
    }

    case none
    case solid(String)
    case linear(angle: Int, [Stop])
    case radial([Stop])
    /// Top left, top right, bottom left, bottom right.
    case mesh([String])

    struct Preset: Identifiable {
        let name: String
        let fill: PictureFill
        var id: String { name }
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
        Preset(name: "Glow", fill: .radial([Stop("#ffffff", 0), Stop("#cfd6ff", 100)])),
        Preset(name: "Spotlight", fill: .radial([Stop("#3b4466", 0), Stop("#0e1220", 100)])),
        Preset(name: "Sunrise", fill: .radial([Stop("#ffe2a8", 0), Stop("#f08a5d", 60), Stop("#7a3e65", 100)])),
        Preset(name: "Aurora", fill: .mesh(["#7ef2c8", "#5b6cf0", "#c38bff", "#1d2a6b"])),
        Preset(name: "Peach", fill: .mesh(["#ffd3b6", "#ffaaa5", "#ffe7a3", "#f48fb1"])),
        Preset(name: "Lagoon", fill: .mesh(["#a8edea", "#4fb3bf", "#fed6e3", "#2c5d8a"])),
        Preset(name: "Nebula", fill: .mesh(["#3a1c71", "#d76d77", "#ffaf7b", "#12123a"])),
        Preset(name: "Sage", fill: .mesh(["#e3eadb", "#9bb59a", "#f4efe1", "#5d7a64"])),
    ]

    var colour: String? { if case .solid(let colour) = self { colour } else { nil } }

    var gradient: MediaGradient? {
        func stops(_ list: [Stop]) -> [MediaStop] { list.map { MediaStop(color: $0.colour, pos: Int64($0.place)) } }
        return switch self {
        case .none, .solid: nil
        case .linear(let angle, let list):
            MediaGradient(kind: "linear", angle: Int64(angle), stops: stops(list), center: "", colors: [])
        case .radial(let list): MediaGradient(kind: "radial", angle: 0, stops: stops(list), center: "middle", colors: [])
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
        case .radial(let list):
            context.fill(
                path,
                with: .radialGradient(
                    Self.gradient(list), center: middle, startRadius: 0, endRadius: hypot(rect.width, rect.height) / 2))
        case .mesh(let colours):
            if let image = Self.mesh(colours) {
                context.draw(Image(decorative: image, scale: 1).interpolation(.high), in: rect)
            }
        }
    }

    private static func gradient(_ list: [Stop]) -> Gradient {
        Gradient(stops: list.map { Gradient.Stop(color: color($0.colour), location: CGFloat($0.place) / 100) })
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
