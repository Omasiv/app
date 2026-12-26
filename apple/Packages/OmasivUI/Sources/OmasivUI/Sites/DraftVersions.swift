import OmasivKit
import SwiftUI

/// The versions chosen so far for the files changed on both sides (ADR 0220).
struct VersionPicks: Equatable {
    struct Row: Equatable, Identifiable {
        let draft: String
        var file: PathChoice
        /// Nil until one is chosen.
        var keepsMine: Bool?
        var id: String { draft + "\n" + file.path }
    }

    private(set) var rows: [Row] = []

    init(_ found: [DraftDetail]) { take(found) }

    /// Takes the files the core asks about. One it asks about again changed since it was shown, so its choice is dropped;
    /// the choices about the other files stay.
    mutating func take(_ found: [DraftDetail]) {
        for d in found {
            for file in d.paths {
                let row = Row(draft: d.draft, file: file)
                if let i = rows.firstIndex(where: { $0.id == row.id }) { rows[i] = row } else { rows.append(row) }
            }
        }
    }

    mutating func choose(_ id: String, mine: Bool) {
        guard let i = rows.firstIndex(where: { $0.id == id }) else { return }
        rows[i].keepsMine = mine
    }

    var hasChoice: Bool { rows.contains { $0.keepsMine != nil } }
    var isComplete: Bool { !rows.isEmpty && rows.allSatisfy { $0.keepsMine != nil } }

    /// The choices as the core takes them: by draft, then by path.
    var choices: [String: [String: VersionChoice]] {
        var out: [String: [String: VersionChoice]] = [:]
        for r in rows {
            guard let mine = r.keepsMine else { continue }
            out[r.draft, default: [:]][r.file.path] = VersionChoice(side: mine ? "mine" : "theirs", token: r.file.token)
        }
        return out
    }

    /// Whether nothing of the draft is kept: publishing it would commit nothing, so it is discarded.
    func keepsNothing(of draft: Draft) -> Bool {
        !draft.touched.isEmpty
            && draft.touched.allSatisfy { path in
                rows.contains { $0.draft == draft.name && $0.file.path == path && $0.keepsMine == false }
            }
    }

    /// Where a version differs from the other, or what it is when it has no text.
    static func excerpt(_ version: PathVersion, other: PathVersion) -> String {
        if version.exists, version.binary {
            return "Not a text file, \(Int64(version.size).formatted(.byteCount(style: .file)))"
        }
        return ConflictExcerpt.text(version.text, isDeleted: !version.exists, other: other.text)
    }
}

/// A draft whose publish needs a choice, with the versions to choose from.
struct DraftVersionsRequest: Identifiable {
    let draft: Draft
    let found: [DraftDetail]
    var id: String { draft.name }
}

/// Asks which version to keep of each file that changed on both sides, then publishes the draft or syncs the site
/// (ADR 0220). It is the Library's sheet (RepositoryConflictForm) for a site.
struct DraftVersionsSheet: View {
    enum Outcome { case published, discarded, synced }

    let model: AppModel
    let site: Site
    /// The draft to publish; nil when a sync asks.
    let draft: Draft?
    let onDone: (Outcome) -> Void

    @Environment(\.dismiss) private var dismiss
    @State private var picks: VersionPicks
    @State private var problem: String?
    @State private var busy = false

    init(
        model: AppModel, site: Site, draft: Draft?, found: [DraftDetail], onDone: @escaping (Outcome) -> Void = { _ in }
    ) {
        self.model = model
        self.site = site
        self.draft = draft
        self.onDone = onDone
        _picks = State(initialValue: VersionPicks(found))
    }

    /// Every file keeps the published version.
    private var discards: Bool { draft.map { picks.keepsNothing(of: $0) } ?? false }

    var body: some View {
        Form {
            Section {
                Text(
                    draft == nil
                        ? "These were changed here and on another device. Choose which to keep."
                        : "These changed on the site since your draft was started. Choose which to keep."
                )
                .foregroundStyle(Palette.muted)
                if let problem { Text(problem).foregroundStyle(Palette.red) }
            }
            .listRowBackground(Palette.sunk)
            ForEach(picks.rows) { row in
                Section {
                    version(row, mine: true)
                    version(row, mine: false)
                } header: {
                    Text(row.file.path).textCase(nil)
                }
                .listRowBackground(Palette.sunk)
                .disabled(busy)
            }
            if discards {
                Section {
                    Text("Nothing of your draft is kept, so it is discarded and the site stays as it is.")
                        .foregroundStyle(Palette.muted)
                }
                .listRowBackground(Palette.sunk)
            }
        }
        .settingsForm()
        #if os(macOS)
            .frame(minWidth: 460, minHeight: 420)
        #endif
        .formSheet(
            title: "Choose versions", state: FormSheetState(hasInput: picks.hasChoice, isSaving: busy),
            action: FormSheetAction(
                title: draft == nil ? "Sync" : discards ? "Discard" : "Publish", isEnabled: picks.isComplete, isRunning: busy
            ) { Task { await finish() } })
    }

    private func version(_ row: VersionPicks.Row, mine: Bool) -> some View {
        let file = row.file
        return VersionButton(
            title: draft == nil ? (mine ? "This device" : "Other device") : (mine ? "Your draft" : "Published site"),
            excerpt: mine
                ? VersionPicks.excerpt(file.mine, other: file.theirs) : VersionPicks.excerpt(file.theirs, other: file.mine),
            isChosen: row.keepsMine == mine
        ) { picks.choose(row.id, mine: mine) }
    }

    private func finish() async {
        busy = true
        problem = nil
        defer { busy = false }
        guard let draft else { return await sync() }
        do {
            if discards {
                try await model.client.discardDraft(site, draft: draft.name)
                close(.discarded)
            } else {
                try await model.publishPost(
                    site, draft: draft.name, expectTip: draft.tip, author: SitePostView.author(of: site, in: model),
                    resolve: picks.choices[draft.name] ?? [:])
                close(.published)
            }
        } catch let error as OmasivError where error.versionsToChoose != nil {
            again(error.versionsToChoose ?? [])
        } catch let error as OmasivError where error.code == "draftMoved" || error.code == "rulesFailed" {
            problem = ChangesToPublishSheet.why(error)
        } catch {
            problem = AppModel.describe(error)
        }
    }

    private func sync() async {
        await model.syncSite(site, choices: picks.choices)
        let state = model.siteSyncs[site.id] ?? SiteSync()
        if let failed = state.problem {
            problem = failed
        } else if !state.clashes.isEmpty {
            again(state.clashes)
        } else {
            close(.synced)
        }
    }

    private func again(_ found: [DraftDetail]) {
        picks.take(found)
        problem = "Something changed since these were shown. Choose again."
    }

    private func close(_ outcome: Outcome) {
        onDone(outcome)
        dismiss()
    }
}
