import OmasivKit
import SwiftUI

/// Replacing a picture of the site, and converting it to another format (ADR 0229).
enum PictureChange {
    enum Format: String, CaseIterable, Identifiable {
        case webp = "WebP"
        case avif = "AVIF"
        case jpeg = "JPEG"
        case png = "PNG"

        var id: Self { self }
        var ending: String { self == .jpeg ? ".jpg" : "." + rawValue.lowercased() }
    }

    /// The formats a picture can be converted to. None for an SVG or a GIF: it would lose its shapes or its movement.
    static func formats(for file: MediaAsset) -> [Format] {
        let own = MediaShelf.format(file).lowercased()
        guard canReplace(file), Format.allCases.contains(where: { $0.rawValue.lowercased() == own }) else { return [] }
        return Format.allCases.filter { $0.rawValue.lowercased() != own }
    }

    /// Only a published picture in the repository: an object in a bucket is never written over.
    static func canReplace(_ file: MediaAsset) -> Bool {
        MediaShelf.isImage(file) && file.source == "repo" && file.onBranch
    }

    /// The format of a picture that can be edited, or nil. An SVG or a GIF can't be, nor one that is only in a draft.
    static func editFormat(of file: MediaAsset) -> Format? {
        guard MediaShelf.isImage(file), file.onBranch else { return nil }
        return Format.allCases.first { $0.rawValue.uppercased() == MediaShelf.format(file) }
    }

    /// The posts that would get a draft, and those that have one already.
    static func users(_ file: MediaAsset) -> (fresh: Int, drafted: Int) {
        (
            Set(file.usage.filter { $0.draft.isEmpty }.map(\.path)).count,
            Set(file.usage.filter { !$0.draft.isEmpty }.map(\.path)).count
        )
    }

    /// What each way to save an edited picture does, before one is chosen (ADR 0235).
    static func saveMessage(_ file: MediaAsset, format: Format, isIncomplete: Bool) -> String {
        var lines = ["A copy keeps the original, and no post changes."]
        guard canReplace(file) else { return lines[0] }
        let (fresh, drafted) = users(file)
        if fresh > 0 { lines.append("Updating posts makes a copy too, and \(posts(fresh, "gets", "get")) a draft that uses it.") }
        if drafted > 0 {
            lines.append(
                "\(posts(drafted, "already has", "already have")) a draft and \(drafted == 1 ? "keeps" : "keep") the original.")
        }
        if isIncomplete { lines.append("Some posts couldn't be read.") }
        lines.append(
            editFormat(of: file) == format
                ? "Replacing changes the published site at once, in every post."
                : "To replace the original, keep its format, \(MediaShelf.format(file)).")
        return lines.joined(separator: "\n")
    }

    /// Why a picture of format `new` can't take a file's place; nil when it can. The app writes no SVG and no GIF, and
    /// reads no SVG.
    static func refusal(of new: String, for file: MediaAsset) -> String? {
        let own = MediaShelf.format(file)
        guard own != new else { return nil }
        if ["SVG", "GIF"].contains(own) { return "\(MediaShelf.name(file)) can only be replaced by another \(own) file." }
        return new == "SVG" ? "An SVG file can't be made into a \(own) picture." : nil
    }

    static func replaceMessage(_ file: MediaAsset, new: String) -> String {
        let own = MediaShelf.format(file)
        let change = own == new ? "" : "The new picture is made into a \(own) file first. "
        return change + "It takes the old one's place on the published site at once, in every post. "
            + "The old one stays in the site's history."
    }

    /// What converting does to the posts that use the picture, before it is done.
    static func convertMessage(_ file: MediaAsset, isIncomplete: Bool) -> [String] {
        let drafted = Set(file.usage.filter { !$0.draft.isEmpty }.map(\.path)).count
        let fresh = Set(file.usage.filter { $0.draft.isEmpty }.map(\.path)).count
        var lines: [String] = []
        if fresh > 0 { lines.append("\(posts(fresh, "gets", "get")) a draft that uses the new file.") }
        if drafted > 0 {
            lines.append(
                "\(posts(drafted, "already has", "already have")) a draft and \(drafted == 1 ? "keeps" : "keep") the old file.")
        }
        if fresh == 0, drafted == 0 { lines.append("No post uses it.") }
        if isIncomplete { lines.append("Some posts couldn't be read.") }
        lines.append("The new file is on the published site at once. The old one stays.")
        return lines
    }

    /// What converting did.
    static func convertedMessage(_ result: MediaConvertResult) -> [String] {
        let name = (result.ref.path as NSString).lastPathComponent
        var lines = ["\(name) is on the published site."]
        if !result.entries.isEmpty {
            lines.append(
                "\(posts(result.entries.count, "has", "have")) a draft that uses it. Publish \(result.entries.count == 1 ? "it" : "them") to finish.")
        }
        if !result.skipped.isEmpty {
            lines.append(
                "Still on the old file, because they already had a draft: "
                    + result.skipped.map(MediaShelf.postName).joined(separator: ", ") + ".")
        }
        return lines
    }

    /// What saving an edited picture as a new file did.
    static func savedMessage(_ result: MediaConvertResult) -> String {
        guard result.entries.isEmpty, result.skipped.isEmpty else {
            return convertedMessage(result).joined(separator: "\n")
        }
        let name = ((result.ref.path.isEmpty ? result.ref.key : result.ref.path) as NSString).lastPathComponent
        return "The copy is \(name). It is on the published site, and no post uses it yet."
    }

    private static func posts(_ count: Int, _ one: String, _ many: String) -> String {
        count == 1 ? "1 post \(one)" : "\(count) posts \(many)"
    }
}

/// A picture chosen to replace another, until the person confirms.
struct PictureReplacement: Identifiable {
    let id = UUID()
    let data: Data
    /// "JPEG", as `MediaShelf.format` names one; empty when it is not a picture the system knows.
    let format: String

    init(data: Data) {
        self.data = NotePictures.kind(data) == "AVIF" ? data : NotePictures.prepared(data) ?? data
        format = NotePictures.kind(self.data)
    }
}

/// The old picture beside the new one, and Replace.
struct ReplacePictureSheet: View {
    let media: SiteMedia
    let file: MediaAsset
    let new: PictureReplacement

    @State private var old: CGImage?
    @State private var image: CGImage?
    @State private var isReplacing = false
    @State private var problem: String?
    @Environment(\.dismiss) private var dismiss

    private var refusal: String? { PictureChange.refusal(of: new.format, for: file) }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 18) {
                HStack(alignment: .top, spacing: 16) {
                    side("Now", old, size: file.sizeKnown ? file.size : nil, format: MediaShelf.format(file))
                    side("New", image, size: Int64(new.data.count), format: new.format)
                }
                if let refusal {
                    StatusNote(text: refusal, isProblem: true)
                } else {
                    Text(PictureChange.replaceMessage(file, new: new.format)).foregroundStyle(Palette.muted)
                }
                if let problem { StatusNote(text: problem, isProblem: true) }
            }
            .padding(20)
            .frame(maxWidth: .infinity, alignment: .leading)
        }
        .background(Palette.page.ignoresSafeArea())
        #if os(macOS)
            .frame(height: 400)
        #endif
        .formSheet(
            title: "Replace \(MediaShelf.name(file))", state: FormSheetState(isSaving: isReplacing),
            action: FormSheetAction(title: "Replace", isEnabled: refusal == nil, isRunning: isReplacing) {
                Task { await replace() }
            })
        .task {
            let data = new.data
            image = await Task.detached { NotePictures.image(data) }.value
            if MediaShelf.canDraw(file) { old = try? await media.pictures.picture(media.pictureURL(file)).image }
        }
    }

    private func side(_ title: String, _ image: CGImage?, size: Int64?, format: String) -> some View {
        VStack(alignment: .leading, spacing: 6) {
            Text(title).font(.headline).foregroundStyle(Palette.text)
            RoundedRectangle(cornerRadius: 10)
                .fill(Palette.sunk)
                .aspectRatio(1, contentMode: .fit)
                .overlay {
                    if let image {
                        Image(decorative: image, scale: 1).resizable().scaledToFit().padding(6)
                    } else {
                        Image(systemName: "photo").font(.largeTitle).foregroundStyle(Palette.muted)
                    }
                }
            Text([format, size?.formatted(.byteCount(style: .file)) ?? ""].filter { !$0.isEmpty }.joined(separator: " · "))
                .font(.footnote).foregroundStyle(Palette.muted)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .accessibilityElement(children: .combine)
    }

    private func replace() async {
        guard !isReplacing else { return }
        isReplacing = true
        defer { isReplacing = false }
        do {
            try await media.replace(file, with: new.data)
            dismiss()
        } catch {
            problem = AppModel.describe(error)
        }
    }
}

/// The format to convert a picture to, what that does to the posts, and then what it did.
struct ConvertPictureSheet: View {
    let media: SiteMedia
    let file: MediaAsset

    @State private var format: PictureChange.Format
    @State private var isConverting = false
    @State private var result: MediaConvertResult?
    @State private var problem: String?

    init(media: SiteMedia, file: MediaAsset) {
        self.media = media
        self.file = file
        _format = State(initialValue: PictureChange.formats(for: file).first ?? .webp)
    }

    var body: some View {
        Form {
            Group {
                if let result {
                    Section { lines(PictureChange.convertedMessage(result)) }
                } else {
                    Section {
                        Picker("Format", selection: $format) {
                            ForEach(PictureChange.formats(for: file)) { Text($0.rawValue).tag($0) }
                        }
                        .disabled(isConverting)
                    }
                    Section { lines(PictureChange.convertMessage(file, isIncomplete: media.isUsageIncomplete)) }
                }
                if let problem { Section { StatusNote(text: problem, isProblem: true) } }
            }
            .listRowBackground(Palette.sunk)
        }
        .settingsForm()
        #if os(macOS)
            .frame(height: 300)
        #endif
        .formSheet(
            title: "Convert \(MediaShelf.name(file))", state: FormSheetState(isSaving: isConverting),
            closeTitle: result == nil ? "Cancel" : "Done",
            action: result == nil
                ? FormSheetAction(title: "Convert", isRunning: isConverting) { Task { await convert() } } : nil)
    }

    private func lines(_ lines: [String]) -> some View {
        ForEach(lines, id: \.self) { Text($0).foregroundStyle(Palette.text) }
    }

    private func convert() async {
        guard !isConverting else { return }
        isConverting = true
        problem = nil
        defer { isConverting = false }
        do {
            result = try await media.convert(file, to: format)
        } catch {
            problem = AppModel.describe(error)
        }
    }
}
