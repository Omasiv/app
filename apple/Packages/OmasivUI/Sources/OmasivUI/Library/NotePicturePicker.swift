import PhotosUI
import SwiftUI
import UniformTypeIdentifiers

#if os(iOS)
    import UIKit
#endif

/// Where a new picture comes from (ADR 0167): the system's choices, as Apple's apps offer them.
enum PictureSource: Identifiable {
    case photos, camera, file
    var id: Self { self }

    /// The sources this device has. The camera only where there is one.
    @MainActor static var available: [PictureSource] {
        #if os(iOS)
            UIImagePickerController.isSourceTypeAvailable(.camera) ? [.photos, .camera, .file] : [.photos, .file]
        #else
            [.photos, .file]
        #endif
    }

    var title: String {
        switch self {
        case .photos: "Photo Library"
        case .camera: "Take Photo"
        case .file: "Choose File"
        }
    }

    var symbol: String {
        switch self {
        case .photos: "photo.on.rectangle"
        case .camera: "camera"
        case .file: "folder"
        }
    }
}

/// The menu of where a new picture comes from. Choosing sets the source, and `notePicturePicker` asks for it.
struct PictureSourceMenu<Label: View>: View {
    @Binding var source: PictureSource?
    @ViewBuilder let label: Label

    var body: some View {
        Menu {
            ForEach(PictureSource.available) { choice in
                Button(choice.title, systemImage: choice.symbol) { source = choice }
            }
        } label: {
            label
        }
    }
}

extension View {
    /// Asks for a picture from the chosen source, and gives its bytes as they are.
    func notePicturePicker(source: Binding<PictureSource?>, picked: @escaping (Data) -> Void) -> some View {
        filePicker(source: source, types: [.image]) { data, _ in picked(data) }
    }

    /// Asks for a file from the chosen source, and gives its bytes and its name. Photos does not say a photo's name.
    func filePicker(
        source: Binding<PictureSource?>, types: [UTType], picked: @escaping (_ data: Data, _ name: String) -> Void
    ) -> some View {
        modifier(NotePicturePicker(source: source, types: types, picked: picked))
    }
}

private struct NotePicturePicker: ViewModifier {
    @Binding var source: PictureSource?
    let types: [UTType]
    let picked: (Data, String) -> Void
    @State private var item: PhotosPickerItem?

    private func isShowing(_ shown: PictureSource) -> Binding<Bool> {
        Binding(get: { source == shown }, set: { if !$0, source == shown { source = nil } })
    }

    func body(content: Content) -> some View {
        content
            .photosPicker(isPresented: isShowing(.photos), selection: $item, matching: .images)
            .onChange(of: item) { _, new in
                guard let new else { return }
                item = nil
                Task { if let data = try? await new.loadTransferable(type: Data.self) { picked(data, "picture") } }
            }
            .fileImporter(isPresented: isShowing(.file), allowedContentTypes: types) { result in
                guard case .success(let url) = result else { return }
                let opened = url.startAccessingSecurityScopedResource()
                defer { if opened { url.stopAccessingSecurityScopedResource() } }
                if let data = try? Data(contentsOf: url) { picked(data, url.lastPathComponent) }
            }
            #if os(iOS)
                .fullScreenCover(isPresented: isShowing(.camera)) {
                    CameraPicker { data in
                        source = nil
                        if let data { picked(data, "photo") }
                    }
                    .ignoresSafeArea()
                }
            #endif
    }
}

#if os(iOS)
    /// The system's camera. It gives the photo as a JPEG, or nil when it is cancelled.
    private struct CameraPicker: UIViewControllerRepresentable {
        let done: (Data?) -> Void

        final class Coordinator: NSObject, UIImagePickerControllerDelegate, UINavigationControllerDelegate {
            let done: (Data?) -> Void
            init(done: @escaping (Data?) -> Void) { self.done = done }

            func imagePickerController(
                _ picker: UIImagePickerController, didFinishPickingMediaWithInfo info: [UIImagePickerController.InfoKey: Any]
            ) {
                done((info[.originalImage] as? UIImage)?.jpegData(compressionQuality: 0.9))
            }

            func imagePickerControllerDidCancel(_ picker: UIImagePickerController) { done(nil) }
        }

        func makeCoordinator() -> Coordinator { Coordinator(done: done) }

        func makeUIViewController(context: Context) -> UIImagePickerController {
            let picker = UIImagePickerController()
            picker.sourceType = .camera
            picker.delegate = context.coordinator
            return picker
        }

        func updateUIViewController(_ picker: UIImagePickerController, context: Context) {}
    }
#endif
