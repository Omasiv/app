import OmasivKit
import SwiftUI
import UniformTypeIdentifiers

/// Chooses a picture for a post, for its text or a field (ADR 0227), or a file to link to (ADR 0243): one from the site's
/// media, or a new one, which goes in the post's draft. It is the Media page's grid, with the pictures or the files only.
struct PicturePicker: View {
    enum Kind {
        case pictures, files

        var one: String { self == .pictures ? "picture" : "file" }
        var types: [UTType] { self == .pictures ? [.image] : MediaShelf.attachmentTypes }
        var symbol: String { self == .pictures ? "photo.on.rectangle" : "doc" }
    }

    let pictures: PostMedia
    let kind: Kind
    let onPick: (PictureChoice) -> Void

    @State private var place: MediaShelf.Place
    @State private var words = ""
    @State private var source: PictureSource?
    /// A new picture, until the person says whether to edit it first.
    @State private var picked: PickedFile?
    /// The name of the file being added.
    @State private var adding: String?
    @State private var problem: String?
    @FocusState private var isSearching: Bool
    @Environment(\.dismiss) private var dismiss

    private var shelf: MediaShelf? { kind == .pictures ? pictures.shelf : pictures.files }

    /// - Parameter target: the media folder it opens in, where a new file goes; empty for the first level.
    init(pictures: PostMedia, kind: Kind = .pictures, target: String, onPick: @escaping (PictureChoice) -> Void) {
        self.pictures = pictures
        self.kind = kind
        self.onPick = onPick
        _place = State(initialValue: MediaShelf.Place(target: target))
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 16) {
                HStack(spacing: 12) {
                    PanelSearchField(prompt: "Search \(kind.one)s", text: $words, isFocused: $isSearching)
                    addButton
                        .fixedSize()
                        .pillStyle()
                        .help("Add a new \(kind.one)")
                        .disabled(shelf?.destination(place) == nil)
                }
                if let adding {
                    HStack(spacing: 10) {
                        ProgressView().controlSize(.small)
                        Text("Adding \(adding)…").foregroundStyle(Palette.muted)
                    }
                }
                if let problem = problem ?? pictures.media.loadProblem { StatusNote(text: problem, isProblem: true) }
                ForEach(pictures.media.notes, id: \.self) { StatusNote(text: $0) }
                if let shelf {
                    items(shelf)
                } else if pictures.media.loadProblem == nil {
                    ProgressView().frame(maxWidth: .infinity, minHeight: 200)
                }
            }
            .padding(20)
            .frame(maxWidth: .infinity, alignment: .leading)
        }
        .disabled(adding != nil)
        .background(Palette.page.ignoresSafeArea())
        #if os(macOS)
            .frame(height: 520)
        #endif
        .formSheet(title: "Choose a \(kind.one)", state: FormSheetState(isSaving: adding != nil))
        .filePicker(source: $source, types: kind.types) { data, name in
            Task {
                // The camera and the photo picker are still closing: a question asked meanwhile is not shown, and this
                // sheet can't close under them.
                #if os(iOS)
                    try? await Task.sleep(for: .milliseconds(600))
                #endif
                let new = await Task.detached { PickedFile(data: data, name: name) }.value
                // Only a picture that can be edited is worth a question: nothing is published before the post is.
                if new.format != nil { picked = new } else { await add(new.data, name: new.name) }
            }
        }
        .asksBeforeAdding($picked) { "Add \($0.name) to the post?" } message: {
            "It goes in the post's draft, and is on the site once the post is published."
        } add: { data, name in
            await add(data, name: name)
        }
        .task {
            await pictures.load()
            if let shelf { place = shelf.nearest(place) }
        }
    }

    /// Files have one source, so their + asks for one at once.
    @ViewBuilder
    private var addButton: some View {
        let label = Label("Add a new \(kind.one)", systemImage: "plus").labelStyle(.iconOnly)
        if kind == .pictures {
            PictureSourceMenu(source: $source) { label }.menuIndicator(.hidden)
        } else {
            Button { source = .file } label: { label }
        }
    }

    @ViewBuilder
    private func items(_ shelf: MediaShelf) -> some View {
        let isSearch = !words.trimmed.isEmpty
        let crumbs = isSearch ? [] : shelf.crumbs(place)
        let folders = isSearch ? [] : shelf.folders(in: place)
        let files = isSearch ? shelf.search(words) : shelf.files(in: place)
        if !crumbs.isEmpty { MediaTrail(crumbs: crumbs, place: $place) }
        if folders.isEmpty && files.isEmpty {
            ContentUnavailableView(
                isSearch ? "No \(kind.one) has that name" : "No \(kind.one)s here", systemImage: kind.symbol,
                description: Text(
                    shelf.targets.isEmpty
                        ? "This site has no media folder. Set one up in Settings › Media."
                        : isSearch ? "Try another word." : "Add one with +.")
            )
            .frame(maxWidth: .infinity)
        } else {
            LazyVGrid(columns: SiteMediaGrid.columns, spacing: 16) {
                ForEach(folders) { folder in MediaFolderTile(folder: folder) { place = folder.place } }
                ForEach(files, id: \.id) { file in tile(file, in: shelf) }
            }
        }
    }

    private func tile(_ file: MediaAsset, in shelf: MediaShelf) -> some View {
        let bar = shelf.bar(file, draft: pictures.draftName)
        return Button {
            let alt = file.alt.isEmpty ? PostPictures.alt(fromName: MediaShelf.name(file)) : file.alt
            onPick(PictureChoice(url: file.url, alt: alt))
            dismiss()
        } label: {
            MediaTile(name: MediaShelf.name(file), detail: bar?.title ?? "") {
                MediaFileThumb(media: pictures.media, file: file)
            }
            .opacity(bar == nil ? 1 : 0.4)
        }
        .buttonStyle(.plain)
        .disabled(bar != nil)
        .accessibilityElement(children: .combine)
        .accessibilityHint(bar == nil ? "Uses this \(kind.one)" : "")
    }

    private func add(_ data: Data, name: String) async {
        guard let (target, folder) = shelf?.destination(place) else { return }
        problem = nil
        adding = name
        defer { adding = nil }
        do {
            let choice = try await pictures.add(data, name: name, target: target.name, folder: folder)
            onPick(choice)
            dismiss()
            // The field that shows it finds it in the site's media.
            Task { await pictures.load() }
        } catch {
            problem = AppModel.describe(error)
        }
    }
}
