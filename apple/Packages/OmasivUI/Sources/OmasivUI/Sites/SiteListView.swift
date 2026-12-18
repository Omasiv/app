import OmasivKit
import SwiftUI

/// The sites on this device, as the detail column of the sites home. Opening one shows its details.
public struct SiteListView: View {
    let model: AppModel
    let onAdd: () -> Void

    public init(model: AppModel, onAdd: @escaping () -> Void) {
        self.model = model
        self.onAdd = onAdd
    }

    public var body: some View {
        List(model.sites) { site in
            NavigationLink(value: site) {
                SiteRow(site: site)
            }
        }
        .listStyle(.inset)
        .navigationTitle("Sites")
        .navigationDestination(for: Site.self) { site in
            SiteDetailView(model: model, site: site)
        }
        .toolbar {
            ToolbarItem(placement: .primaryAction) {
                Button { onAdd() } label: {
                    Label("Add site", systemImage: "plus")
                        .labelStyle(.titleAndIcon)
                }
                .buttonStyle(.borderedProminent)
            }
        }
    }
}

/// A square with the first letter of a name. Stands in for a site's icon until sites have one.
struct SiteBadge: View {
    let name: String
    var size: CGFloat = 36

    var body: some View {
        Text(String(name.prefix(1)).uppercased())
            .font(size > 30 ? .headline : .caption.weight(.semibold))
            .frame(width: size, height: size)
            .background(.quaternary, in: RoundedRectangle(cornerRadius: size > 30 ? 8 : 6))
    }
}

/// One site in the list: an initial badge, the name and the host.
struct SiteRow: View {
    let site: Site

    var body: some View {
        HStack(spacing: 12) {
            SiteBadge(name: site.name)
            VStack(alignment: .leading, spacing: 2) {
                Text(site.name)
                    .font(.body.weight(.medium))
                Text(site.host.isEmpty ? site.url : site.host)
                    .font(.caption)
                    .foregroundStyle(.secondary)
            }
        }
        .padding(.vertical, 4)
    }
}
