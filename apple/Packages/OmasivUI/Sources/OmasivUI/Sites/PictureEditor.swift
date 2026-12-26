import OmasivKit
import SwiftUI

/// Edits a picture of the site: the picture, the open tool's controls, and the tools (ADR 0235). It fills the screen, and is
/// a large sheet on the Mac.
struct PictureEditor: View {
    let media: SiteMedia
    let file: MediaAsset
    /// The picture's own format.
    let format: PictureChange.Format

    enum Tool: String, CaseIterable, Identifiable {
        case crop = "Crop"
        case size = "Size"
        case frame = "Frame"
        case format = "Format"
        var id: Self { self }
    }

    @State private var picture: EditablePicture?
    @State private var edit: PictureEdit
    @State private var tool = Tool.crop
    @State private var problem: String?
    @State private var isAskingSave = false
    @State private var isAskingDiscard = false
    @State private var isSaving = false
    /// What saving did, when there is something to say.
    @State private var done: String?
    @Environment(\.dismiss) private var dismiss

    init(media: SiteMedia, file: MediaAsset, format: PictureChange.Format) {
        self.media = media
        self.file = file
        self.format = format
        _edit = State(initialValue: PictureEdit(format: format))
    }

    private var hasChanges: Bool {
        // A shape that was chosen and cut nothing off is no change.
        var plain = edit
        plain.shape = .free
        return plain != PictureEdit(format: format)
    }

    var body: some View {
        chrome
            .interactiveDismissDisabled(hasChanges || isSaving)
            .task { await load() }
            .alert("Picture saved", isPresented: Binding(get: { done != nil }, set: { if !$0 { done = nil } })) {
                Button("OK") { dismiss() }
            } message: {
                Text(done ?? "")
            }
    }

    // MARK: The page

    #if os(macOS)
        private var chrome: some View {
            VStack(spacing: 0) {
                HStack(spacing: 12) {
                    cancelButton.pillStyle()
                    Text(title).font(.headline).foregroundStyle(Palette.text).lineLimit(1)
                        .frame(maxWidth: .infinity)
                        .accessibilityAddTraits(.isHeader)
                    saveButton
                }
                .padding(.horizontal, 20)
                .padding(.vertical, 16)
                content
            }
            .frame(minWidth: 720, idealWidth: 960, minHeight: 560, idealHeight: 720)
            .background(Palette.page.ignoresSafeArea())
        }
    #else
        private var chrome: some View {
            NavigationStack {
                content
                    .background(Palette.page.ignoresSafeArea())
                    .navigationTitle(title)
                    .navigationBarTitleDisplayMode(.inline)
                    .toolbar {
                        ToolbarItem(placement: .cancellationAction) { cancelButton }
                        ToolbarItem(placement: .confirmationAction) { saveButton }
                    }
            }
        }
    #endif

    private var title: String { "Edit \(MediaShelf.name(file))" }

    private var cancelButton: some View {
        Button("Cancel") { if hasChanges { isAskingDiscard = true } else { dismiss() } }
            .keyboardShortcut(.cancelAction)
            .disabled(isSaving)
            .confirmationDialog("Discard your changes?", isPresented: $isAskingDiscard, titleVisibility: .visible) {
                Button("Discard Changes", role: .destructive) { dismiss() }
                Button("Keep Editing", role: .cancel) {}
            }
    }

    @ViewBuilder
    private var saveButton: some View {
        if isSaving {
            ProgressView().controlSize(.small).accessibilityLabel("Saving")
        } else {
            Button {
                isAskingSave = true
            } label: {
                #if os(macOS)
                    FilledPillLabel(title: "Save…")
                #else
                    Text("Save…")
                #endif
            }
            #if os(macOS)
                .prominentPillStyle()
            #endif
            .keyboardShortcut("s")
            .disabled(picture == nil || !hasChanges)
            .confirmationDialog("Save the picture", isPresented: $isAskingSave, titleVisibility: .visible) {
                let posts = PictureChange.users(file).fresh
                Button("Save a Copy") { save(.copy) }
                if PictureChange.canReplace(file) {
                    if posts > 0 {
                        Button(posts == 1 ? "Save and Update 1 Post" : "Save and Update \(posts) Posts") { save(.update) }
                    }
                    if edit.format == format {
                        Button("Replace the Original", role: .destructive) { save(.replace) }
                    }
                }
                Button("Cancel", role: .cancel) {}
            } message: {
                Text(PictureChange.saveMessage(file, format: edit.format, isIncomplete: media.isUsageIncomplete))
            }
        }
    }

    private var content: some View {
        GeometryReader { room in
            VStack(spacing: 14) {
                if let problem { StatusNote(text: problem, isProblem: true).padding(.horizontal, 20) }
                stage.frame(maxWidth: .infinity, maxHeight: .infinity)
                if let picture {
                    // The controls scroll where there is little height, as on a phone on its side.
                    ViewThatFits(in: .vertical) {
                        controls(picture)
                        ScrollView { controls(picture) }
                    }
                    .frame(maxHeight: room.size.height * 0.45)
                    .fixedSize(horizontal: false, vertical: room.size.height > 520)
                    tools
                }
            }
            .padding(.bottom, 12)
        }
        .disabled(isSaving)
    }

    @ViewBuilder
    private var stage: some View {
        if let picture {
            if tool == .crop {
                CropStage(picture: picture, edit: $edit)
            } else {
                let painter = PicturePainter(picture: picture, edit: edit)
                let out = painter.geometry.out
                Canvas { context, size in painter.draw(in: context, size: size) }
                    .aspectRatio(CGFloat(out.width) / CGFloat(out.height), contentMode: .fit)
                    .padding(.horizontal, 24)
                    .accessibilityElement()
                    .accessibilityLabel("The edited picture, \(out.text)")
                    .accessibilityAddTraits(.isImage)
            }
        } else if problem == nil {
            ProgressView().accessibilityLabel("Loading the picture")
        }
    }

    private var tools: some View {
        HStack(spacing: 12) {
            PillSegments(title: "Tool", options: Tool.allCases, label: \.rawValue, selection: $tool)
                .frame(maxWidth: 420)
            PageButtons {
                Button {
                    edit = PictureEdit(format: format)
                } label: {
                    Label("Undo all changes", systemImage: "arrow.counterclockwise")
                }
                .help("Undo all changes")
                .disabled(!hasChanges)
            }
        }
        .padding(.horizontal, 16)
    }

    // MARK: The controls

    @ViewBuilder
    private func controls(_ picture: EditablePicture) -> some View {
        VStack(spacing: 14) {
            switch tool {
            case .crop: cropControls(picture.size)
            case .size: sizeControls(picture.size)
            case .frame: frameControls
            case .format: formatControls
            }
        }
        .frame(maxWidth: 620)
        .frame(maxWidth: .infinity)
    }

    @ViewBuilder
    private func cropControls(_ natural: PixelSize) -> some View {
        PageButtons {
            Button("Rotate", systemImage: "rotate.right") { edit.turn(natural) }.help("Rotate to the right")
            Button("Flip across", systemImage: "arrow.left.and.right.righttriangle.left.righttriangle.right") {
                edit.flip(horizontally: true)
            }
            .help("Swap left and right")
            Button("Flip down", systemImage: "arrow.up.and.down.righttriangle.up.righttriangle.down") {
                edit.flip(horizontally: false)
            }
            .help("Swap top and bottom")
        }
        choices(CropShape.allCases, chosen: edit.shape, title: \.rawValue) { edit.choose($0, natural) }
    }

    @ViewBuilder
    private func sizeControls(_ natural: PixelSize) -> some View {
        let g = PictureGeometry(natural, edit)
        let full = Int(g.cut.width)
        if full > 16 {
            row("Width", "\(g.sized.text)") {
                Slider(
                    value: Binding(
                        get: { Double(g.sized.width) },
                        set: { edit.width = Int($0.rounded()) >= full ? nil : Int($0.rounded()) }), in: 16...Double(full)
                ) { Text("Width") }
                .accessibilityValue(g.sized.text)
            }
            choices(
                [full] + [2400, 1600, 1200, 800, 400].filter { $0 < full }, chosen: g.sized.width,
                title: { $0 == full ? "Full size" : "\($0)" }
            ) { edit.width = $0 == full ? nil : $0 }
        } else {
            Text("This picture is too small to make smaller.").foregroundStyle(Palette.muted)
        }
    }

    @ViewBuilder
    private var frameControls: some View {
        choices(FrameSize.allCases, chosen: edit.frame, title: \.rawValue) { edit.frame = $0 }
        ScrollView(.horizontal) {
            HStack(spacing: 10) {
                ColorPicker(
                    "Own colour",
                    selection: Binding(
                        get: { PictureFill.color(edit.fill.colour ?? "#ffffff") },
                        set: { edit.choose(.solid(PictureFill.hex($0))) }), supportsOpacity: false
                )
                .labelsHidden()
                .help("Choose a colour")
                ForEach(PictureFill.presets) { swatch($0) }
            }
            .padding(.horizontal, 20)
            .padding(.vertical, 3)
        }
        .scrollIndicators(.hidden)
        percent("Padding", $edit.padding, most: 40)
        percent("Frame corners", $edit.frameCorners, most: 50)
        percent("Picture corners", $edit.pictureCorners, most: 50)
    }

    @ViewBuilder
    private var formatControls: some View {
        choices(PictureChange.Format.allCases, chosen: edit.format, title: \.rawValue) { edit.choose($0, own: format) }
        if edit.format.canBeLossless {
            Toggle("Lossless, a larger file", isOn: $edit.isLossless).padding(.horizontal, 20)
        }
        if edit.format != .png, !edit.isLossless { percent("Quality", $edit.quality, least: 10, most: 100) }
    }

    private func swatch(_ preset: PictureFill.Preset) -> some View {
        let isChosen = edit.fill == preset.fill
        return Button {
            edit.choose(preset.fill)
        } label: {
            Canvas { context, size in preset.fill.draw(in: context, CGRect(origin: .zero, size: size)) }
                .background(Palette.sunk)
                .clipShape(Circle())
                .overlay {
                    if preset.fill == .none { Image(systemName: "nosign").foregroundStyle(Palette.muted) }
                }
                .overlay { Circle().strokeBorder(Palette.text.opacity(0.2)) }
                .padding(4)
                .overlay { if isChosen { Circle().strokeBorder(Palette.accent, lineWidth: 2) } }
                .frame(width: 44, height: 44)
                .contentShape(Circle())
        }
        .buttonStyle(.plain)
        .help(preset.name)
        .accessibilityLabel(preset.name)
        .accessibilityAddTraits(isChosen ? .isSelected : [])
    }

    private func choices<Value: Hashable>(
        _ values: [Value], chosen: Value, title: @escaping (Value) -> String, choose: @escaping (Value) -> Void
    ) -> some View {
        ScrollView(.horizontal) {
            HStack(spacing: 8) {
                ForEach(values, id: \.self) { value in
                    if value == chosen {
                        Button(title(value)) { choose(value) }.prominentPillStyle().accessibilityAddTraits(.isSelected)
                    } else {
                        Button(title(value)) { choose(value) }.pillStyle()
                    }
                }
            }
            .padding(.horizontal, 20)
            .padding(.vertical, 3)
        }
        .scrollIndicators(.hidden)
    }

    private func percent(_ title: String, _ value: Binding<Int>, least: Int = 0, most: Int) -> some View {
        row(title, "\(value.wrappedValue)%") {
            Slider(
                value: Binding(get: { Double(value.wrappedValue) }, set: { value.wrappedValue = Int($0.rounded()) }),
                in: Double(least)...Double(most)
            ) { Text(title) }
            .accessibilityValue("\(value.wrappedValue)%")
        }
    }

    private func row(_ title: String, _ value: String, slider: () -> some View) -> some View {
        HStack(spacing: 12) {
            Text(title).foregroundStyle(Palette.text).accessibilityHidden(true)
            slider().labelsHidden()
            Text(value).monospacedDigit().foregroundStyle(Palette.muted).accessibilityHidden(true)
        }
        .font(.subheadline)
        .padding(.horizontal, 20)
    }

    // MARK: Loading and saving

    private func load() async {
        guard picture == nil else { return }
        do {
            let data = try await media.original(file)
            picture = try await Task.detached { try EditablePicture.read(data) }.value
        } catch is CancellationError {
        } catch {
            problem = AppModel.describe(error)
        }
    }

    private func save(_ how: SiteClient.MediaEditSave) {
        guard let picture, !isSaving else { return }
        isSaving = true
        problem = nil
        let wire = edit.wire(picture.size)
        Task {
            defer { isSaving = false }
            do {
                let result = try await media.saveEdit(of: file, wire, as: how)
                switch how {
                case .replace: dismiss()
                case .copy, .update: done = PictureChange.savedMessage(result)
                }
            } catch {
                problem = AppModel.describe(error)
            }
        }
    }
}

/// The whole picture with the crop box over it. A corner makes the box larger or smaller, and the inside moves it.
private struct CropStage: View {
    let picture: EditablePicture
    @Binding var edit: PictureEdit

    @State private var held: (grip: CropBox.Grip, box: CGRect)?
    /// How near a corner a finger or the pointer takes it.
    private static let reach: CGFloat = 32

    private var box: CGRect { edit.crop ?? CropBox.whole }

    /// Turned and flipped only.
    private var plain: PictureEdit {
        var plain = PictureEdit(format: edit.format)
        (plain.turns, plain.flipH, plain.flipV) = (edit.turns, edit.flipH, edit.flipV)
        return plain
    }

    var body: some View {
        let painter = PicturePainter(picture: picture, edit: plain)
        let turned = painter.geometry.turned
        GeometryReader { room in
            let size = room.size
            let place = CGRect(
                x: box.minX * size.width, y: box.minY * size.height, width: box.width * size.width,
                height: box.height * size.height)
            ZStack {
                Canvas { context, size in painter.draw(in: context, size: size) }
                Canvas { context, size in Self.drawBox(place, in: context, size: size) }
                    // The corners' marks are drawn a little outside the picture.
                    .padding(-Self.mark)
            }
            .contentShape(Rectangle().inset(by: -Self.reach))
            .gesture(drag(place, size))
        }
        .aspectRatio(CGFloat(turned.width) / CGFloat(turned.height), contentMode: .fit)
        .padding(.horizontal, 28)
        .padding(.vertical, 12)
        .accessibilityElement()
        .accessibilityLabel("Crop")
        .accessibilityValue(PictureGeometry(picture.size, edit).sizeAfterCrop.text)
        .accessibilityHint("Swipe up or down to keep more or less of the picture")
        .accessibilityAdjustableAction { direction in
            set(CropBox.scaled(box, by: direction == .increment ? 1.1 : 1 / 1.1))
        }
    }

    private static let mark: CGFloat = 3

    private static func drawBox(_ box: CGRect, in context: GraphicsContext, size: CGSize) {
        let box = box.offsetBy(dx: mark, dy: mark)
        var outside = Path(CGRect(x: mark, y: mark, width: size.width - 2 * mark, height: size.height - 2 * mark))
        outside.addRect(box)
        context.fill(outside, with: .color(.black.opacity(0.55)), style: FillStyle(eoFill: true))
        var lines = Path(box)
        for part in 1...2 {
            let (x, y) = (box.minX + box.width * CGFloat(part) / 3, box.minY + box.height * CGFloat(part) / 3)
            lines.move(to: CGPoint(x: x, y: box.minY))
            lines.addLine(to: CGPoint(x: x, y: box.maxY))
            lines.move(to: CGPoint(x: box.minX, y: y))
            lines.addLine(to: CGPoint(x: box.maxX, y: y))
        }
        context.stroke(lines, with: .color(.white.opacity(0.7)), lineWidth: 1)
        let arm = min(22, box.width / 3, box.height / 3)
        var corners = Path()
        for (x, dx) in [(box.minX, arm), (box.maxX, -arm)] {
            for (y, dy) in [(box.minY, arm), (box.maxY, -arm)] {
                corners.move(to: CGPoint(x: x + dx, y: y))
                corners.addLine(to: CGPoint(x: x, y: y))
                corners.addLine(to: CGPoint(x: x, y: y + dy))
            }
        }
        context.stroke(corners, with: .color(.black.opacity(0.4)), lineWidth: 6)
        context.stroke(corners, with: .color(.white), lineWidth: 4)
    }

    private func drag(_ place: CGRect, _ size: CGSize) -> some Gesture {
        DragGesture(minimumDistance: 1)
            .onChanged { value in
                guard size.width > 0, size.height > 0 else { return }
                if held == nil { held = Self.grip(at: value.startLocation, place).map { ($0, box) } }
                guard let held else { return }
                let moved = CGSize(
                    width: value.translation.width / size.width, height: value.translation.height / size.height)
                switch held.grip {
                case .inside: set(CropBox.moved(held.box, by: moved))
                case .corner(let isRight, let isBottom):
                    let corner = CGPoint(
                        x: (isRight ? held.box.maxX : held.box.minX) + moved.width,
                        y: (isBottom ? held.box.maxY : held.box.minY) + moved.height)
                    set(
                        CropBox.resized(
                            held.box, isRight: isRight, isBottom: isBottom, to: corner,
                            aspect: edit.cropAspect(picture.size),
                            least: CGSize(width: min(1, 24 / size.width), height: min(1, 24 / size.height))))
                }
            }
            .onEnded { _ in held = nil }
    }

    /// The nearest corner within reach, or the inside.
    static func grip(at point: CGPoint, _ place: CGRect) -> CropBox.Grip? {
        var best: (grip: CropBox.Grip, away: CGFloat)?
        for isRight in [false, true] {
            for isBottom in [false, true] {
                let away = hypot(
                    point.x - (isRight ? place.maxX : place.minX), point.y - (isBottom ? place.maxY : place.minY))
                if away <= reach, away < best?.away ?? .infinity { best = (.corner(isRight: isRight, isBottom: isBottom), away) }
            }
        }
        return best?.grip ?? (place.contains(point) ? .inside : nil)
    }

    private func set(_ new: CGRect) {
        let isWhole = new.width > 0.999 && new.height > 0.999
        edit.crop = isWhole ? nil : new
    }
}
