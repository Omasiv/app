import OmasivKit
import SwiftUI

/// Shown for a site whose clone is not on this device yet. The site came from another device, so it is listed here but
/// nothing has been copied to this device. Getting it copies it; nothing is published.
struct NotClonedView: View {
    let model: AppModel
    let site: Site
    let onCloned: () -> Void

    @State private var busy = false
    @State private var problem: String?

    var body: some View {
        VStack(spacing: 16) {
            Text("This site isn't on this device yet.")
                .font(.headline)
                .foregroundStyle(Palette.text)
            Text(
                "Getting the site copies it to this device so its pages and health can be read here. Nothing is published."
            )
            .foregroundStyle(Palette.muted)
            .multilineTextAlignment(.center)
            Button {
                Task { await get() }
            } label: {
                FilledPillLabel(title: busy ? "Getting the site…" : "Get the site")
            }
            .prominentPillStyle()
            .controlSize(.large)
            .disabled(busy)
            if let problem {
                Text(problem)
                    .foregroundStyle(Palette.red)
                    .multilineTextAlignment(.center)
            }
        }
        .frame(maxWidth: 440)
        .padding(24)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(Palette.page)
    }

    private func get() async {
        busy = true
        problem = nil
        defer { busy = false }
        do {
            try await model.client.clone(site)
            onCloned()
        } catch {
            problem = AppModel.describe(error)
        }
    }
}
