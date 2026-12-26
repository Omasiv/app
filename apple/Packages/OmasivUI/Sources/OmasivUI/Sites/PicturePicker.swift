import OmasivKit
import SwiftUI

/// Chooses a picture for a post, for its text or a field (ADR 0227): one from the site's media, or a new one, which goes
/// in the post's draft. It is the Media page's grid, with the pictures only.
struct PicturePicker: View {
    let pictures: PostMedia
    let onPick: (PictureChoice) -> Void

    @State private var place: MediaShelf.Place
    @State private var words = ""
    @State private var source: PictureSource?
    /// The name of the picture being added.
    @State private var adding: String?
    @State private var problem: String?
    @FocusState private var isSearching: Bool
    @Environment(\.dismiss) private var dismiss

    /// - Parameter target: the media folder it opens in, where a new picture goes; empty for the first level.
    init(pictures: PostMedia, target: String, onPick: @escaping (PictureChoice) -> Void) {
        self.pictures = pictures
        self.onPick = onPick
        _place = State(initialValue: MediaShelf.Place(target: target))
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 16) {
                HStack(spacing: 12) {
                    PanelSearchField(prompt: "Search pictures", text: $words, isFocused: $isSearching)
                    PictureSourceMenu(source: $source) {
                        Label("Add a new picture", systemImage: "plus").labelStyle(.iconOnly)
                    }
                    .menuIndicator(.hidden)
                    .fixedSize()
                    .pillStyle()
                    .help("Add a new picture")
                    .disabled(pictures.shelf?.destination(place) == nil)
                }
                if let adding {
                    HStack(spacing: 10) {
                        ProgressView().controlSize(.small)
                        Text("Adding \(adding)…").foregroundStyle(Palette.muted)
                    }
                }
                if let problem = problem ?? pictures.media.loadProblem { StatusNote(text: problem, isProblem: true) }
                ForEach(pictures.media.notes, id: \.self) { StatusNote(text: $0) }
                if let shelf = pictures.shelf {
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
        .formSheet(title: "Choose a picture", state: FormSheetState(isSaving: adding != nil))
        .filePicker(source: $source, types: [.image]) { data, name in Task { await add(data, name: name) } }
        .task {
            await pictures.load()
            if let shelf = pictures.shelf { place = shelf.nearest(place) }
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
                isSearch ? "No picture has that name" : "No pictures here", systemImage: "photo.on.rectangle",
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
        .accessibilityHint(bar == nil ? "Uses this picture" : "")
    }

    private func add(_ data: Data, name: String) async {
        guard let (target, folder) = pictures.shelf?.destination(place) else { return }
        problem = nil
        adding = name
        defer { adding = nil }
        // The camera and the photo picker are still closing, and this sheet can't close under them.
        #if os(iOS)
            try? await Task.sleep(for: .milliseconds(600))
        #endif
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
