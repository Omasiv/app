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
    @MainActor
    func exportsFile(_ file: Binding<ExportFile?>, onFailure: @escaping (any Error) -> Void) -> some View {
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
