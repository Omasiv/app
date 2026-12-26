import OmasivKit
import SwiftUI

/// A file chosen to be added to a site, until the person confirms (ADR 0243).
struct PickedFile: Identifiable {
    let id = UUID()
    let data: Data
    let name: String
    /// The format of a picture that can be edited first; nil for any other file.
    let format: PictureChange.Format?

    /// Reads the bytes, and makes a photo in HEIC a JPEG, so call it off the main thread.
    init(data: Data, name: String) {
        self.name = name
        guard !MediaShelf.isAttachment(name) else {
            (self.data, format) = (data, nil)
            return
        }
        self.data = NotePictures.forSite(data)
        let kind = NotePictures.kind(self.data)
        format = PictureChange.Format.allCases.first { $0.rawValue.uppercased() == kind }
    }

    /// The name with the ending of the format it was saved in.
    static func name(_ name: String, ending: String) -> String {
        let bare = (name as NSString).deletingPathExtension
        return (bare.isEmpty ? "picture" : bare) + ending
    }
}

extension View {
    /// Asks whether to add the file that was picked: as it is, or edited first when it is a picture.
    func asksBeforeAdding(
        _ picked: Binding<PickedFile?>, title: @escaping (PickedFile) -> String, message: @escaping () -> String,
        add: @escaping (_ data: Data, _ name: String) async -> Void
    ) -> some View {
        modifier(AsksBeforeAdding(picked: picked, title: title, message: message, add: add))
    }
}

private struct AsksBeforeAdding: ViewModifier {
    @Binding var picked: PickedFile?
    let title: (PickedFile) -> String
    let message: () -> String
    let add: (Data, String) async -> Void
    @State private var editing: PickedFile?

    func body(content: Content) -> some View {
        content
            // Not a confirmation dialog: with no button to point to, that floats over the grid.
            .alert(
                picked.map(title) ?? "", isPresented: Binding(get: { picked != nil }, set: { if !$0 { picked = nil } }),
                presenting: picked
            ) { file in
                Button("Add") { Task { await add(file.data, file.name) } }
                if file.format != nil { Button("Edit First…") { editing = file } }
                Button("Cancel", role: .cancel) {}
            } message: { _ in
                Text(message())
            }
            #if os(macOS)
                .sheet(item: $editing) { editor($0) }
            #else
                .fullScreenCover(item: $editing) { editor($0) }
            #endif
    }

    @ViewBuilder
    private func editor(_ file: PickedFile) -> some View {
        if let format = file.format {
            PictureEditor(new: file, format: format) { data, name in
                Task {
                    // The editor is still closing, and nothing can open or close under it.
                    #if os(iOS)
                        try? await Task.sleep(for: .milliseconds(600))
                    #endif
                    await add(data, name)
                }
            }
        }
    }
}
