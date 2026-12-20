import ImageIO
import OmasivKit
import SwiftUI
import UniformTypeIdentifiers

/// What a map can be exported as (ADR 0146).
enum MapExportKind: String, CaseIterable, Identifiable {
    /// As the app shows it.
    case picture
    case svg
    case mermaid

    var id: Self { self }
    var title: String {
        switch self {
        case .picture: "Picture"
        case .svg: "SVG drawing"
        case .mermaid: "Mermaid diagram"
        }
    }
    var symbol: String {
        switch self {
        case .picture: "photo"
        case .svg: "scribble.variable"
        case .mermaid: "doc.plaintext"
        }
    }
    var type: UTType {
        switch self {
        case .picture: .png
        case .svg: .svg
        case .mermaid: UTType(filenameExtension: "mmd", conformingTo: .plainText) ?? .plainText
        }
    }
    private var ending: String {
        switch self {
        case .picture: "png"
        case .svg: "svg"
        case .mermaid: "mmd"
        }
    }

    /// The map's name as a file can have it.
    func fileName(_ title: String) -> String {
        let unsafe = CharacterSet(charactersIn: "/\\:").union(.newlines).union(.controlCharacters)
        let name = title.components(separatedBy: unsafe).joined(separator: "-")
            .trimmingCharacters(in: .whitespaces.union(CharacterSet(charactersIn: ".")))
        return (name.isEmpty ? "Map" : String(name.prefix(80))) + "." + ending
    }
}

/// A map that was exported, before the user chose where it goes.
struct MapExportFile: Identifiable {
    let id = UUID()
    let kind: MapExportKind
    let name: String
    let data: Data
}

/// The whole map as a picture, in the colours the app shows.
enum MapPhoto {
    /// Room for the names at the edges.
    private static let margin = CGSize(width: 100, height: 56)
    /// The longest side, in points. A larger map is drawn smaller.
    static let longest: CGFloat = 3000

    /// - Returns: the size of the picture, and the camera that shows every place in it.
    static func frame(_ places: [CGPoint]) -> (size: CGSize, camera: MapCamera)? {
        guard let first = places.first else { return nil }
        var box = CGRect(origin: first, size: .zero)
        for place in places { box = box.union(CGRect(origin: place, size: .zero)) }
        let scale = min(
            (longest - 2 * margin.width) / max(box.width, 1), (longest - 2 * margin.height) / max(box.height, 1), 1)
        return (
            CGSize(
                width: (box.width * scale + 2 * margin.width).rounded(.up),
                height: (box.height * scale + 2 * margin.height).rounded(.up)),
            MapCamera(
                scale: scale,
                origin: CGPoint(x: margin.width - box.minX * scale, y: margin.height - box.minY * scale))
        )
    }

    @MainActor
    static func png(_ picture: MapPicture, scheme: ColorScheme, place: (String) -> CGPoint?) async -> Data? {
        guard let (size, camera) = frame(picture.order.compactMap(place)) else { return nil }
        let painter = MapPainter(picture: picture, camera: camera, hasGrid: false) { place($0).map(camera.screen) }
        let renderer = ImageRenderer(
            content: Canvas { context, size in painter.draw(in: context, size: size) }
                .frame(width: size.width, height: size.height)
                .background(Palette.page)
                .environment(\.colorScheme, scheme))
        renderer.scale = 2
        renderer.isOpaque = true
        guard let image = renderer.cgImage else { return nil }
        return await Task.detached(priority: .userInitiated) { encode(image) }.value
    }

    /// Takes most of the time on a large map, so it is not on the main thread.
    private nonisolated static func encode(_ image: CGImage) -> Data? {
        let data = NSMutableData()
        guard let file = CGImageDestinationCreateWithData(data, UTType.png.identifier as CFString, 1, nil) else {
            return nil
        }
        CGImageDestinationAddImage(file, image, nil)
        return CGImageDestinationFinalize(file) ? data as Data : nil
    }
}

extension View {
    /// Asks where an exported map goes: the share sheet, or a place on the Mac.
    @MainActor
    func exportsMap(_ file: Binding<MapExportFile?>, onFailure: @escaping (any Error) -> Void) -> some View {
        #if os(macOS)
            fileExporter(
                isPresented: Binding(get: { file.wrappedValue != nil }, set: { if !$0 { file.wrappedValue = nil } }),
                document: file.wrappedValue.map { MapDocument(data: $0.data) },
                contentType: file.wrappedValue?.kind.type ?? .png, defaultFilename: file.wrappedValue?.name
            ) { result in
                if case .failure(let error) = result { onFailure(error) }
            }
        #else
            sheet(item: file) { shared in
                MapShareSheet(file: shared, onFailure: onFailure) { file.wrappedValue = nil }
                    .ignoresSafeArea()
                    .presentationDetents([.medium, .large])
            }
        #endif
    }
}

#if os(macOS)
    private struct MapDocument: FileDocument {
        static let readableContentTypes = MapExportKind.allCases.map(\.type)
        let data: Data

        init(data: Data) { self.data = data }
        init(configuration: ReadConfiguration) throws { data = configuration.file.regularFileContents ?? Data() }
        func fileWrapper(configuration: WriteConfiguration) throws -> FileWrapper {
            FileWrapper(regularFileWithContents: data)
        }
    }
#else
    /// The system's share sheet. It takes a file, so that the name goes with it.
    private struct MapShareSheet: UIViewControllerRepresentable {
        let file: MapExportFile
        let onFailure: (any Error) -> Void
        let onDone: () -> Void

        final class Coordinator {
            let folder = FileManager.default.temporaryDirectory.appendingPathComponent(
                "map-\(UUID().uuidString)", isDirectory: true)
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
