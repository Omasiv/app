import OmasivEditor
import OmasivKit
import SwiftUI

/// A post of one of the user's sites, opened from a map: its title, date and text, to read (ADR 0172).
struct SitePostView: View {
    let model: AppModel
    let siteID: String
    let path: String
    let address: String

    @State private var entry: Entry?
    @State private var problem: String?
    @Environment(\.openURL) private var openURL

    private var site: Site? { model.sites.first { $0.id.uuidString == siteID } }
    private var web: URL? { SavedRow.webURL(address) }

    var body: some View {
        Group {
            if let entry {
                // The title is the text's first heading, where editing will change it in place (ADR 0178).
                NotePreview(
                    note: NoteContent(body: Self.withTitle(entry)), isScratchpad: false,
                    reading: model.appearance.reading, onOpen: { _ in })
                .modifier(SoftEdges())
            } else if let problem {
                ContentUnavailableView(
                    "The post can't be opened", systemImage: "exclamationmark.triangle", description: Text(problem))
            } else {
                ProgressView().frame(maxWidth: .infinity, maxHeight: .infinity)
            }
        }
        // The post's own heading is the title; the bar shows none, so it is not said twice.
        .navigationTitle("")
        #if os(iOS)
            .navigationBarTitleDisplayMode(.inline)
            // The system's glass bar over the text, not the page's flat colour from the screens above.
            .toolbarBackground(.automatic, for: .navigationBar)
        #endif
        .toolbar {
            if let web {
                ToolbarItem(placement: .primaryAction) {
                    Button("Open on the Web", systemImage: "safari") { openURL(web) }.help("Open on the Web")
                }
            }
        }
        .task(id: path) { await load() }
    }

    /// The text with the title as its first `#` heading, unless the text already starts with one.
    static func withTitle(_ entry: Entry) -> String {
        let body = entry.body.drop { $0.isNewline || $0 == " " }
        if body.hasPrefix("# ") { return String(body) }
        return "# " + title(entry) + "\n\n" + body
    }

    private func load() async {
        guard let site else {
            problem = "Its site is no longer on this device."
            return
        }
        do {
            entry = try await model.client.entry(site, path: path)
        } catch {
            problem = AppModel.describe(error)
        }
    }

    /// The post's title field, or its slug.
    static func title(_ entry: Entry) -> String {
        let title = (fields(entry)["title"] as? String)?.trimmed ?? ""
        return title.isEmpty ? entry.slug : title
    }

    private static func fields(_ entry: Entry) -> [String: Any] {
        (try? JSONSerialization.jsonObject(with: Data(entry.fieldsJSON.utf8)) as? [String: Any]) ?? [:]
    }
}

/// The text fades away at its top and bottom edges as it scrolls past them. The system's soft edge draws only under a
/// bar, and this page has none.
private struct SoftEdges: ViewModifier {
    private let fade: CGFloat = 36

    func body(content: Content) -> some View {
        content.mask {
            VStack(spacing: 0) {
                LinearGradient(colors: [.clear, .black], startPoint: .top, endPoint: .bottom).frame(height: fade)
                Color.black
                LinearGradient(colors: [.black, .clear], startPoint: .top, endPoint: .bottom).frame(height: fade)
            }
            .ignoresSafeArea()
        }
    }
}
