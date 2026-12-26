import SwiftUI

extension View {
    /// Makes a file of all feeds when asked, and asks where it goes (ADR 0234).
    func exportsFeeds(of reader: ReaderModel, isAsked: Binding<Bool>) -> some View {
        modifier(FeedExport(reader: reader, isAsked: isAsked))
    }
}

private struct FeedExport: ViewModifier {
    let reader: ReaderModel
    @Binding var isAsked: Bool
    @State private var file: ExportFile?
    @State private var problem: String?

    func body(content: Content) -> some View {
        content
            .task(id: isAsked) {
                guard isAsked else { return }
                do {
                    file = try await reader.exportFeeds()
                } catch {
                    problem = AppModel.describe(error)
                }
                isAsked = false
            }
            .exportsFile($file, isMaking: isAsked) { problem = $0.localizedDescription }
            .alert(
                "The feeds couldn't be exported",
                isPresented: Binding(get: { problem != nil }, set: { if !$0 { problem = nil } })
            ) {
                Button("OK") {}
            } message: {
                Text(problem ?? "")
            }
    }
}
