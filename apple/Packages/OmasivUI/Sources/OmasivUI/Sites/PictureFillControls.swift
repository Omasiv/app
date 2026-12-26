import SwiftUI

extension PictureFill {
    /// One of the fill's colours.
    struct ColourPlace: Identifiable {
        let index: Int
        var id: Int { index }
    }
}

/// What is behind the picture: a kind, its ready-made fills, and its own colours (ADR 0240).
struct PictureFillControls: View {
    @Binding var edit: PictureEdit
    @Binding var fills: [PictureFill.Kind: PictureFill]
    /// Opens the picker of one of the fill's colours. The Mac's wells open the system's own window.
    let onColour: (Int) -> Void

    @Environment(\.wrapsChoices) private var wraps

    private var fill: PictureFill { edit.fill }

    var body: some View {
        VStack(spacing: wraps ? 24 : 14) {
            PillSegments(
                title: "Kind of fill", options: PictureFill.Kind.allCases, label: \.rawValue,
                selection: Binding(get: { fill.kind }, set: choose)
            )
            .padding(.horizontal, 16)
            if fill.kind == .none {
                Text("Clear parts stay clear. In a JPEG they are white.")
                    .font(.subheadline).foregroundStyle(Palette.muted)
                    .padding(.horizontal, 20)
            } else {
                EditChoices { ForEach(fill.kind.presets) { swatch($0) } }
            }
            own
        }
    }

    /// The kind the person left comes back as it was.
    private func choose(_ kind: PictureFill.Kind) {
        guard kind != fill.kind else { return }
        fills[fill.kind] = fill
        edit.choose(fills[kind] ?? kind.first)
    }

    @ViewBuilder
    private var own: some View {
        switch fill {
        case .none: EmptyView()
        case .solid: named(0)
        case .linear(let angle, let stops):
            stopControls(stops)
            EditRow(title: "Angle", value: "\(angle)°") {
                Slider(
                    value: Binding(
                        get: { Double(angle) }, set: { edit.fill = .linear(angle: Int($0.rounded()), fill.stops) }),
                    in: 0...359
                ) { Text("Angle") }
                .accessibilityValue("\(angle) degrees")
            }
        case .radial(let centre, let stops):
            stopControls(stops)
            PillSegments(
                title: "Centre", options: PictureFill.Centre.allCases, label: \.rawValue,
                selection: Binding(get: { centre }, set: { edit.fill = .radial($0, fill.stops) })
            )
            .frame(maxWidth: 320)
            .padding(.horizontal, 16)
        case .mesh:
            // As the corners are in the picture.
            Grid(horizontalSpacing: 12, verticalSpacing: 6) {
                GridRow { named(0); named(1) }
                GridRow { named(2); named(3) }
            }
        }
    }

    @ViewBuilder
    private func stopControls(_ stops: [PictureFill.Stop]) -> some View {
        StopBar(stops: stops) { edit.fill.move($0, to: $1) }.padding(.horizontal, 20)
        VStack(spacing: wraps ? 12 : 4) {
            ForEach(stops.indices, id: \.self) { stopRow($0, stops[$0], canRemove: stops.count > 2) }
        }
        Button("Add Colour") { edit.fill.addStop() }
            .pillStyle()
            .disabled(stops.count >= PictureFill.mostStops)
    }

    private func stopRow(_ index: Int, _ stop: PictureFill.Stop, canRemove: Bool) -> some View {
        let name = fill.colourName(index)
        return HStack(spacing: 0) {
            well(index).padding(.leading, 16)
            EditRow(title: name, value: "\(stop.place)%", isAligned: false) {
                Slider(
                    value: Binding(get: { Double(stop.place) }, set: { edit.fill.move(index, to: Int($0.rounded())) }),
                    in: 0...100
                ) { Text("Place of \(name)") }
                .accessibilityValue("\(stop.place)%")
            }
            .padding(.horizontal, -8)
            Button {
                edit.fill.removeStop(index)
            } label: {
                Image(systemName: "xmark")
                    .font(.footnote.weight(.semibold))
                    .foregroundStyle(Palette.muted)
                    .frame(width: 44, height: 44)
                    .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .disabled(!canRemove)
            .opacity(canRemove ? 1 : 0.3)
            .help("Remove \(name)")
            .accessibilityLabel("Remove \(name)")
        }
    }

    /// A colour with its name beside it.
    private func named(_ index: Int) -> some View {
        HStack(spacing: 8) {
            well(index)
            Text(fill.colourName(index)).font(.subheadline).foregroundStyle(Palette.text).accessibilityHidden(true)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.leading, 16)
    }

    @ViewBuilder
    private func well(_ index: Int) -> some View {
        let hex = fill.colours.indices.contains(index) ? fill.colours[index] : "#ffffff"
        let name = fill.colourName(index)
        #if os(macOS)
            ColorPicker(
                name,
                selection: Binding(
                    get: { PictureFill.color(hex) }, set: { edit.fill.recolour(index, PictureFill.hex($0)) }),
                supportsOpacity: false
            )
            .labelsHidden()
            .help("Choose \(name)")
        #else
            Button {
                onColour(index)
            } label: {
                FillCircle(fill: .solid(hex))
            }
            .buttonStyle(.plain)
            .accessibilityLabel(name)
            .accessibilityValue(hex)
            .accessibilityHint("Opens the colours")
        #endif
    }

    private func swatch(_ preset: PictureFill.Preset) -> some View {
        let isChosen = fill == preset.fill
        return Button {
            edit.choose(preset.fill)
        } label: {
            FillCircle(fill: preset.fill, isChosen: isChosen)
        }
        .buttonStyle(.plain)
        .help(preset.name)
        .accessibilityLabel(preset.name)
        .accessibilityAddTraits(isChosen ? .isSelected : [])
    }
}

/// A fill as a round button's face.
private struct FillCircle: View {
    let fill: PictureFill
    var isChosen = false

    var body: some View {
        Canvas { context, size in fill.draw(in: context, CGRect(origin: .zero, size: size)) }
            .clipShape(Circle())
            .overlay { Circle().strokeBorder(Palette.text.opacity(0.2)) }
            .padding(4)
            .overlay { if isChosen { Circle().strokeBorder(Palette.accent, lineWidth: 2) } }
            .frame(width: 44, height: 44)
            .contentShape(Circle())
    }
}

/// The gradient from its start to its end, with a handle on each colour. The sliders under it do the same for VoiceOver.
private struct StopBar: View {
    let stops: [PictureFill.Stop]
    let onMove: (Int, Int) -> Void
    @State private var held: Int?

    private static let handle: CGFloat = 26

    var body: some View {
        GeometryReader { room in
            let length = max(1, room.size.width - Self.handle)
            ZStack(alignment: .leading) {
                Capsule()
                    .fill(LinearGradient(gradient: PictureFill.gradient(stops), startPoint: .leading, endPoint: .trailing))
                    .overlay { Capsule().strokeBorder(Palette.text.opacity(0.2)) }
                    .frame(height: 16)
                    .padding(.horizontal, Self.handle / 2)
                ForEach(stops.indices, id: \.self) { index in
                    Circle()
                        .fill(PictureFill.color(stops[index].colour))
                        .overlay { Circle().strokeBorder(.white, lineWidth: 3) }
                        .shadow(color: .black.opacity(0.4), radius: 2)
                        .frame(width: Self.handle, height: Self.handle)
                        .offset(x: length * CGFloat(stops[index].place) / 100)
                        .zIndex(held == index ? 1 : 0)
                }
            }
            .frame(maxHeight: .infinity)
            .contentShape(Rectangle())
            .gesture(
                DragGesture(minimumDistance: 2)
                    .onChanged { value in
                        func place(_ x: CGFloat) -> Double { Double((x - Self.handle / 2) / length * 100) }
                        if held == nil {
                            held = Self.nearest(stops, to: place(value.startLocation.x), reach: Double(24 / length * 100))
                        }
                        if let held { onMove(held, Int(place(value.location.x).rounded())) }
                    }
                    .onEnded { _ in held = nil })
        }
        .frame(height: 44)
        .accessibilityHidden(true)
    }

    /// The colour a finger means. Of two at one place it is the later one, which is drawn on top.
    static func nearest(_ stops: [PictureFill.Stop], to place: Double, reach: Double) -> Int? {
        stops.indices.map { ($0, abs(Double(stops[$0].place) - place)) }.filter { $0.1 <= reach }
            .min { ($0.1, -$0.0) < ($1.1, -$1.0) }?.0
    }
}

#if os(iOS)
    /// The system's colours in a sheet of the app. `ColorPicker` opens them in a small popover, which the half open Duo cuts
    /// off.
    struct ColourSheet: View {
        let title: String
        let hex: String
        let onChoose: (String) -> Void

        var body: some View {
            SystemColours(hex: hex, onChoose: onChoose)
                .formSheet(title: title, closeTitle: "Done")
        }
    }

    private struct SystemColours: UIViewControllerRepresentable {
        let hex: String
        let onChoose: (String) -> Void
        @Environment(\.dismiss) private var dismiss

        final class Coordinator: NSObject, UIColorPickerViewControllerDelegate {
            var parent: SystemColours

            init(_ parent: SystemColours) { self.parent = parent }

            func colorPickerViewController(
                _ viewController: UIColorPickerViewController, didSelect color: UIColor, continuously: Bool
            ) {
                parent.onChoose(PictureFill.hex(Color(uiColor: color)))
            }

            func colorPickerViewControllerDidFinish(_ viewController: UIColorPickerViewController) { parent.dismiss() }
        }

        func makeCoordinator() -> Coordinator { Coordinator(self) }

        func makeUIViewController(context: Context) -> UIColorPickerViewController {
            let picker = UIColorPickerViewController()
            picker.supportsAlpha = false
            picker.selectedColor = UIColor(PictureFill.color(hex))
            picker.delegate = context.coordinator
            return picker
        }

        /// The picker keeps its own choice: setting it here would fight the finger.
        func updateUIViewController(_ picker: UIColorPickerViewController, context: Context) {
            context.coordinator.parent = self
        }
    }
#endif
