import OmasivKit
import SwiftUI

/// What the deploy check's state reads as (ADR 0195), apart from the view so it can be tested.
enum BuildMarkerState: Equatable {
    case unsupported, off, on, live, waiting, unknown

    init(_ status: BuildMarkerStatus) {
        switch (status.supported, status.enabled, status.state) {
        case (false, _, _): self = .unsupported
        case (_, false, _): self = .off
        case (_, _, "success"): self = .live
        case (_, _, "pending"): self = .waiting
        case (_, _, "unknown"): self = .unknown
        default: self = .on
        }
    }

    var word: String {
        switch self {
        case .unsupported: "Not available"
        case .off: "Off"
        case .on: "On"
        case .live: "Live"
        case .waiting: "Waiting for the deploy"
        case .unknown: "Couldn't check"
        }
    }

    @MainActor var tint: Color {
        switch self {
        case .live: .green
        case .waiting: Palette.accent
        case .unknown: .orange
        default: Palette.muted
        }
    }
}

/// Settings > Deploy > Deploy check (ADR 0195): the build marker switch. Turning it on or off saves the marker's draft
/// and publishes it; a draft that could not be published waits here with Publish and Discard.
struct DeployCheckSection: View {
    let model: AppModel
    let site: Site

    @State private var status: BuildMarkerStatus?
    /// The marker's draft, when one waits to be published.
    @State private var waiting: Draft?
    @State private var busy = false
    @State private var problem: String?

    private var state: BuildMarkerState? { status.map(BuildMarkerState.init) }
    private var author: (name: String, email: String) { SitePostView.author(of: site, in: model) }

    var body: some View {
        Section {
            if let status, let state {
                if state == .unsupported {
                    Text("The app can't place a build marker for this kind of site.")
                        .foregroundStyle(Palette.muted)
                } else {
                    Toggle(isOn: Binding(get: { status.enabled }, set: { on in Task { await set(on) } })) {
                        HStack(spacing: 8) {
                            Text("Build marker")
                            Text(state.word)
                                .font(.subheadline.weight(.medium))
                                .foregroundStyle(state.tint)
                        }
                    }
                    .disabled(busy || waiting != nil)
                    if busy {
                        HStack(spacing: 10) {
                            ProgressView().controlSize(.small)
                            Text("Publishing the change…").foregroundStyle(.secondary)
                        }
                    }
                    if status.enabled, (site.liveURL ?? "").isEmpty {
                        Text("Set the live site address in General, so the app can see the marker.")
                            .foregroundStyle(Palette.muted)
                    } else if state == .unknown, !status.message.isEmpty {
                        Text(status.message).foregroundStyle(Palette.muted)
                    }
                }
            } else if problem == nil {
                HStack(spacing: 10) {
                    ProgressView().controlSize(.small)
                    Text("Reading the deploy check…").foregroundStyle(.secondary)
                }
            }
            if let waiting {
                LabeledContent {
                    HStack(spacing: 8) {
                        Button("Discard") { Task { await discard() } }
                            .rowActionStyle()
                        Button("Publish") { Task { await publish(waiting) } }
                            .rowActionStyle()
                    }
                    .disabled(busy)
                } label: {
                    Text("A change to the build marker is waiting to be published.")
                }
            }
            if let problem {
                Text(problem).foregroundStyle(Palette.red)
            }
        } header: {
            Text("Deploy check")
        } footer: {
            Text(
                "Shows when a publish is live, on any host. Each publish rewrites a small file the site serves, and the app waits for the live site to serve the new one. Turning it on or off publishes the change."
            )
        }
        .listRowBackground(Palette.sunk)
        .task(id: site) { await load() }
    }

    private func load() async {
        do {
            status = try await model.client.buildMarkerStatus(site)
            waiting = try await model.client.drafts(site).first { $0.name == SiteClient.buildMarkerDraft }
            problem = nil
        } catch {
            problem = AppModel.describe(error)
        }
    }

    /// Saves the marker's draft and publishes it at once (ADR 0195).
    private func set(_ on: Bool) async {
        busy = true
        problem = nil
        defer { busy = false }
        do {
            if let tip = try await model.client.setBuildMarker(site, enabled: on, author: author) {
                try await model.client.publish(
                    site, draft: SiteClient.buildMarkerDraft,
                    message: on ? "Turn on the build marker" : "Turn off the build marker", expectTip: tip,
                    author: author)
            }
        } catch {
            problem = AppModel.describe(error)
        }
        await load()
    }

    private func publish(_ draft: Draft) async {
        busy = true
        problem = nil
        defer { busy = false }
        do {
            try await model.client.publish(
                site, draft: draft.name, message: "Change the build marker", expectTip: draft.tip, author: author)
        } catch {
            problem = AppModel.describe(error)
        }
        await load()
    }

    private func discard() async {
        busy = true
        problem = nil
        defer { busy = false }
        do {
            try await model.client.discardDraft(site, draft: SiteClient.buildMarkerDraft)
        } catch {
            problem = AppModel.describe(error)
        }
        await load()
    }
}
