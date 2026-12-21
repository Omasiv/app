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

    func deleteLibraryPicture(_ link: String, force: Bool) async throws {
        try await noteKeeper.deletePicture(link, force: force)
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
    let link: String
    var isUnused = false
    @State private var image: CGImage?
    @State private var failed = false

    var body: some View {
        RoundedRectangle(cornerRadius: 10)
            .fill(Palette.sunk)
            .aspectRatio(1, contentMode: .fit)
            .overlay {
                if let image {
                    Image(decorative: image, scale: 1).resizable().scaledToFill()
                } else if failed {
                    Image(systemName: "photo").foregroundStyle(Palette.muted)
                } else {
                    ProgressView().controlSize(.small)
                }
            }
            .clipShape(RoundedRectangle(cornerRadius: 10))
            .overlay(alignment: .bottomLeading) {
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
            .task(id: link) {
                do {
                    image = try await store.thumbnail(AppModel.pictureURL(link))
                } catch {
                    failed = true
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
    @State private var isDeleting = false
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
                Button("Delete", systemImage: "trash", role: .destructive) { isDeleting = true }
                    .disabled(picture == nil)
            }
        }
        .confirmationDialog(
            isUsed ? "Delete a picture that notes use?" : "Delete this picture?", isPresented: $isDeleting,
            titleVisibility: .visible
        ) {
            Button("Delete", role: .destructive) { Task { await delete() } }
        } message: {
            Text(
                isUsed
                    ? "The notes that use it will show nothing in its place. The picture stays in the Library's history."
                    : "It stays in the Library's history.")
        }
    }

    private var isUsed: Bool { picture?.usedBy.isEmpty == false }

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

    private func delete() async {
        do {
            try await model.deleteLibraryPicture(link, force: isUsed)
            onClose()
        } catch {
            problem = (error as? OmasivError)?.message ?? error.localizedDescription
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
