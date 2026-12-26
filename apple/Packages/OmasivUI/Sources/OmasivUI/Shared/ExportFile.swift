import SwiftUI
import UniformTypeIdentifiers

/// A file made for the user, before they chose where it goes.
struct ExportFile: Identifiable {
    let id = UUID()
    let name: String
    let type: UTType
    let data: Data
}

extension UTType {
    /// A list of feeds, as readers exchange them. The system has no type of its own for it.
    static let opml = UTType(filenameExtension: "opml", conformingTo: .xml) ?? .xml
}

extension View {
    /// Asks where an exported file goes: the share sheet, or a place on the Mac.
    ///
    /// The system takes a second or more to make either of them, on the main thread. A note with a spinner is drawn first,
    /// so that the person sees that something runs.
    /// - Parameter isMaking: the file itself is still being made.
    func exportsFile(
        _ file: Binding<ExportFile?>, isMaking: Bool = false, onFailure: @escaping (any Error) -> Void
    ) -> some View {
        modifier(ExportPlace(file: file, isMaking: isMaking, onFailure: onFailure))
    }
}

private struct ExportPlace: ViewModifier {
    @Binding var file: ExportFile?
    let isMaking: Bool
    let onFailure: (any Error) -> Void
    /// The file, once the note about it is on screen.
    @State private var shown: ExportFile?
    @State private var isOpening = false

    func body(content: Content) -> some View {
        content
            .overlay(alignment: .bottom) {
                if isMaking || isOpening {
                    WorkBubble(text: "Preparing the export…", isWorking: true)
                }
            }
            .animation(.smooth, value: isMaking || isOpening)
            .task(id: file?.id) {
                guard let file else { return }
                isOpening = true
                defer { isOpening = false }
                try? await Task.sleep(for: .milliseconds(80))
                guard !Task.isCancelled else { return }
                shown = file
                // Runs on only when the main thread is free again: the sheet or the panel is there.
                try? await Task.sleep(for: .milliseconds(300))
            }
            .choosesPlace(for: $shown, onFailure: onFailure)
            .onChange(of: shown?.id) { _, now in if now == nil { file = nil } }
    }
}

extension View {
    @MainActor
    fileprivate func choosesPlace(for file: Binding<ExportFile?>, onFailure: @escaping (any Error) -> Void) -> some View {
        #if os(macOS)
            fileExporter(
                isPresented: Binding(get: { file.wrappedValue != nil }, set: { if !$0 { file.wrappedValue = nil } }),
                document: file.wrappedValue.map { ExportDocument(data: $0.data) },
                contentType: file.wrappedValue?.type ?? .png, defaultFilename: file.wrappedValue?.name
            ) { result in
                if case .failure(let error) = result { onFailure(error) }
            }
        #else
            sheet(item: file) { shared in
                FileShareSheet(file: shared, onFailure: onFailure) { file.wrappedValue = nil }
                    .ignoresSafeArea()
                    .presentationDetents([.medium, .large])
            }
        #endif
    }
}

#if os(macOS)
    private struct ExportDocument: FileDocument {
        static let readableContentTypes = MapExportKind.allCases.map(\.type) + [.opml]
        let data: Data

        init(data: Data) { self.data = data }
        init(configuration: ReadConfiguration) throws { data = configuration.file.regularFileContents ?? Data() }
        func fileWrapper(configuration: WriteConfiguration) throws -> FileWrapper {
            FileWrapper(regularFileWithContents: data)
        }
    }
#else
    /// The system's share sheet. It takes a file, so that the name goes with it.
    private struct FileShareSheet: UIViewControllerRepresentable {
        let file: ExportFile
        let onFailure: (any Error) -> Void
        let onDone: () -> Void

        final class Coordinator {
            let folder = FileManager.default.temporaryDirectory.appendingPathComponent(
                "export-\(UUID().uuidString)", isDirectory: true)
        }

        func makeCoordinator() -> Coordinator { Coordinator() }

        func makeUIViewController(context: Context) -> UIActivityViewController {
            let url = context.coordinator.folder.appendingPathComponent(file.name)
            var items: [Any] = []
            do {
                try FileManager.default.createDirectory(
                    at: context.coordinator.folder, withIntermediateDirectories: true)
                try file.data.write(to: url)
                items = [url]
            } catch {
                DispatchQueue.main.async {
                    onDone()
                    onFailure(error)
                }
            }
            let sheet = UIActivityViewController(activityItems: items, applicationActivities: nil)
            sheet.completionWithItemsHandler = { _, _, _, _ in onDone() }
            return sheet
        }

        func updateUIViewController(_ sheet: UIActivityViewController, context: Context) {}

        static func dismantleUIViewController(_ sheet: UIActivityViewController, coordinator: Coordinator) {
            try? FileManager.default.removeItem(at: coordinator.folder)
        }
    }
#endif
