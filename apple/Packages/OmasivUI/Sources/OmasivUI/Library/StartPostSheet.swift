import OmasivKit
import SwiftUI

/// Where the post that starts from an idea goes (ADR 0251). Nothing is made until something is written in it.
struct StartPostSheet: View {
    let model: AppModel
    let mapID: String
    let idea: MapItem
    /// The sheet closes next.
    let onStart: (IdeaDraft) -> Void

    @Environment(\.dismiss) private var dismiss
    @State private var siteID: UUID
    @State private var collections: [OmasivKit.Collection] = []
    @State private var collection = ""
    @State private var problem: String?

    init(model: AppModel, mapID: String, idea: MapItem, mapSites: [String], onStart: @escaping (IdeaDraft) -> Void) {
        self.model = model
        self.mapID = mapID
        self.idea = idea
        self.onStart = onStart
        // A site the map shows, else the first. The card offers this only when there is one.
        let first = model.sites.first { mapSites.contains($0.id.uuidString) } ?? model.sites.first
        _siteID = State(initialValue: first?.id ?? UUID())
    }

    private var site: Site? { model.sites.first { $0.id == siteID } }

    var body: some View {
        Form {
            Group {
                Section {
                    SiteCollectionPickers(
                        sites: model.sites, site: $siteID, collections: collections, collection: $collection)
                } footer: {
                    Text("The idea becomes the post on this map once you write in it. Its note and lines stay on the map and aren't put in the post.")
                        .foregroundStyle(Palette.muted)
                }
                if let problem { Section { StatusNote(text: problem, isProblem: true) } }
            }
            .listRowBackground(Palette.sunk)
        }
        .settingsForm()
        #if os(macOS)
            .frame(height: 260)
        #endif
        .formSheet(
            title: "Start a post", height: .half,
            action: FormSheetAction(title: "Start", isEnabled: !collection.isEmpty) {
                onStart(
                    IdeaDraft(mapID: mapID, key: idea.id, title: idea.title, siteID: siteID, collection: collection))
                dismiss()
            })
        .task(id: siteID) { await load() }
    }

    private func load() async {
        guard let site else { return }
        (collections, collection, problem) = ([], "", nil)
        do {
            let found = try await model.client.collections(site)
            guard !Task.isCancelled else { return }
            collections = found
            collection = found.first?.name ?? ""
            if found.isEmpty { problem = "\(site.name) has no collections yet." }
        } catch {
            if !Task.isCancelled { problem = AppModel.describe(error) }
        }
    }
}

/// A site and one of its collections, for a post that goes there.
struct SiteCollectionPickers: View {
    let sites: [Site]
    @Binding var site: UUID
    let collections: [OmasivKit.Collection]
    @Binding var collection: String

    var body: some View {
        Picker("Site", selection: $site) {
            ForEach(sites) { Text($0.name).tag($0.id) }
        }
        if !collections.isEmpty {
            Picker("Collection", selection: $collection) {
                ForEach(collections, id: \.name) { Text($0.label.isEmpty ? $0.name : $0.label).tag($0.name) }
            }
        }
    }
}
