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
                VStack(alignment: .leading, spacing: 0) {
                    header(entry)
                    NotePreview(
                        note: NoteContent(body: entry.body), isScratchpad: false, reading: model.appearance.reading,
                        onOpen: { _ in })
                }
            } else if let problem {
                ContentUnavailableView(
                    "The post can't be opened", systemImage: "exclamationmark.triangle", description: Text(problem))
            } else {
                ProgressView().frame(maxWidth: .infinity, maxHeight: .infinity)
            }
        }
        .navigationTitle(entry.map(Self.title) ?? "")
        .toolbar {
            if let web {
                ToolbarItem(placement: .primaryAction) {
                    Button("Open on the Web", systemImage: "safari") { openURL(web) }.help("Open on the Web")
                }
            }
        }
        .task(id: path) { await load() }
    }

    private func header(_ entry: Entry) -> some View {
        VStack(alignment: .leading, spacing: 4) {
            HStack(spacing: 8) {
                Text(Self.title(entry)).font(.title2.weight(.semibold)).foregroundStyle(Palette.text)
                if entry.source == "draft" {
                    Text("Draft")
                        .font(.caption2.weight(.semibold))
                        .padding(.horizontal, 6)
                        .padding(.vertical, 1)
                        .background(.blue.opacity(0.2), in: Capsule())
                }
            }
            Text([site?.name, Self.date(entry)].compactMap { $0 }.joined(separator: " · "))
                .font(.subheadline).foregroundStyle(Palette.muted)
        }
        .padding(.horizontal, MarkdownEditor.sideMargin)
        .padding(.top, 12)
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

    /// Its date field as the site wrote it, the day only.
    static func date(_ entry: Entry) -> String? {
        let all = fields(entry)
        guard let text = ["date", "pubDate", "published"].lazy.compactMap({ all[$0] as? String }).first else { return nil }
        return String(text.prefix(10))
    }

    private static func fields(_ entry: Entry) -> [String: Any] {
        (try? JSONSerialization.jsonObject(with: Data(entry.fieldsJSON.utf8)) as? [String: Any]) ?? [:]
    }
}
