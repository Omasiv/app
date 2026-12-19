import OmasivKit
import SwiftUI

/// The Explore screen: the curated lists on the side, the feeds of the chosen list beside them. It is the same on the
/// Mac, the iPhone and the iPad; the split view adapts to each.
public struct ExploreView: View {
    @State private var model: ExploreModel
    @State private var selection: String?

    public init(dataDir: URL) {
        _model = State(initialValue: ExploreModel(dataDir: dataDir))
    }

    public var body: some View {
        NavigationSplitView {
            List(selection: $selection) {
                ForEach(model.groups, id: \.name) { group in
                    Section(group.name) {
                        ForEach(group.sources, id: \.id) { source in
                            Text(source.title).tag(source.id)
                        }
                    }
                }
            }
            .navigationTitle("Explore")
        } detail: {
            detail
        }
        .task { await model.load() }
        .onChange(of: selection) { _, id in
            guard let id, let source = model.sources.first(where: { $0.id == id }) else { return }
            Task { await model.open(source) }
        }
    }

    @ViewBuilder
    private var detail: some View {
        if let problem = model.problem {
            ContentUnavailableView(
                "Could not load", systemImage: "exclamationmark.triangle", description: Text(problem))
        } else if model.loading {
            ProgressView()
        } else if let list = model.opened {
            List(list.feeds, id: \.url) { feed in
                VStack(alignment: .leading) {
                    Text(feed.title)
                    Text(feed.url).font(.caption).foregroundStyle(.secondary)
                }
            }
            .navigationTitle(list.source.title)
        } else {
            ContentUnavailableView("Choose a list", systemImage: "list.bullet")
        }
    }
}
