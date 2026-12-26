import OmasivKit
import OmasivSync
import SwiftUI

/// An entry to publish whose collection cross-posts: its draft, and what each destination would send (ADR 0199).
struct CrossPublishRequest: Identifiable {
    /// The draft to publish; nil when the published entry is only posted.
    let draft: Draft?
    let collection: String
    let path: String
    let title: String
    let previews: [CrossPostPreview]
    /// False posts the published entry without publishing: Post in the sidebar (ADR 0200).
    var publishes: Bool { draft != nil }
    var id: String { (draft?.name ?? "") + previews.map(\.dest).joined() }
}

/// Publish, with a row per destination the entry's collection posts to. The entry publishes first, then the chosen
/// posts are sent one after another, and each row shows how it went (ADR 0199).
struct CrossPublishSheet: View {
    let model: AppModel
    let site: Site
    let request: CrossPublishRequest
    let author: (name: String, email: String)
    /// Called when the sheet closes; true when the entry was published.
    let onClose: (Bool) -> Void

    private enum Phase { case loading, ready, publishing, sending, done }

    @State private var plan = CrossPublishPlan(previews: [], hasAccount: { _ in false })
    @State private var statuses: [CrossPostDestination: CrossPostStatus] = [:]
    @State private var phase = Phase.loading
    @State private var published = false
    @State private var problem: String?
    /// The entry also changed on the site, and a version has to be chosen (ADR 0220).
    @State private var choosing: DraftVersionsRequest?

    var body: some View {
        Form {
            Section {
                Text(
                    request.publishes
                        ? "“\(request.title)” goes on the site when the host builds it. Then the posts switched on below are sent."
                        : "Posts “\(request.title)” as it is on the site."
                )
                .foregroundStyle(Palette.muted)
                if let problem {
                    Text(problem).foregroundStyle(Palette.red)
                }
            }
            .listRowBackground(Palette.sunk)
            if phase == .loading {
                Section { ProgressView().frame(maxWidth: .infinity) }.listRowBackground(Palette.sunk)
            }
            ForEach($plan.rows) { $row in
                rowSection($row)
            }
        }
        .settingsForm()
        #if os(macOS)
            .frame(height: 560)
        #endif
        .formSheet(
            title: request.publishes ? "Publish" : "Post",
            state: FormSheetState(hasInput: phase != .loading, isSaving: phase == .publishing || phase == .sending),
            closeTitle: phase == .done ? "Close" : "Cancel",
            onClose: { onClose(published) },
            action: FormSheetAction(
                title: phase == .done ? "Done" : request.publishes ? "Publish" : "Post",
                isEnabled: phase == .done || (phase == .ready && plan.canPublish),
                isRunning: phase == .publishing || phase == .sending
            ) {
                if phase == .done { onClose(true) } else { Task { await run() } }
            }
        )
        .task { await load() }
        .sheet(item: $choosing) { versions in
            DraftVersionsSheet(model: model, site: site, draft: versions.draft, found: versions.found) { outcome in
                // With the draft discarded there is nothing new to post.
                if outcome == .published { Task { await send() } } else { onClose(true) }
            }
        }
    }

    // MARK: A destination

    private func rowSection(_ row: Binding<CrossPublishRow>) -> some View {
        let r = row.wrappedValue
        return Section {
            Toggle(r.isAuto ? "Post" : "Post after publishing", isOn: row.on)
                .disabled(!r.canTurnOn || phase != .ready)
            if r.preview.whole {
                Text(
                    "The whole article, “\(r.preview.text)”, \(r.preview.draft ? "as a draft" : "published") on \(r.destination.title)."
                )
            } else if r.edited != nil {
                TextField(
                    "Text for \(r.destination.title)",
                    text: Binding(get: { row.wrappedValue.edited ?? "" }, set: { edit(row, $0) }), axis: .vertical
                )
                .labelsHidden()
                .lineLimit(3...8)
                .disabled(phase != .ready)
            } else {
                Text(r.text).textSelection(.enabled).frame(maxWidth: .infinity, alignment: .leading)
            }
            if !r.preview.whole {
                HStack {
                    Text(r.limit > 0 ? "\(r.count) / \(r.limit)" : "\(r.count) characters")
                        .font(.caption.monospacedDigit())
                        .foregroundStyle(r.overBy > 0 ? Palette.red : Palette.muted)
                    if r.preview.images > 0 {
                        Text(r.preview.images == 1 ? "1 picture attached" : "\(r.preview.images) pictures attached")
                            .font(.caption).foregroundStyle(Palette.muted)
                    }
                    Spacer()
                    if phase == .ready, r.canTurnOn {
                        Button(r.edited == nil ? "Edit for This Entry" : "Use the Collection’s Text") {
                            edit(row, r.edited == nil ? r.preview.text : nil)
                        }
                        .rowActionStyle()
                        .controlSize(.small)
                    }
                }
            }
            notes(r)
        } header: {
            HStack {
                Text(r.destination.title)
                Spacer()
                Text(r.isAuto ? "Automatically" : "Ask on each publish").font(.caption)
            }
        }
        .listRowBackground(Palette.sunk)
    }

    @ViewBuilder
    private func notes(_ r: CrossPublishRow) -> some View {
        if r.alreadyPosted {
            note("Already posted", r.preview.posted, Palette.muted)
        } else if !r.hasAccount {
            note("No account on this device", "Sign in under Settings to post here.", .orange)
        }
        if let blocker = r.blocker {
            Text(blocker).font(.caption).foregroundStyle(Palette.red)
        }
        if r.on {
            ForEach(r.preview.warnings, id: \.self) { Text($0).font(.caption).foregroundStyle(.orange) }
        }
        switch r.outcome {
        case .waiting: EmptyView()
        case .posting:
            HStack(spacing: 6) {
                ProgressView().controlSize(.small)
                Text("Posting…").foregroundStyle(Palette.muted)
            }
        case .posted(let url):
            if let link = URL(string: url), !url.isEmpty {
                Link(destination: link) { Label("Posted", systemImage: "checkmark.circle.fill") }
            } else {
                Label("Posted", systemImage: "checkmark.circle.fill")
            }
        case .failed(let why):
            Label(why, systemImage: "exclamationmark.triangle.fill").foregroundStyle(Palette.red)
        }
    }

    private func note(_ title: String, _ detail: String, _ tint: Color) -> some View {
        VStack(alignment: .leading, spacing: 2) {
            Text(title).foregroundStyle(tint)
            Text(detail).font(.caption).foregroundStyle(Palette.muted).textSelection(.enabled)
        }
    }

    /// Sets the text for this entry (nil: the collection's again) and counts it as the service does.
    private func edit(_ row: Binding<CrossPublishRow>, _ text: String?) {
        row.wrappedValue.edited = text
        let r = row.wrappedValue
        guard let text else {
            row.wrappedValue.count = Int(r.preview.count)
            row.wrappedValue.limit = Int(r.preview.limit)
            return
        }
        if let c = try? model.client.crossPostCount(dest: r.preview.dest, text: text) {
            row.wrappedValue.count = Int(c.count)
            row.wrappedValue.limit = Int(c.limit)
        }
    }

    // MARK: Loading, publishing and posting

    private func load() async {
        do {
            statuses = try await model.crossPostStatuses(site)
        } catch {
            problem = AppModel.describe(error)
        }
        plan = CrossPublishPlan(previews: request.previews) { d in account(d) != nil }
        if !request.publishes {
            for i in plan.rows.indices { plan.rows[i].on = plan.rows[i].canTurnOn }
        }
        phase = .ready
    }

    private func account(_ d: CrossPostDestination) -> SyncedServiceAccount? {
        guard let s = statuses[d], s.on else { return nil }
        return model.crossPostAccount(d, identity: s.settings.identity)
    }

    private func run() async {
        problem = nil
        if let draft = request.draft {
            phase = .publishing
            do {
                try await model.publishPost(site, draft: draft.name, expectTip: draft.tip, author: author)
            } catch let error as OmasivError where error.versionsToChoose != nil {
                choosing = DraftVersionsRequest(draft: draft, found: error.versionsToChoose ?? [])
                phase = .ready
                return
            } catch {
                problem = AppModel.describe(error)
                phase = .ready
                return
            }
        }
        await send()
    }

    /// Sends the chosen posts, once the entry is published.
    private func send() async {
        published = true
        guard !plan.chosen.isEmpty else {
            onClose(true)
            return
        }
        phase = .sending
        for i in plan.rows.indices where plan.rows[i].on {
            plan.rows[i].outcome = .posting
            plan.rows[i].outcome = await post(plan.rows[i])
        }
        phase = .done
    }

    /// Sends one destination's post for the published entry.
    private func post(_ row: CrossPublishRow) async -> CrossPublishRow.Outcome {
        guard let account = account(row.destination), let secret = await model.serviceSecret(account),
            let status = statuses[row.destination]
        else {
            return .failed("This device has no sign-in for that account. Sign in again under Settings.")
        }
        let client = model.client
        let (c, p) = (request.collection, request.path)
        do {
            switch row.destination {
            case .bluesky:
                let card = status.settings.collections.first { $0.name == c }?.linkCard ?? true
                let o = try await client.postBluesky(
                    site, session: (secret.username, secret.token), collection: c, path: p, text: row.text,
                    linkCard: card, images: !card, author: author)
                if let v = o.value {
                    await model.keepBlueskySession(account, metadata: v.metadata, credentials: v.credentials)
                }
                return Self.outcome(o.error, made: o.value.map { CrossPostDestination.webAddress(ofBlueskyPost: $0.uri) })
            case .fediverse:
                let o = try await client.postFediverse(
                    site, instance: account.address, accountToken: secret.token, collection: c, path: p,
                    text: row.text, visibility: "", author: author)
                return Self.outcome(o.error, made: o.value?.url)
            case .micropub:
                let o = try await client.postMicropub(
                    site, endpoint: account.address.isEmpty ? account.identity : account.address,
                    endpointToken: secret.token, collection: c, path: p, text: row.text, remembered: "",
                    author: author)
                return Self.outcome(o.error, made: o.value?.url)
            case .devto:
                let o = try await client.postDevto(
                    site, key: secret.token, collection: c, path: p, remembered: "", rememberedID: 0, author: author)
                return Self.outcome(o.error, made: o.value?.url)
            }
        } catch {
            return .failed(AppModel.describe(error))
        }
    }

    /// A post's result: posted, or why not. A post made whose link to the entry did not save says so.
    nonisolated static func outcome(_ error: OmasivError?, made url: String?) -> CrossPublishRow.Outcome {
        guard let error else { return .posted(url ?? "") }
        if let url, !url.isEmpty {
            return .failed("Posted at \(url), but the entry was not linked to it: \(AppModel.describe(error))")
        }
        return .failed(AppModel.describe(error))
    }
}
