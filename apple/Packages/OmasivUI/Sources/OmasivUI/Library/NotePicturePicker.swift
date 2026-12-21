import PhotosUI
import SwiftUI
import UniformTypeIdentifiers

extension View {
    /// Asks for a picture for a note: from Photos on the iPhone and the iPad, and from a file on the Mac (ADR 0166). The
    /// bytes are given as they are.
    func notePicturePicker(isPresented: Binding<Bool>, picked: @escaping (Data) -> Void) -> some View {
        modifier(NotePicturePicker(isPresented: isPresented, picked: picked))
    }
}

private struct NotePicturePicker: ViewModifier {
    @Binding var isPresented: Bool
    let picked: (Data) -> Void
    @State private var item: PhotosPickerItem?

    func body(content: Content) -> some View {
        #if os(iOS)
            content
                .photosPicker(isPresented: $isPresented, selection: $item, matching: .images)
                .onChange(of: item) { _, new in
                    guard let new else { return }
                    item = nil
                    Task { if let data = try? await new.loadTransferable(type: Data.self) { picked(data) } }
                }
        #else
            content
                .fileImporter(isPresented: $isPresented, allowedContentTypes: [.image]) { result in
                    guard case .success(let url) = result else { return }
                    let opened = url.startAccessingSecurityScopedResource()
                    defer { if opened { url.stopAccessingSecurityScopedResource() } }
                    if let data = try? Data(contentsOf: url) { picked(data) }
                }
        #endif
    }
}
