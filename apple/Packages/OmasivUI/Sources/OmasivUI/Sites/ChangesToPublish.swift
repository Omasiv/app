import OmasivKit
import SwiftUI

/// A post opened from Changes to publish to fix a field rule (ADR 0226), and the page it opened over.
struct PostToFix: Hashable {
    let siteID: UUID
    let page: String
    let path: String
    /// Starts in the fields: the rule is about one of them, not the text.
    var inFields = false

    init(siteID: UUID, page: String, path: String, inFields: Bool = false) {
        self.siteID = siteID
        self.page = page
        self.path = path
        self.inFields = inFields
    }

    init(_ fix: PublishReview.Fix, siteID: UUID, page: String) {
        self.init(siteID: siteID, page: page, path: fix.path, inFields: fix.field != "body")
    }
}

extension View {
    /// The site's waiting drafts, as a pill in the page's toolbar (ADR 0212): "3 changes to publish". It opens
    /// ChangesToPublishSheet, and shows nothing when no draft waits. It reads the drafts when it appears, when the page
    /// changes and whenever the app saves, publishes or discards one. A post to fix is pushed over the page (ADR 0226), so
    /// this goes on the root of a navigation stack.
    /// - Parameter page: the page on screen: the drafts are read again when it changes.
    func changesToPublish(model: AppModel, site: Site, page: String, fixing: Binding<PostToFix?>) -> some View {
        modifier(ChangesToPublishModifier(model: model, site: site, page: page, fixing: fixing))
    }
}

private struct ChangesToPublishModifier: ViewModifier {
    let model: AppModel
    let site: Site
    let page: String
    /// Kept above the stacks, which are built again when the Duo folds.
    @Binding var fixing: PostToFix?
    @Environment(\.postSidebar) private var postSidebar

    /// Only this page's post: the other tabs have the same binding.
    private var here: Binding<PostToFix?> {
        Binding(
            get: { fixing?.siteID == site.id && fixing?.page == page ? fixing : nil }, set: { fixing = $0 })
    }

    func body(content: Content) -> some View {
        content
            .toolbar {
                ToolbarItem(placement: .primaryAction) {
                    ChangesToPublishPill(model: model, site: site, page: page) {
                        fixing = PostToFix($0, siteID: site.id, page: page)
                    }
                }
            }
            .navigationDestination(item: here) { post in
                SitePostView(
                    model: model, siteID: site.id.uuidString, path: post.path, address: "",
                    onOpenPost: { fixing = PostToFix(siteID: site.id, page: page, path: $0) },
                    startsInFields: post.inFields
                )
                .id(post.path)
                // A pushed page does not get the split view's values here, so the post's sidebar action is passed on.
                .environment(\.postSidebar, postSidebar)
                .background(Palette.page.ignoresSafeArea())
            }
    }
}

private struct ChangesToPublishPill: View {
    let model: AppModel
    let site: Site
    let page: String
    let onFix: (PublishReview.Fix) -> Void

    /// The problem whose post opens once the sheet has closed.
    @State private var fix: PublishReview.Fix?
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
        .sheet(
            isPresented: $showing,
            onDismiss: {
                guard let found = fix else { return }
                fix = nil
                onFix(found)
            }
        ) {
            ChangesToPublishSheet(model: model, site: site) {
                fix = $0
                showing = false
            }
        }
    }

    private func load() async {
        drafts = (try? await model.client.drafts(site)) ?? []
    }
}

/// The site's waiting drafts (ADR 0212). The ticked ones are published in one push, one commit each; a draft that holds
/// the batch back is named. A change opens in the same sheet as its review, to publish or discard alone (ADR 0225).
struct ChangesToPublishSheet: View {
    let model: AppModel
    let site: Site
    /// Opens the post of a broken rule, once the sheet has closed.
    let onFix: (PublishReview.Fix) -> Void

    @Environment(\.dismiss) private var dismiss
    @State private var drafts: [Draft]?
    /// The names of the drafts the person left out.
    @State private var skipped: Set<String> = []
    @State private var viewing: Draft?
    @State private var review: PublishReview?
    /// The draft being published or discarded, or "*" for several.
    @State private var running: String?
    @State private var problem: String?
    @State private var discardingAll = false
    /// The draft whose Discard was chosen, until the person confirms.
    @State private var discarding: Draft?
    /// The draft that held a publish back because its file also changed on the site, with the versions (ADR 0220).
    @State private var blocked: DraftVersionsRequest?
    @State private var choosing: DraftVersionsRequest?

    private var chosen: [Draft] { Self.chosen(drafts ?? [], without: skipped) }

    var body: some View {
        Form {
            if let problem {
                Section {
                    Text(problem).foregroundStyle(Palette.red)
                    if let blocked { Button("Choose Versions") { choosing = blocked }.pillStyle() }
                }
                .listRowBackground(Palette.sunk)
            }
            if let viewing {
                one(viewing)
            } else if let drafts {
                list(drafts)
            } else if problem == nil {
                ProgressView().frame(maxWidth: .infinity)
            }
        }
        .settingsForm()
        .disabled(running != nil)
        #if os(macOS)
            .frame(height: 480)
        #endif
        .formSheet(
            title: viewing.map { Self.title($0.name) } ?? "Changes to publish",
            state: FormSheetState(isSaving: running != nil), closeTitle: viewing == nil ? "Done" : "Changes",
            onClose: { if viewing == nil { dismiss() } else { showList() } }, action: action)
        .task { await load() }
        .task(id: viewing) { await open() }
        .sheet(item: $choosing) { request in
            DraftVersionsSheet(model: model, site: site, draft: request.draft, found: request.found) { _ in
                showList()
                Task { await loadOrLeave() }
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

    // MARK: The list

    @ViewBuilder
    private func list(_ drafts: [Draft]) -> some View {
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
                    "The ticked changes go in one push, each as its own commit. If one can't go, none do; untick it or open it."
                )
            }
            .listRowBackground(Palette.sunk)
            Section {
                Button("Discard All…", role: .destructive) { discardingAll = true }
                    .pillStyle()
            }
            .listRowBackground(Color.clear)
        }
    }

    private func row(_ d: Draft) -> some View {
        let isChosen = !skipped.contains(d.name)
        return HStack(spacing: 12) {
            Button {
                if isChosen { skipped.insert(d.name) } else { skipped.remove(d.name) }
            } label: {
                Image(systemName: isChosen ? "checkmark.circle.fill" : "circle")
                    .font(.title3)
                    .foregroundStyle(isChosen ? Palette.accent : Palette.muted)
                    .frame(minWidth: 28, minHeight: 44)
                    .contentShape(Rectangle())
            }
            .accessibilityLabel("Publish \(Self.title(d.name))")
            .accessibilityAddTraits(isChosen ? .isSelected : [])
            Button {
                problem = nil
                blocked = nil
                viewing = d
            } label: {
                HStack(spacing: 12) {
                    VStack(alignment: .leading, spacing: 2) {
                        Text(Self.title(d.name)).foregroundStyle(Palette.text)
                        Text(Self.detail(d)).font(.caption).foregroundStyle(Palette.muted)
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                    Image(systemName: "chevron.forward")
                        .font(.footnote.weight(.semibold))
                        .foregroundStyle(Palette.muted)
                        .accessibilityHidden(true)
                }
                .contentShape(Rectangle())
            }
            .accessibilityHint("Shows what changes")
        }
        .buttonStyle(.plain)
    }

    // MARK: One change

    @ViewBuilder
    private func one(_ d: Draft) -> some View {
        if let review {
            PublishReviewSections(review: review, onFix: onFix)
        } else if problem == nil {
            ProgressView().frame(maxWidth: .infinity)
        }
        Section {
            Button("Discard…", role: .destructive) { discarding = d }
                .pillStyle()
        }
        .listRowBackground(Color.clear)
    }

    private var action: FormSheetAction? {
        if let viewing {
            return FormSheetAction(
                title: "Publish", isEnabled: review?.fixes.isEmpty ?? (problem != nil), isRunning: running != nil
            ) { Task { await publish([viewing.at(review?.tip)]) } }
        }
        guard let drafts, !drafts.isEmpty else { return nil }
        return FormSheetAction(
            title: Self.publishTitle(chosen.count, of: drafts.count), isEnabled: !chosen.isEmpty, isRunning: running != nil
        ) { Task { await publish(chosen) } }
    }

    private func showList() {
        viewing = nil
        problem = nil
        blocked = nil
    }

    private func open() async {
        review = nil
        guard let viewing else { return }
        do {
            let found = try await PublishReview.read(model.client, site, draft: viewing.name)
            if !Task.isCancelled { review = found }
        } catch {
            if !Task.isCancelled { problem = AppModel.describe(error) }
        }
    }

    nonisolated static func chosen(_ drafts: [Draft], without skipped: Set<String>) -> [Draft] {
        drafts.filter { !skipped.contains($0.name) }
    }

    /// "Publish All", or "Publish 2" once some are left out.
    nonisolated static func publishTitle(_ n: Int, of total: Int) -> String {
        n == 0 || total == 1 ? "Publish" : n == total ? "Publish All" : "Publish \(n)"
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
        if isFile(name) { return SiteGeneralSettings.draftTitle(name).replacingOccurrences(of: "-", with: " ").capitalizedFirst }
        return isMediaDetails(name) ? "Alt text" : SiteGeneralSettings.draftTitle(name)
    }

    /// A draft of a media file's alt text (ADR 0224). The core names it by a hash of the file.
    nonisolated private static func isMediaDetails(_ name: String) -> Bool {
        name.wholeMatch(of: /media\/[0-9a-f]{64}/) != nil
    }

    /// A draft of a single file (ADR 0248).
    nonisolated private static func isFile(_ name: String) -> Bool { name.hasPrefix("_files/") }

    /// The collection, or for settings and single files the files the draft changes.
    nonisolated static func detail(_ d: Draft) -> String {
        if d.name.hasPrefix("site-files/") || isFile(d.name) { return d.touched.joined(separator: ", ") }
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

    /// Reads the drafts again, and closes the sheet when none is left.
    private func loadOrLeave() async {
        await load()
        if drafts?.isEmpty == true { dismiss() }
    }

    private func publish(_ batch: [Draft]) async {
        guard let first = batch.first else { return }
        running = batch.count == 1 ? first.name : "*"
        problem = nil
        blocked = nil
        defer { running = nil }
        do {
            try await model.publishBatch(site, drafts: batch, author: SitePostView.author(of: site, in: model))
            showList()
            await loadOrLeave()
        } catch let error as OmasivError {
            await load()
            // The draft may have changed since its review was read.
            if viewing != nil { await open() }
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
            showList()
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
