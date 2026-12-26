import OmasivKit
import SwiftUI

/// The site's waiting drafts, as a pill in its toolbar (ADR 0212): "3 to publish". It opens ChangesToPublishSheet, and
/// shows nothing when no draft waits. It reads the drafts when it appears, when the page changes and whenever the
/// app saves, publishes or discards one.
struct ChangesToPublishItem: ToolbarContent {
    let model: AppModel
    let site: Site
    /// The page on screen: the drafts are read again when it changes.
    var page: String = ""

    var body: some ToolbarContent {
        ToolbarItem(placement: .primaryAction) {
            ChangesToPublishPill(model: model, site: site, page: page)
        }
    }
}

private struct ChangesToPublishPill: View {
    let model: AppModel
    let site: Site
    let page: String

    @State private var drafts: [Draft] = []
    @State private var showing = false

    var body: some View {
        Group {
            if !drafts.isEmpty {
                Button {
                    showing = true
                } label: {
                    Label(ChangesToPublishSheet.pillTitle(drafts.count), systemImage: "arrow.up.circle")
                        .labelStyle(.titleAndIcon)
                }
                .help("Publish the site's waiting changes")
            }
        }
        .task(id: "\(site.id)|\(page)") { await load() }
        .onReceive(
            NotificationCenter.default.publisher(for: SiteClient.draftsChangedNotification).receive(on: RunLoop.main)
        ) { note in
            let id = note.object as? UUID
            if id == nil || id == site.id { Task { await load() } }
        }
        .sheet(isPresented: $showing) {
            ChangesToPublishSheet(model: model, site: site)
        }
    }

    private func load() async {
        drafts = (try? await model.client.drafts(site)) ?? []
    }
}

/// The site's waiting drafts, each to publish or discard alone, or all at once (ADR 0212). Publish All sends them in
/// one push, one commit each; a draft that holds the batch back is named, to publish alone.
struct ChangesToPublishSheet: View {
    let model: AppModel
    let site: Site

    @Environment(\.dismiss) private var dismiss
    @State private var drafts: [Draft]?
    /// The draft being published or discarded, or "*" for all of them.
    @State private var running: String?
    @State private var problem: String?
    @State private var discardingAll = false
    /// The draft whose Discard was chosen, until the person confirms.
    @State private var discarding: Draft?
    /// The draft that held a publish back because its file also changed on the site, with the versions (ADR 0220).
    @State private var blocked: DraftVersionsRequest?
    @State private var choosing: DraftVersionsRequest?

    var body: some View {
        Form {
            if let drafts {
                if drafts.isEmpty {
                    Section {
                        Text("Everything is published.").foregroundStyle(Palette.muted)
                    }
                    .listRowBackground(Palette.sunk)
                } else {
                    Section {
                        ForEach(drafts, id: \.name) { row($0) }
                    } header: {
                        Text(Self.pillTitle(drafts.count).capitalizedFirst)
                    } footer: {
                        Text(
                            "Publish All sends every change in one push, each as its own commit. If one can't go, none do; publish that one alone."
                        )
                    }
                    .listRowBackground(Palette.sunk)
                    Section {
                        HStack(spacing: 8) {
                            Button("Discard All…", role: .destructive) { discardingAll = true }
                                .pillStyle()
                            Spacer()
                            Button(running == "*" ? "Publishing…" : "Publish All") { Task { await publishAll() } }
                                .prominentPillStyle()
                        }
                        .disabled(running != nil)
                    }
                    .listRowBackground(Color.clear)
                }
            } else if problem == nil {
                ProgressView().frame(maxWidth: .infinity)
            }
            if let problem {
                Section { Text(problem).foregroundStyle(Palette.red) }.listRowBackground(Palette.sunk)
            }
        }
        .settingsForm()
        #if os(macOS)
            .frame(minWidth: 420, minHeight: 320)
        #endif
        .formSheet(title: "Changes to publish", state: FormSheetState(isSaving: running != nil), closeTitle: "Done")
        .task { await load() }
        .sheet(item: $choosing) { request in
            DraftVersionsSheet(model: model, site: site, draft: request.draft, found: request.found) { _ in
                blocked = nil
                Task {
                    await load()
                    if drafts?.isEmpty == true { dismiss() }
                }
            }
        }
        .confirmationDialog(
            "Discard every waiting change?", isPresented: $discardingAll, titleVisibility: .visible
        ) {
            Button("Discard All", role: .destructive) { Task { await discardAll() } }
            Button("Cancel", role: .cancel) {}
        } message: {
            Text("The changes are deleted here and on the host. Nothing published changes.")
        }
        .alert(
            "Discard “\(discarding.map { Self.title($0.name) } ?? "")”?",
            isPresented: Binding(get: { discarding != nil }, set: { if !$0 { discarding = nil } }),
            presenting: discarding
        ) { d in
            Button("Discard", role: .destructive) { Task { await discard(d) } }
            Button("Cancel", role: .cancel) {}
        } message: { _ in
            Text("Its changes are deleted for every device. Nothing published changes.")
        }
    }

    private func row(_ d: Draft) -> some View {
        RowWithActions {
            VStack(alignment: .leading, spacing: 2) {
                Text(Self.title(d.name))
                Text(Self.detail(d)).font(.caption).foregroundStyle(Palette.muted)
            }
        } actions: {
            Button("Discard…", role: .destructive) { discarding = d }
                .disabled(running != nil)
            if let blocked, blocked.draft == d {
                Button("Choose Versions") { choosing = blocked }.disabled(running != nil)
            } else {
                Button(running == d.name ? "Publishing…" : "Publish") { Task { await publish([d]) } }
                    .disabled(running != nil)
            }
        }
    }

    /// "1 change to publish", "3 changes to publish".
    nonisolated static func pillTitle(_ n: Int) -> String {
        n == 1 ? "1 change to publish" : "\(n) changes to publish"
    }

    /// A draft as the person knows it: a settings page's name, or the post's slug.
    nonisolated static func title(_ name: String) -> String {
        if let page = name.split(separator: "/", maxSplits: 1).last, name.hasPrefix("site-files/") {
            return page.replacingOccurrences(of: "-", with: " ").capitalizedFirst + " settings"
        }
        return isMediaDetails(name) ? "Alt text" : SiteGeneralSettings.draftTitle(name)
    }

    /// A draft of a media file's alt text (ADR 0224). The core names it by a hash of the file.
    nonisolated private static func isMediaDetails(_ name: String) -> Bool {
        name.wholeMatch(of: /media\/[0-9a-f]{64}/) != nil
    }

    /// The collection, or for settings the files the draft changes.
    nonisolated static func detail(_ d: Draft) -> String {
        if d.name.hasPrefix("site-files/") { return d.touched.joined(separator: ", ") }
        if isMediaDetails(d.name) { return "A file in Media" }
        let collection = d.name.split(separator: "/").first.map(String.init) ?? ""
        return d.touched.count > 1 ? "\(collection) · \(d.touched.count) files" : collection
    }

    private func load() async {
        do {
            drafts = try await model.client.drafts(site)
            problem = nil
        } catch {
            problem = AppModel.describe(error)
        }
    }

    private func publishAll() async {
        guard let drafts, !drafts.isEmpty else { return }
        await publish(drafts, key: "*")
    }

    private func publish(_ batch: [Draft], key: String? = nil) async {
        running = key ?? batch.first?.name
        problem = nil
        blocked = nil
        defer { running = nil }
        do {
            try await model.publishBatch(site, drafts: batch, author: SitePostView.author(of: site, in: model))
            await load()
            if drafts?.isEmpty == true { dismiss() }
        } catch let error as OmasivError {
            await load()
            if let request = Self.versions(error, in: batch) {
                blocked = request
                // Published alone, it can be chosen at once. A batch names it first.
                if batch.count == 1 { choosing = request }
            }
            problem = Self.why(error, alone: blocked == nil)
        } catch {
            problem = AppModel.describe(error)
        }
    }

    /// The versions to choose from when the error is a file that also changed on the site. Nil when the file clashes with
    /// another draft of the batch, whose version is not on the site yet.
    nonisolated static func versions(_ error: OmasivError, in batch: [Draft]) -> DraftVersionsRequest? {
        guard error.code == "conflict", let found = error.versionsToChoose, let draft = batch.first(where: { $0.name == error.draft })
        else { return nil }
        let others = Set(batch.filter { $0.name != draft.name }.flatMap(\.touched))
        guard !found.flatMap(\.paths).contains(where: { others.contains($0.path) }) else { return nil }
        return DraftVersionsRequest(draft: draft, found: found)
    }

    /// Why a publish didn't go, naming the change that held it back.
    /// - Parameter alone: the change clashes with another one that waits, not with the site.
    static func why(_ error: OmasivError, alone: Bool = false) -> String {
        let who = error.draft.isEmpty ? "" : "“\(title(error.draft))” "
        switch error.code {
        case "conflict":
            return alone
                ? "\(who)changes the same file as another change here. Publish them one at a time."
                : "\(who)changes a file that also changed on the site. Choose a version to publish it."
        case "draftMoved":
            return "\(who)changed while publishing. Nothing was published; try again."
        case "rulesFailed":
            return "\(who)has fields that break the collection's rules. Open it to fix them."
        default:
            return AppModel.describe(error)
        }
    }

    private func discard(_ d: Draft) async {
        running = d.name
        defer { running = nil }
        do {
            try await model.client.discardDraft(site, draft: d.name)
        } catch {
            problem = AppModel.describe(error)
        }
        await load()
    }

    private func discardAll() async {
        guard let drafts else { return }
        running = "*"
        defer { running = nil }
        for d in drafts {
            do {
                try await model.client.discardDraft(site, draft: d.name)
            } catch {
                problem = AppModel.describe(error)
                break
            }
        }
        await load()
        if self.drafts?.isEmpty == true { dismiss() }
    }
}

extension String {
    /// The string with its first letter in capitals.
    fileprivate var capitalizedFirst: String { prefix(1).uppercased() + dropFirst() }
}
