import OmasivKit
import SwiftUI

/// A post for the main screen to go to, on a site that may not be the open one (ADR 0230).
struct PostToOpen: Equatable {
    let siteID: UUID
    let collection: String
    let path: String
}

/// The words of a copy's review (ADR 0230). The core says what happens; `other` is the name of the site it goes to.
enum SiteCopyText {
    /// What comes along, a line for each kind.
    static func along(_ plan: SiteCopyPlan, other: String) -> [String] {
        var lines: [String] = []
        let named = (plan.hasText ? ["Text"] : []) + plan.fields
        if !named.isEmpty { lines.append(named.formatted(.list(type: .and))) }
        let copied = [count(plan.pictures, "picture"), count(plan.files, "file")].compactMap(\.self)
        if !copied.isEmpty {
            lines.append("\(copied.formatted(.list(type: .and))), copied into \(plan.folder)")
        }
        if plan.linked > 0 {
            lines.append(
                "\(count(plan.linked, "picture or file", "pictures or files") ?? "") not copied, as \(other) has no folder for them. They're loaded from this site.")
        }
        if let links = count(plan.links, "link") { lines.append("\(links) to this site, as full web addresses") }
        if plan.siteMarkup {
            lines.append("The text uses this site's own tags or picture sets, which may not work on \(other). Check them in the draft.")
        }
        return lines
    }

    private static func count(_ n: Int64, _ one: String, _ many: String? = nil) -> String? {
        n == 0 ? nil : "\(n) \(n == 1 ? one : many ?? one + "s")"
    }

    /// Why a field is left out.
    static func leftOut(_ note: SiteCopyNote, other: String) -> String {
        switch note.code {
        case "noField": "\(other) has no such field here."
        case "noOption": "\(other) doesn't offer this choice."
        case "relation": "It points at something on this site."
        case "nested": "Grouped fields aren't copied."
        case "ownAddress": "The copy has its own address."
        default: "\(other)'s field holds another kind of value."
        }
    }

    /// What stops the copy, and what to do about it.
    static func blocker(_ note: SiteCopyNote, site: String, other: String) -> String {
        let place = note.field == "body" || note.field.isEmpty ? "The text" : note.label
        return switch note.code {
        case "format": "Posts can't be added to this collection of \(other) from the app."
        case "readOnly": "This post can only be read in the app, so it can't be copied."
        case "missing": "\(place) uses \(note.detail), which isn't on \(site)."
        case "address":
            "\(place) uses \(note.detail), which needs \(site)'s live address. Add it in the site's settings, under General."
        case "draft": "\(note.detail) isn't published yet, and \(other) has no folder to copy it to."
        case "size":
            note.detail.isEmpty
                ? "The pictures and files are over 100 MB together." : "\(note.detail) is over 20 MB."
        default: "The full web address of \(note.detail) can't be worked out."
        }
    }

    /// The collection to start with: the one of the same name, else the first.
    static func collection(like name: String, in names: [String]) -> String {
        names.contains(name) ? name : names.first ?? ""
    }
}

/// Copies a post to another of the user's sites (ADR 0230): where to, under what name, and what comes along. The copy is a
/// draft there, which opens; this post isn't changed.
struct CopyToSiteSheet: View {
    let model: AppModel
    let site: Site
    let entry: Entry
    let draft: PostDraft
    /// The copy was made. The sheet closes next.
    let onCopied: (PostToOpen) -> Void

    @Environment(\.dismiss) private var dismiss
    @State private var other: UUID
    @State private var collections: [OmasivKit.Collection] = []
    @State private var target = ""
    @State private var name: String
    @State private var plan: SiteCopyPlan?
    @State private var problem: String?
    @State private var busy = false
    /// Counts the reviews asked for again, after a site changed.
    @State private var round = 0
    @State private var reviewed = 0
    private let startingName: String

    init(
        model: AppModel, site: Site, entry: Entry, draft: PostDraft, onCopied: @escaping (PostToOpen) -> Void
    ) {
        self.model = model
        self.site = site
        self.entry = entry
        self.draft = draft
        self.onCopied = onCopied
        startingName = PostNameSheet.startingName(.rename, slug: draft.entry.slug, path: draft.path)
        _name = State(initialValue: startingName)
        _other = State(initialValue: model.sites.first { $0.id != site.id }?.id ?? site.id)
    }

    private var others: [Site] { model.sites.filter { $0.id != site.id } }
    private var otherSite: Site? { others.first { $0.id == other } }
    private var otherName: String { otherSite?.name ?? "" }

    /// What a review is of; another one starts a new review.
    private struct Choice: Hashable {
        let site: UUID
        let collection: String
        let round: Int
    }

    private var canCopy: Bool { plan?.blockers.isEmpty == true && !PostDraft.slug(name).isEmpty }

    var body: some View {
        Form {
            Group {
                Section {
                    Picker("Site", selection: $other) {
                        ForEach(others) { Text($0.name).tag($0.id) }
                    }
                    if !collections.isEmpty {
                        Picker("Collection", selection: $target) {
                            ForEach(collections, id: \.name) { Text($0.label.isEmpty ? $0.name : $0.label).tag($0.name) }
                        }
                    }
                    TextField("Name", text: $name)
                        .autocorrectionDisabled()
                        #if os(iOS)
                            .textInputAutocapitalization(.never)
                        #endif
                } footer: {
                    Text("The copy is a draft on \(otherName). This post isn't changed, and later edits to one don't reach the other.")
                        .foregroundStyle(Palette.muted)
                }
                if let plan { review(plan) } else if problem == nil { ProgressView().frame(maxWidth: .infinity) }
                if let problem { Section { StatusNote(text: problem, isProblem: true) } }
            }
            .listRowBackground(Palette.sunk)
        }
        .settingsForm()
        #if os(macOS)
            .frame(height: 460)
        #endif
        .disabled(busy)
        .formSheet(
            title: "Copy to Another Site", state: FormSheetState(hasInput: name != startingName, isSaving: busy),
            action: FormSheetAction(title: "Copy", isEnabled: canCopy, isRunning: busy) { Task { await copy() } })
        .task(id: other) { await loadCollections() }
        .task(id: Choice(site: other, collection: target, round: round)) { await prepare() }
    }

    @ViewBuilder
    private func review(_ plan: SiteCopyPlan) -> some View {
        if !plan.blockers.isEmpty {
            Section("Can't Be Copied Yet") {
                ForEach(plan.blockers.indices, id: \.self) { i in
                    StatusNote(
                        text: SiteCopyText.blocker(plan.blockers[i], site: site.name, other: otherName), isProblem: true)
                }
            }
        }
        Section("Comes Along") {
            ForEach(SiteCopyText.along(plan, other: otherName), id: \.self) { Text($0).foregroundStyle(Palette.text) }
        }
        if !plan.leftOut.isEmpty {
            Section("Left Out") {
                ForEach(plan.leftOut, id: \.field) { note in
                    VStack(alignment: .leading, spacing: 2) {
                        Text(note.label).foregroundStyle(Palette.text)
                        Text(SiteCopyText.leftOut(note, other: otherName)).font(.footnote).foregroundStyle(Palette.muted)
                    }
                    .accessibilityElement(children: .combine)
                }
            }
        }
    }

    private func loadCollections() async {
        guard let otherSite else { return }
        (collections, target, plan, problem) = ([], "", nil, nil)
        do {
            let found = try await model.client.collections(otherSite)
            guard !Task.isCancelled else { return }
            collections = found
            target = SiteCopyText.collection(like: entry.ref.collection, in: found.map(\.name))
            if found.isEmpty { problem = "\(otherSite.name) has no collections yet." }
        } catch {
            if !Task.isCancelled { problem = AppModel.describe(error) }
        }
    }

    private func prepare() async {
        guard let otherSite, !target.isEmpty else { return }
        plan = nil
        // A review asked for again keeps the reason on screen.
        if reviewed == round { problem = nil }
        reviewed = round
        do {
            // The copy is of what is saved, so it would miss what could not be.
            await draft.settle()
            guard !draft.hasUnsaved else {
                throw OmasivError(code: "invalid", message: "The post has changes that aren't saved. Save them first.")
            }
            let found = try await model.client.reviewCopy(
                of: draft.path, in: entry.ref.collection, from: site, to: otherSite, collection: target)
            if !Task.isCancelled { plan = found }
        } catch {
            if !Task.isCancelled { problem = AppModel.describe(error) }
        }
    }

    private func copy() async {
        guard !busy, let otherSite, let plan else { return }
        busy = true
        problem = nil
        defer { busy = false }
        do {
            let saved = try await model.client.copyEntry(
                draft.path, in: entry.ref.collection, from: site, to: otherSite, collection: target, plan: plan,
                name: PostDraft.slug(name), author: SitePostView.author(of: otherSite, in: model))
            onCopied(PostToOpen(siteID: otherSite.id, collection: target, path: saved.path))
            dismiss()
        } catch let error as OmasivError where error.code == "stale" {
            problem = "One of the sites changed. This is what the copy does now."
            round += 1
        } catch {
            problem = AppModel.describe(error)
        }
    }
}
