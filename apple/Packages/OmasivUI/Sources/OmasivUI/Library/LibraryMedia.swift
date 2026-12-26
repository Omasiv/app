import OmasivKit
import SwiftUI

/// The Library's pictures (ADR 0167): what notes link to, kept in `notes/pictures`.
extension AppModel {
    func readLibraryPictures() async {
        do {
            libraryPictures = try await noteKeeper.libraryPictures()
        } catch {
            if libraryPictures == nil { libraryPictures = [] }
            repositoryProblems[.library] = (error as? OmasivError)?.message ?? error.localizedDescription
        }
    }

    /// Keeps a picture in the Library and gives its link, or nil when the file is not a picture.
    func addLibraryPicture(_ data: Data) async throws -> String? {
        guard let prepared = await Task.detached(operation: { NotePictures.prepared(data) }).value else {
            throw OmasivError(code: "invalid", message: "That file is not a picture.")
        }
        let link = try await noteKeeper.addPicture(prepared)
        await readLibraryPictures()
        return link
    }

    /// Deletes pictures in one commit. With `unlink`, the notes that use them lose their lines too (ADR 0171).
    func deleteLibraryPictures(_ links: [String], unlink: Bool) async throws {
        try await noteKeeper.deletePictures(links, unlink: unlink)
        await readLibraryPictures()
    }

    /// The address a picture has in a note, which the picture store reads from the Library.
    static func pictureURL(_ link: String) -> URL {
        LibraryPlace.root.appendingPathComponent("notes").appendingPathComponent(link)
    }
}

/// A picture as a square in the grid. One that no note links to is marked.
struct PictureThumb: View {
    let store: CopyPictures
    let url: URL
    var isUnused = false
    /// The first page of a PDF: its top shows, and not its middle.
    var isPage = false
    @State private var image: CGImage?
    @State private var failed = false

    init(store: CopyPictures, url: URL, isUnused: Bool = false, isPage: Bool = false) {
        self.store = store
        self.url = url
        self.isUnused = isUnused
        self.isPage = isPage
    }

    /// A picture of the Library's.
    init(store: CopyPictures, link: String, isUnused: Bool = false) {
        self.init(store: store, url: AppModel.pictureURL(link), isUnused: isUnused)
    }

    var body: some View {
        RoundedRectangle(cornerRadius: 10)
            .fill(Palette.sunk)
            .aspectRatio(1, contentMode: .fit)
            .overlay(alignment: isPage && image != nil ? .top : .center) {
                if let image {
                    Image(decorative: image, scale: 1).resizable().scaledToFill()
                } else if failed {
                    Image(systemName: isPage ? "doc" : "photo").foregroundStyle(Palette.muted)
                } else {
                    ProgressView().controlSize(.small)
                }
            }
            .clipShape(RoundedRectangle(cornerRadius: 10))
            .unusedMark(isUnused)
            .task(id: url) {
                do {
                    image = try await store.thumbnail(url)
                } catch {
                    failed = true
                }
            }
    }
}

extension View {
    /// Marks a file in a grid that nothing uses.
    func unusedMark(_ isUnused: Bool) -> some View {
        overlay(alignment: .bottomLeading) {
            if isUnused {
                Text("Unused")
                    .font(.caption2.weight(.semibold))
                    .padding(.horizontal, 6)
                    .padding(.vertical, 2)
                    .background(.black.opacity(0.6), in: Capsule())
                    .foregroundStyle(.white)
                    .padding(6)
            }
        }
    }
}

/// One picture: shown large, with the notes that link to it, and Delete.
struct LibraryPictureView: View {
    let model: AppModel
    let link: String
    let onOpen: (LibraryPlace) -> Void
    let onClose: () -> Void
    @State private var deleting: PicturesToDelete?
    @State private var problem: String?

    private var picture: LibraryPicture? { model.libraryPictures?.first { $0.link == link } }

    static func describe(_ picture: LibraryPicture) -> String {
        picture.usedBy.isEmpty
            ? "Picture, not in any note" : "Picture, in \(picture.usedBy.map(\.title).joined(separator: ", "))"
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 18) {
                CopyPictureView(
                    picture: CopyPicture(url: AppModel.pictureURL(link), name: "", link: nil), store: model.notePictures)
                if let picture {
                    if let added = Self.date(picture.added) {
                        Text("Added \(added.formatted(date: .abbreviated, time: .shortened))")
                            .font(.subheadline).foregroundStyle(Palette.muted)
                    }
                    uses(picture)
                }
                if let problem { Text(problem).foregroundStyle(Palette.red) }
            }
            .padding(20)
            .frame(maxWidth: 720, alignment: .leading)
            .frame(maxWidth: .infinity)
        }
        .toolbar {
            ToolbarItem(placement: .primaryAction) {
                Button("Delete", systemImage: "trash", role: .destructive) {
                    deleting = PicturesToDelete([link], in: model.libraryPictures)
                }
                .disabled(picture == nil)
            }
        }
        .confirmsDeletingPictures($deleting, model: model) { _ in onClose() } onFailed: { problem = $0 }
    }

    @ViewBuilder
    private func uses(_ picture: LibraryPicture) -> some View {
        VStack(alignment: .leading, spacing: 8) {
            Text(picture.usedBy.isEmpty ? "Not in any note" : "In")
                .font(.headline).foregroundStyle(Palette.text)
            ForEach(Array(picture.usedBy.enumerated()), id: \.offset) { _, use in
                Button {
                    onOpen(.note(use.id.isEmpty ? NoteSession.scratchpad : use.id))
                } label: {
                    Label(use.title, systemImage: use.id.isEmpty ? "scribble" : "note.text")
                }
                .pillStyle()
            }
        }
    }

    private static func date(_ text: String) -> Date? { try? Date(text, strategy: .iso8601) }
}

/// Chooses a picture for a note: one already in the Library, or a new one from a file or Photos (ADR 0167).
struct LibraryPictureChooser: View {
    let model: AppModel
    let onChoose: (String) -> Void
    /// A new picture's bytes, which the note adds and puts in.
    let onAdd: (Data) async -> Void
    @State private var source: PictureSource?
    @State private var isAdding = false
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            HStack {
                PictureSourceMenu(source: $source) {
                    Label("New picture", systemImage: "plus")
                }
                .menuIndicator(.hidden)
                .fixedSize()
                .pillStyle()
                .disabled(isAdding)
                if isAdding { ProgressView().controlSize(.small) }
            }
            .padding(.horizontal, 20)
            .padding(.top, 12)
            pictures
        }
        #if os(macOS)
            .frame(height: 420)
        #endif
        .background(Palette.page.ignoresSafeArea())
        .formSheet(title: "Add a picture", state: FormSheetState(isSaving: isAdding))
        .notePicturePicker(source: $source) { data in
            isAdding = true
            Task {
                await onAdd(data)
                dismiss()
            }
        }
        .task { await model.readLibraryPictures() }
    }

    @ViewBuilder
    private var pictures: some View {
        Group {
            if let all = model.libraryPictures, !all.isEmpty {
                ScrollView {
                    LazyVGrid(columns: [GridItem(.adaptive(minimum: 104, maximum: 160), spacing: 10)], spacing: 10) {
                        ForEach(all, id: \.link) { picture in
                            Button {
                                onChoose(picture.link)
                                dismiss()
                            } label: {
                                PictureThumb(store: model.notePictures, link: picture.link)
                            }
                            .buttonStyle(.plain)
                            .focusEffectDisabled()
                            .accessibilityLabel(LibraryPictureView.describe(picture))
                        }
                    }
                    .padding(20)
                }
            } else if model.libraryPictures == nil {
                ProgressView().frame(maxWidth: .infinity, maxHeight: .infinity)
            } else {
                ContentUnavailableView(
                    "No pictures yet", systemImage: LibrarySection.media.symbol,
                    description: Text("A new picture is kept in the Library, for this note and others."))
            }
        }
        .frame(maxHeight: .infinity)
    }
}

/// Pictures about to be deleted, and how many of them notes use (ADR 0171).
struct PicturesToDelete: Equatable {
    let links: [String]
    let usedCount: Int

    init(_ links: [String], in pictures: [LibraryPicture]?) {
        self.links = links
        let used = Set((pictures ?? []).filter { !$0.usedBy.isEmpty }.map(\.link))
        usedCount = links.filter(used.contains).count
    }

    var title: String {
        switch (links.count, usedCount) {
        case (1, 0): "Delete this picture?"
        case (1, _): "Delete a picture that notes use?"
        case (let n, 0): "Delete \(n) pictures?"
        case (let n, let used): "Delete \(n) pictures? Notes use \(used) of them."
        }
    }

    var message: String {
        let kept = links.count == 1 ? "It stays" : "They stay"
        return usedCount == 0
            ? "\(kept) in the Library's history."
            : "Their lines are taken out of the notes that use them. \(kept) in the Library's history."
    }
}

extension View {
    /// Asks before pictures are deleted, then deletes them in one commit, taking them out of the notes that use them.
    func confirmsDeletingPictures(
        _ pictures: Binding<PicturesToDelete?>, model: AppModel, onDeleted: @escaping ([String]) -> Void,
        onFailed: @escaping (String) -> Void
    ) -> some View {
        confirmationDialog(
            pictures.wrappedValue?.title ?? "",
            isPresented: Binding(get: { pictures.wrappedValue != nil }, set: { if !$0 { pictures.wrappedValue = nil } }),
            titleVisibility: .visible, presenting: pictures.wrappedValue
        ) { found in
            Button("Delete", role: .destructive) {
                Task {
                    do {
                        try await model.deleteLibraryPictures(found.links, unlink: found.usedCount > 0)
                        onDeleted(found.links)
                    } catch {
                        onFailed((error as? OmasivError)?.message ?? error.localizedDescription)
                    }
                }
            }
            Button("Cancel", role: .cancel) {}
        } message: { found in
            Text(found.message)
        }
    }
}

/// Several picked pictures, shown as a stack as Finder does, with what deleting them would do (ADR 0171).
struct PictureStack: View {
    let model: AppModel
    let links: [String]
    let onDelete: () -> Void

    private var usedCount: Int { PicturesToDelete(links, in: model.libraryPictures).usedCount }

    var body: some View {
        VStack(spacing: 20) {
            ZStack {
                ForEach(Array(links.prefix(3).enumerated().reversed()), id: \.element) { index, link in
                    PictureThumb(store: model.notePictures, link: link)
                        .frame(width: 180)
                        .shadow(color: .black.opacity(0.25), radius: 6, y: 2)
                        .rotationEffect(.degrees(Double(index) * 6 - 6))
                        .offset(x: CGFloat(index) * 10 - 10)
                }
            }
            .frame(height: 220)
            .accessibilityHidden(true)
            VStack(spacing: 4) {
                Text("\(links.count) Pictures").font(.title3.weight(.semibold)).foregroundStyle(Palette.text)
                Text(usedCount == 0 ? "Not in any note" : "Notes use \(usedCount) of them")
                    .font(.subheadline).foregroundStyle(Palette.muted)
            }
            Button("Delete \(links.count) Pictures", systemImage: "trash", role: .destructive, action: onDelete)
                .pillStyle()
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .accessibilityElement(children: .contain)
    }
}
