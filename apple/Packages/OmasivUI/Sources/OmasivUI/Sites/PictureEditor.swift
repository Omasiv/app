import OmasivKit
import SwiftUI

enum PictureEditorScreen: LayoutScreen {
    case editor
}

/// On the open Duo the picture is on one side and its controls on the other, and nothing is on the crease (ADR 0238).
enum PictureEditorLayouts {
    static let registry = LayoutRegistry<PictureEditorScreen>([
        .editor: [
            .mac: FamilyLayout(landscape: .single, portrait: .single),
            .phone: FamilyLayout(landscape: .single, portrait: .single),
            .book: FamilyLayout(landscape: .split(.hinge), portrait: .single),
            // The Duo open flat. The iPad has room for the controls under the picture.
            .tablet: FamilyLayout(landscape: .split(.fraction(0.55)), portrait: .single),
        ]
    ])

    static func shape(target: LayoutTarget, size: CGSize) -> LayoutShape {
        guard target != .iPad else { return .single }
        return registry.shape(for: .editor, target: target, isLandscape: size.width > size.height) ?? .single
    }
}

/// Edits a picture of the site: the picture, the open tool's controls, and the tools (ADR 0235). It fills the screen, and is
/// a large sheet on the Mac.
struct PictureEditor: View {
    /// The picture in the site's media; nil for one that is not on the site yet.
    private let saved: (media: SiteMedia, file: MediaAsset)?
    /// The picture that is about to be added, and what adds it (ADR 0243).
    private let new: (file: PickedFile, add: (Data, String) -> Void)?
    /// The picture's own format.
    let format: PictureChange.Format

    enum Tool: String, CaseIterable, Identifiable {
        case crop = "Crop"
        case size = "Size"
        case frame = "Frame"
        case fill = "Fill"
        case format = "Format"
        var id: Self { self }
    }

    @State private var picture: EditablePicture?
    @State private var original: Data?
    /// The size in bytes of the file the edit makes, or made before the last change. Nil when it is not known.
    @State private var made: Int64?
    @State private var isMeasuring = false
    /// The last measure asked for. They run one at a time: the core can't stop one, and a large picture takes a while.
    @State private var measuring: Task<Int64?, Never>?
    @Environment(\.layoutTarget) private var layoutTarget
    @State private var edit: PictureEdit
    @State private var tool = Tool.crop
    /// The last fill of each kind, so that looking at another kind loses nothing.
    @State private var fills: [PictureFill.Kind: PictureFill] = [:]
    /// The colour of the fill whose picker is open.
    @State private var colour: PictureFill.ColourPlace?
    @State private var problem: String?
    @State private var isAskingSave = false
    @State private var isAskingDiscard = false
    @State private var isSaving = false
    /// What saving did, when there is something to say.
    @State private var done: String?
    @Environment(\.dismiss) private var dismiss

    init(media: SiteMedia, file: MediaAsset, format: PictureChange.Format) {
        saved = (media, file)
        new = nil
        self.format = format
        _edit = State(initialValue: PictureEdit(format: format))
    }

    /// Edits a picture before it is added. `onAdd` gets the edited one with its name.
    init(new file: PickedFile, format: PictureChange.Format, onAdd: @escaping (Data, String) -> Void) {
        saved = nil
        new = (file, onAdd)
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
            .task(id: edit) { await measure() }
            #if os(iOS)
                // Here and not on the circle, which goes when the Duo folds.
                .sheet(item: $colour) { place in
                    ColourSheet(
                        title: edit.fill.colourName(place.index),
                        hex: edit.fill.colours.indices.contains(place.index) ? edit.fill.colours[place.index] : "#ffffff"
                    ) { edit.fill.recolour(place.index, $0) }
                }
            #endif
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
                    .sheetPage()
                    .navigationTitle(title)
                    .navigationBarTitleDisplayMode(.inline)
                    .toolbar {
                        ToolbarItem(placement: .cancellationAction) { cancelButton }
                        // In the bar, or the open Duo's rail, so that the tools have the whole width.
                        ToolbarItem(placement: .primaryAction) { undoButton }
                        ToolbarItem(placement: .confirmationAction) { saveButton }
                    }
            }
        }
    #endif

    private var title: String { "Edit \(saved.map { MediaShelf.name($0.file) } ?? new?.file.name ?? "")" }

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
            ProgressView().controlSize(.small).accessibilityLabel(new == nil ? "Saving" : "Adding")
        } else if let new {
            Button {
                add(new.file, with: new.add)
            } label: {
                #if os(macOS)
                    FilledPillLabel(title: "Add")
                #else
                    Text("Add")
                #endif
            }
            #if os(macOS)
                .prominentPillStyle()
            #endif
            .keyboardShortcut("s")
            .disabled(picture == nil)
        } else if let (media, file) = saved {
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
            let shape = PictureEditorLayouts.shape(target: layoutTarget, size: room.size)
            if case .split = shape { beside(shape) } else { stacked(room.size) }
        }
        .disabled(isSaving)
    }

    /// The picture beside its controls.
    private func beside(_ shape: LayoutShape) -> some View {
        AdaptiveScreen(shape: shape, gap: 0) {
            VStack(spacing: 14) {
                stage.frame(maxWidth: .infinity, maxHeight: .infinity)
                if let picture { result(picture) }
            }
            .padding(.bottom, 20)
        } secondary: {
            VStack(spacing: 20) {
                if let problem { StatusNote(text: problem, isProblem: true).padding(.horizontal, 20) }
                if let picture {
                    tools
                    ScrollView { controls(picture, wraps: true) }.scrollBounceBehavior(.basedOnSize)
                }
            }
            .padding(.vertical, 12)
            .frame(maxHeight: .infinity, alignment: .top)
        }
    }

    /// The picture over its controls.
    private func stacked(_ room: CGSize) -> some View {
        VStack(spacing: 14) {
            if let problem { StatusNote(text: problem, isProblem: true).padding(.horizontal, 20) }
            stage.frame(maxWidth: .infinity, maxHeight: .infinity)
            if let picture {
                result(picture)
                // The controls scroll where there is little height, as on a phone on its side.
                if tool == .fill {
                    // One height for every kind, so that the kinds stay under the finger that chooses them.
                    ScrollView { controls(picture) }.frame(height: min(room.height * 0.45, 320))
                } else {
                    ViewThatFits(in: .vertical) {
                        controls(picture)
                        ScrollView { controls(picture) }
                    }
                    .frame(maxHeight: room.height * 0.45)
                    .fixedSize(horizontal: false, vertical: room.height > 520)
                }
                tools
            }
        }
        .padding(.bottom, 12)
    }

    /// The pixels and the bytes of the file that saving makes, and what the picture has now.
    private func result(_ picture: EditablePicture) -> some View {
        let now = PictureEdit.sizeText(picture.size, bytes: original.map { Int64($0.count) })
        return HStack(spacing: 8) {
            if hasChanges {
                // The last size stays, dimmed, until the new one is known, so that the line does not move.
                Text(PictureEdit.sizeText(PictureGeometry(picture.size, edit).out, bytes: made))
                    .foregroundStyle(Palette.text)
                    .opacity(isMeasuring ? 0.5 : 1)
                Text("was \(now)").foregroundStyle(Palette.muted)
            } else {
                Text(now).foregroundStyle(Palette.muted)
            }
        }
        .font(.footnote)
        .monospacedDigit()
        .lineLimit(1)
        .minimumScaleFactor(0.7)
        .padding(.horizontal, 20)
        .accessibilityElement(children: .combine)
    }

    /// Makes the file without saving it, once the person has stopped changing the edit.
    private func measure() async {
        guard let original, let picture, hasChanges else {
            made = nil
            isMeasuring = false
            return
        }
        isMeasuring = true
        try? await Task.sleep(for: .milliseconds(300))
        _ = await measuring?.value
        guard !Task.isCancelled else { return }
        let wire = edit.wire(picture.size)
        let next = Task { try? await SiteClient.measureMediaEdit(original, wire).size }
        measuring = next
        let size = await next.value
        guard !Task.isCancelled else { return }
        made = size
        isMeasuring = false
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
            #if os(macOS)
                PageButtons { undoButton }
            #endif
        }
        .padding(.horizontal, 16)
    }

    private var undoButton: some View {
        Button {
            edit = PictureEdit(format: format)
            fills = [:]
        } label: {
            Label("Undo all changes", systemImage: "arrow.counterclockwise")
        }
        .help("Undo all changes")
        .disabled(!hasChanges || isSaving)
    }

    // MARK: The controls

    @ViewBuilder
    private func controls(_ picture: EditablePicture, wraps: Bool = false) -> some View {
        VStack(spacing: wraps ? 24 : 14) {
            switch tool {
            case .crop: cropControls(picture.size)
            case .size: sizeControls(picture.size)
            case .frame: frameControls
            case .fill: PictureFillControls(edit: $edit, fills: $fills) { colour = PictureFill.ColourPlace(index: $0) }
            case .format: formatControls
            }
        }
        .frame(maxWidth: 620)
        .frame(maxWidth: .infinity)
        .environment(\.wrapsChoices, wraps)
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
            EditRow(title: "Width", value: g.sized.text) {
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

    private func choices<Value: Hashable>(
        _ values: [Value], chosen: Value, title: @escaping (Value) -> String, choose: @escaping (Value) -> Void
    ) -> some View {
        EditChoices {
            ForEach(values, id: \.self) { value in
                if value == chosen {
                    Button { choose(value) } label: { Text(title(value)).onFill() }.prominentPillStyle().accessibilityAddTraits(.isSelected)
                } else {
                    Button(title(value)) { choose(value) }.pillStyle()
                }
            }
        }
    }

    private func percent(_ title: String, _ value: Binding<Int>, least: Int = 0, most: Int) -> some View {
        EditRow(title: title, value: "\(value.wrappedValue)%") {
            Slider(
                value: Binding(get: { Double(value.wrappedValue) }, set: { value.wrappedValue = Int($0.rounded()) }),
                in: Double(least)...Double(most)
            ) { Text(title) }
            .accessibilityValue("\(value.wrappedValue)%")
        }
    }

    // MARK: Loading and saving

    private func load() async {
        guard picture == nil else { return }
        do {
            let data: Data
            if let (media, file) = saved { data = try await media.original(file) } else { data = new?.file.data ?? Data() }
            picture = try await Task.detached { try EditablePicture.read(data) }.value
            original = data
        } catch is CancellationError {
        } catch {
            problem = AppModel.describe(error)
        }
    }

    /// Makes the edited picture and hands it over. One that was not changed is added as it is.
    private func add(_ file: PickedFile, with add: @escaping (Data, String) -> Void) {
        guard let picture, !isSaving else { return }
        guard hasChanges else {
            dismiss()
            return add(file.data, file.name)
        }
        isSaving = true
        problem = nil
        let wire = edit.wire(picture.size)
        Task {
            defer { isSaving = false }
            do {
                let made = try await SiteClient.applyMediaEdit(file.data, wire)
                dismiss()
                add(made.data, PickedFile.name(file.name, ending: made.ending))
            } catch {
                problem = AppModel.describe(error)
            }
        }
    }

    private func save(_ how: SiteClient.MediaEditSave) {
        guard let picture, let (media, file) = saved, !isSaving else { return }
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

extension EnvironmentValues {
    /// The choices go on in a new row where they do not fit, and are not scrolled: in the open Duo's pane.
    @Entry var wrapsChoices = false
}

/// A slider between its name and its value. In the open Duo's pane, which is narrow and has height, it is under them.
struct EditRow<Slider: View>: View {
    let title: String
    let value: String
    /// Rows under each other start and end their sliders at the same place.
    var isAligned = true
    @ViewBuilder let slider: Slider
    @Environment(\.wrapsChoices) private var wraps
    @ScaledMetric(relativeTo: .subheadline) private var names: CGFloat = 108
    @ScaledMetric(relativeTo: .subheadline) private var values: CGFloat = 40

    private var name: some View { Text(title).foregroundStyle(Palette.text).accessibilityHidden(true) }
    private var amount: some View {
        Text(value).monospacedDigit().foregroundStyle(Palette.muted).accessibilityHidden(true)
    }

    var body: some View {
        Group {
            if wraps {
                VStack(spacing: 6) {
                    HStack { name; Spacer(); amount }
                    slider.labelsHidden()
                }
            } else {
                HStack(spacing: 12) {
                    name.frame(minWidth: isAligned ? names : nil, alignment: .leading)
                    slider.labelsHidden()
                    amount.frame(minWidth: values, alignment: .trailing)
                }
            }
        }
        .font(.subheadline)
        .padding(.horizontal, 20)
    }
}

/// The choices of a control, in a row that scrolls or in several.
struct EditChoices<Content: View>: View {
    @ViewBuilder let content: Content
    @Environment(\.wrapsChoices) private var wraps

    var body: some View {
        if wraps {
            WrappingLayout(spacing: 10) { content }
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.horizontal, 20)
        } else {
            ScrollView(.horizontal) {
                HStack(spacing: 8) { content }
                    .padding(.horizontal, 20)
                    .padding(.vertical, 3)
            }
            .scrollIndicators(.hidden)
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
