import OmasivKit
import OmasivSync
import SwiftUI

/// An entry to publish: its draft, and what each destination its collection posts to would send (ADR 0199, 0225).
struct CrossPublishRequest: Identifiable {
    /// The draft to publish; nil when the published entry is only posted.
    let draft: Draft?
    let collection: String
    let path: String
    let title: String
    let previews: [CrossPostPreview]
    /// The draft deletes the entry.
    var isDeletion = false
    /// Why the cross-posts could not be read; the entry can still be published.
    var previewProblem: String?
    /// False posts the published entry without publishing: Post in the sidebar (ADR 0200).
    var publishes: Bool { draft != nil }
    var id: String { (draft?.name ?? "") + previews.map(\.dest).joined() }
}

extension CrossPublishRequest {
    /// What the sheet's button does.
    var summary: String {
        if isDeletion { return "“\(title)” is taken off the site when the host builds it." }
        if !publishes { return "Posts “\(title)” as it is on the site." }
        let goes = "“\(title)” goes on the site when the host builds it."
        return previews.isEmpty ? goes : goes + " Then the posts switched on below go out from the Outbox, in Activity."
    }
}

/// Publish: what to fix first, what changes and the draft's files (ADR 0225), then a row per destination the entry's
/// collection posts to (ADR 0199). The entry publishes first, then the chosen posts go in the Outbox and the sheet closes
/// (ADR 0253).
struct CrossPublishSheet: View {
    let model: AppModel
    let site: Site
    let request: CrossPublishRequest
    let author: (name: String, email: String)
    /// Called when the sheet closes; true when the entry was published.
    let onClose: (Bool) -> Void
    /// Goes to the field that breaks a rule, once the sheet has closed.
    var onFix: ((PublishReview.Fix) -> Void)?

    private enum Phase { case loading, ready, publishing }

    @State private var plan = CrossPublishPlan(previews: [], hasAccount: { _ in false })
    @State private var statuses: [CrossPostDestination: CrossPostStatus] = [:]
    @State private var phase = Phase.loading
    @State private var review: PublishReview?
    @State private var published = false
    @State private var problem: String?
    /// The entry also changed on the site, and a version has to be chosen (ADR 0220).
    @State private var choosing: DraftVersionsRequest?

    var body: some View {
        Form {
            Section {
                Text(request.summary).foregroundStyle(Palette.muted)
                if let why = request.previewProblem { Text(why).foregroundStyle(.orange) }
                if let problem {
                    Text(problem).foregroundStyle(Palette.red)
                }
            }
            .listRowBackground(Palette.sunk)
            if phase == .loading {
                Section { ProgressView().frame(maxWidth: .infinity) }.listRowBackground(Palette.sunk)
            }
            if let review { PublishReviewSections(review: review, onFix: phase == .ready ? onFix : nil) }
            ForEach($plan.rows) { $row in
                rowSection($row)
            }
        }
        .settingsForm()
        #if os(macOS)
            .frame(height: 560)
        #endif
        .formSheet(
            title: request.isDeletion ? "Publish deletion" : request.publishes ? "Publish" : "Post",
            state: FormSheetState(hasInput: phase != .loading, isSaving: phase == .publishing),
            closeTitle: published ? "Close" : "Cancel",
            onClose: { onClose(published) },
            action: FormSheetAction(
                title: request.publishes && !published ? "Publish" : "Post",
                isEnabled: phase == .ready && plan.canPublish && review?.fixes.isEmpty != false,
                isRunning: phase == .publishing
            ) { Task { await run() } }
        )
        .task { await load() }
        .sheet(item: $choosing) { versions in
            DraftVersionsSheet(model: model, site: site, draft: versions.draft, found: versions.found) { outcome in
                // With the draft discarded there is nothing new to post.
                if outcome == .published { Task { await queue() } } else { onClose(true) }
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
            } else if !r.text.isEmpty {
                Text(r.text).textSelection(.enabled).frame(maxWidth: .infinity, alignment: .leading)
            }
            if !r.preview.whole {
                HStack {
                    Text(r.limit > 0 ? "\(r.count) / \(r.limit)" : "\(r.count) characters")
                        .font(.caption.monospacedDigit())
                        .foregroundStyle(r.overBy > 0 ? Palette.red : Palette.muted)
                    if let attached = r.attached {
                        Text(attached).font(.caption).foregroundStyle(Palette.muted)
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
            if r.canChooseEmbed {
                PillSegments(
                    title: "Attach", options: CrossPublishRow.Embed.allCases,
                    label: { $0 == .card ? "Link Card" : r.pictures == 1 ? "1 Picture" : "\(r.pictures) Pictures" },
                    selection: Binding(
                        get: { row.wrappedValue.embed ?? .card },
                        set: {
                            row.wrappedValue.chosenEmbed = $0
                            count(row)
                        })
                )
                .disabled(!r.canTurnOn || phase != .ready)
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
        } else if r.isQueued {
            note("In the Outbox", "Activity shows how it went.", Palette.muted)
        } else if !r.hasAccount {
            note("No account on this device", "Sign in under Settings to post here.", .orange)
        }
        if let blocker = r.blocker {
            Text(blocker).font(.caption).foregroundStyle(Palette.red)
        }
        // A card leaves no picture out.
        if r.on, r.embed != .card || r.pictures == 0 {
            ForEach(r.preview.warnings, id: \.self) { Text($0).font(.caption).foregroundStyle(.orange) }
        }
    }

    private func note(_ title: String, _ detail: String, _ tint: Color) -> some View {
        VStack(alignment: .leading, spacing: 2) {
            Text(title).foregroundStyle(tint)
            Text(detail).font(.caption).foregroundStyle(Palette.muted).textSelection(.enabled)
        }
    }

    /// Sets the text for this entry (nil: the collection's again).
    private func edit(_ row: Binding<CrossPublishRow>, _ text: String?) {
        row.wrappedValue.edited = text
        count(row)
    }

    /// Counts what is sent as the service does.
    private func count(_ row: Binding<CrossPublishRow>) {
        let r = row.wrappedValue
        if r.sentText == r.preview.text {
            row.wrappedValue.count = Int(r.preview.count)
            row.wrappedValue.limit = Int(r.preview.limit)
        } else if let c = try? model.client.crossPostCount(dest: r.preview.dest, text: r.sentText) {
            row.wrappedValue.count = Int(c.count)
            row.wrappedValue.limit = Int(c.limit)
        }
    }

    // MARK: Loading, publishing and posting

    private func load() async {
        await readReview()
        if !request.previews.isEmpty {
            do {
                statuses = try await model.crossPostStatuses(site)
            } catch {
                problem = AppModel.describe(error)
            }
        }
        plan = CrossPublishPlan(previews: request.previews) { d in
            account(d) != nil
        } isQueued: { d in
            guard let job = model.outbox.job(site: site.id, path: request.path, dest: d.rawValue) else { return false }
            return job.isGoingOut || job.state == "posted" || job.state == "unknown"
        }
        for i in plan.rows.indices where plan.rows[i].addsLink { count($plan.rows[i]) }
        if !request.publishes {
            for i in plan.rows.indices { plan.rows[i].on = plan.rows[i].canTurnOn }
        }
        phase = .ready
    }

    /// Reads what the draft changes. Without it the entry can still be published: the core checks the draft again.
    private func readReview() async {
        guard let draft = request.draft else { return }
        do {
            review = try await PublishReview.read(model.client, site, draft: draft.name)
        } catch {
            review = nil
            problem = "The changes could not be read: \(AppModel.describe(error))"
        }
    }

    private func account(_ d: CrossPostDestination) -> SyncedServiceAccount? {
        guard let s = statuses[d], s.on else { return nil }
        return model.crossPostAccount(d, identity: s.settings.identity)
    }

    private func run() async {
        problem = nil
        if !published, let draft = request.draft?.at(review?.tip) {
            phase = .publishing
            do {
                try await model.publishPost(site, draft: draft.name, expectTip: draft.tip, author: author)
            } catch let error as OmasivError where error.versionsToChoose != nil {
                choosing = DraftVersionsRequest(draft: draft, found: error.versionsToChoose ?? [])
                phase = .ready
                return
            } catch {
                // The draft or the site may have changed since the review was read.
                await readReview()
                if let error = error as? OmasivError, ["draftMoved", "rulesFailed"].contains(error.code) {
                    problem = ChangesToPublishSheet.why(error)
                } else {
                    problem = AppModel.describe(error)
                }
                phase = .ready
                return
            }
        }
        await queue()
    }

    /// Puts the chosen posts in the Outbox, once the entry is published. If that fails the sheet stays, to try again.
    private func queue() async {
        published = true
        let items = plan.chosen.map { row in
            OutboxItem(
                site: site.id.uuidString, collection: request.collection, path: request.path, title: request.title,
                dest: row.id, account: statuses[row.destination]?.settings.identity ?? "", text: row.text,
                anyway: row.preview.skipped, embed: row.canChooseEmbed ? row.embed?.rawValue ?? "" : "")
        }
        do {
            if !items.isEmpty { try await model.outbox.add(items, first: true) }
            onClose(true)
        } catch {
            problem = "The posts could not be put in the Outbox: \(AppModel.describe(error))"
            phase = .ready
        }
    }
}
