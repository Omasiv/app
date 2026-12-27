import OmasivKit
import SwiftUI

/// The sidebar while a post is open on the Mac and the iPad, as Craft's document sidebar is (ADR 0185): the post's title,
/// state and last save, a switch between its outline, checklist and links, and the chosen one below.
struct PostSidebar: View {
    @Bindable var panel: PostPanel
    /// Called after a heading or a link is chosen and the text moves to it: the phone's sheet closes so the text shows.
    var onJump: () -> Void = {}
    /// In the phone's sheet: the lists have the settings' look, not the sidebar's (ADR 0214).
    var isSheet = false

    /// A row's fill in the sheet; the sidebar's rows keep the system's.
    private var rowFill: Color? { isSheet ? Palette.sunk : nil }
    /// The item of a map being read, over the post.
    @State private var reading: MapItemToRead?
    @Environment(\.openURL) private var openURL

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            header
                .padding(.horizontal, 16)
                .padding(.top, 8)
                .padding(.bottom, 12)
            PillSegments(
                title: "View", options: panel.views(inSheet: isSheet), label: \.rawValue, selection: $panel.view,
                symbol: \.symbol)
                .frame(maxWidth: .infinity)
                .padding(.horizontal, 12)
                .padding(.bottom, 8)
            Group {
                switch panel.view {
                case .outline: outline
                case .checklist: checklist
                case .links: links
                case .map: map
                case .posted:
                    if panel.showsConversation, let conversation = panel.conversation, let model = panel.model {
                        ConversationView(conversation: conversation, model: model, rowFill: rowFill) {
                            panel.showsConversation = false
                        }
                        // Another post's, so nothing of the last one's stays.
                        .id(ObjectIdentifier(conversation))
                    } else {
                        posted
                    }
                case .fields: if let draft = panel.draft { PostFieldsView(draft: draft, pictures: panel.pictures, choices: panel.choices) }
                }
            }
            .modifier(SheetLists(isOn: isSheet))
        }
        .background(Palette.page.opacity(isSheet ? 1 : 0.001))
        .sheet(item: $reading) { item in
            if let model = panel.model { MapItemSheet(model: model, item: item) }
        }
    }

    private var header: some View {
        VStack(alignment: .leading, spacing: 4) {
            Text(panel.title)
                .font(.headline)
                .foregroundStyle(Palette.text)
                .lineLimit(2)
            HStack(spacing: 6) {
                EntryBadge(badge: badge)
                Text(saved).font(.footnote).foregroundStyle(Palette.muted)
            }
        }
    }

    private var badge: EntryRow.Badge? {
        if panel.entry?.pending == "delete" { return .deleting }
        guard let draft = panel.draft else { return nil }
        if draft.isNew { return .new }
        return draft.entry.source == "draft" || draft.savedAt != nil ? .draft : nil
    }

    private var saved: String {
        guard let draft = panel.draft else { return panel.entry?.readOnly == true ? "Read-only" : "Published" }
        switch draft.state {
        case .saving: return "Saving…"
        case .unsaved: return draft.isNew && !draft.canCreate ? "Give it a title to save it" : "Not saved yet"
        case .refused: return "Not saved"
        case .saved:
            if let at = draft.savedAt { return "Saved \(at.formatted(date: .omitted, time: .shortened))" }
            return draft.entry.source == "draft" ? "Draft" : "Published"
        }
    }

    // MARK: Outline

    private var outline: some View {
        let headings = PostOutline.headings(panel.text)
        let current = PostOutline.current(headings, line: panel.editor.cursorLine)
        return List(
            selection: Binding(
                get: { current?.id },
                set: { line in
                    if let line {
                        panel.editor.reveal(line: line)
                        onJump()
                    }
                })
        ) {
            ForEach(headings) { heading in
                Text(heading.title)
                    .lineLimit(1)
                    .padding(.leading, CGFloat(max(0, heading.level - minLevel(headings))) * 12)
                    .tag(heading.id)
                    // A fill of its own hides the system's highlight, so the heading being read has one here.
                    .listRowBackground(isSheet && heading.id == current?.id ? Palette.accent.opacity(0.18) : rowFill)
            }
        }
        .overlay {
            if headings.isEmpty {
                ContentUnavailableView(
                    "No headings", systemImage: "list.bullet.indent", description: Text("Headings in the text show here."))
            }
        }
    }

    private func minLevel(_ headings: [PostHeading]) -> Int { headings.map(\.level).min() ?? 1 }

    // MARK: Checklist

    private var checklist: some View {
        List {
            ForEach(panel.checklist) { item in
                Button {
                    switch item.fix {
                    case .fields?: panel.showFields()
                    case .links?: panel.view = .links
                    case nil: break
                    }
                } label: {
                    HStack(alignment: .firstTextBaseline, spacing: 8) {
                        mark(item.passed)
                        VStack(alignment: .leading, spacing: 2) {
                            Text(item.title).foregroundStyle(Palette.text)
                            if !item.detail.isEmpty {
                                Text(item.detail).font(.footnote).foregroundStyle(Palette.muted)
                            }
                        }
                        Spacer(minLength: 0)
                        if item.fix != nil {
                            Image(systemName: "chevron.forward").font(.caption).foregroundStyle(Palette.muted)
                        }
                    }
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .disabled(item.fix == nil)
            }
            .listRowBackground(rowFill)
        }
    }

    @ViewBuilder
    private func mark(_ passed: Bool?) -> some View {
        switch passed {
        case true?: Image(systemName: "checkmark.circle.fill").foregroundStyle(Palette.accent)
        case false?: Image(systemName: "exclamationmark.circle.fill").foregroundStyle(Palette.red)
        case nil: ProgressView().controlSize(.small)
        }
    }

    // MARK: Links

    /// Moves the text to a link's line, and the phone's sheet out of its way.
    private func show(_ link: OmasivKit.Link) {
        panel.editor.reveal(line: Int(link.bodyLine))
        onJump()
    }

    @ViewBuilder
    private var links: some View {
        if let links = panel.links {
            List {
                Section("In this post") {
                    if links.outgoing.isEmpty { empty("No links in this post") }
                    ForEach(Array(links.outgoing.enumerated()), id: \.offset) { _, link in
                        Button {
                            show(link)
                        } label: {
                            LinkRow(
                                title: link.text.isEmpty ? link.url : link.text,
                                detail: link.text.isEmpty ? "" : link.url,
                                isPost: link.linked, note: Self.note(link), isBroken: link.status == "broken",
                                line: Int(link.bodyLine))
                        }
                        .buttonStyle(.plain)
                        .help("Show it in the text")
                        .contextMenu {
                            if link.linked {
                                Button("Open Post") { panel.openPost(link.target.path) }
                            }
                            Button("Show in the Text") { show(link) }
                        }
                    }
                }
                .listRowBackground(rowFill)
                Section("Linking here") {
                    if links.incoming.isEmpty { empty("No other post links here") }
                    ForEach(Array(links.incoming.enumerated()), id: \.offset) { _, link in
                        Button {
                            panel.openPost(link.ref.path)
                        } label: {
                            LinkRow(
                                title: link.title.isEmpty ? link.ref.path : link.title,
                                detail: link.text.isEmpty ? "" : "“\(link.text)”", isPost: true, note: "",
                                isBroken: false, line: Int(link.bodyLine))
                        }
                        .buttonStyle(.plain)
                        .help("Open the post")
                    }
                }
                .listRowBackground(rowFill)
                Section {
                } footer: {
                    Text("From the published version; unpublished edits are not counted.")
                        .font(.caption).foregroundStyle(Palette.muted)
                }
            }
        } else {
            ContentUnavailableView(
                panel.path.isEmpty ? "Not saved yet" : "Reading links…", systemImage: "link",
                description: Text(panel.path.isEmpty ? "Links show once the post is saved." : ""))
        }
    }

    // MARK: Map (ADR 0251)

    /// What the post is connected to on each map it is on: the map's name, the post's note there, and the items.
    private var map: some View {
        List {
            ForEach(panel.maps) { map in
                Section(map.title) {
                    if !map.note.isEmpty { Text(map.note).foregroundStyle(Palette.text) }
                    if map.items.isEmpty { empty("No connections") }
                    ForEach(map.items) { item in
                        Button {
                            switch item.target {
                            case .place(let place)?: reading = MapItemToRead(place: place, kind: item.mark)
                            case .web(let url)?: openURL(url)
                            case nil: break
                            }
                        } label: {
                            PickerRow(title: item.title, detail: item.why, mark: item.mark)
                        }
                        .buttonStyle(.plain)
                        .disabled(item.target == nil)
                    }
                }
                .listRowBackground(rowFill)
            }
        }
    }

    // MARK: Posted (ADR 0200)

    private var posted: some View {
        List {
            Group {
                if panel.unpublished {
                    empty("Not on the site yet. Its posts are sent when it is published.")
                } else if panel.hasChanges {
                    empty("Unpublished changes: posts send the published version, so publish first.")
                }
                ForEach(panel.crossPosts ?? [], id: \.dest) { p in
                    PostedCard(
                        preview: p, canPost: !panel.unpublished && !panel.hasChanges, post: { panel.postTo(p) },
                        job: panel.job(p.dest), device: panel.model?.outbox.device ?? "",
                        busy: panel.marking == p.dest, mark: { change in Task { await panel.run(change, for: p) } },
                        conversation: conversationLine(p), openConversation: { showConversation(p) })
                }
                if let entry = panel.standardSite, entry.on {
                    StandardSiteCard(
                        entry: entry, waiting: panel.recordWaiting(), canChange: !panel.unpublished && !panel.hasChanges,
                        busy: panel.marking == PostPanel.standardSiteMark,
                        choose: { change in Task { await panel.choose(change) } })
                }
                if let problem = panel.markProblem {
                    Text(problem).font(.footnote).foregroundStyle(Palette.red)
                }
            }
            .listRowBackground(rowFill)
        }
        .task(id: panel.conversation.map(ObjectIdentifier.init)) { await panel.conversation?.open() }
        // A job leaves the Outbox when the post has its link.
        .onChange(of: (panel.crossPosts ?? []).filter { panel.job($0.dest) != nil }.map(\.dest)) { was, now in
            if !Set(was).subtracting(now).isEmpty { Task { await panel.readPosted() } }
        }
    }

    /// The line that opens the conversation. Nil for a post that can't be answered.
    private func conversationLine(_ p: CrossPostPreview) -> String? {
        guard let conversation = panel.conversation, let place = conversation.places.first(where: { $0.dest.rawValue == p.dest })
        else { return nil }
        return conversation.line(place.dest)
    }

    private func showConversation(_ p: CrossPostPreview) {
        guard let conversation = panel.conversation, let dest = CrossPostDestination(rawValue: p.dest) else { return }
        conversation.filter = conversation.parts.count > 1 ? .one(dest) : .all
        panel.showsConversation = true
    }

    /// What is wrong with a link, as Pressroom said it; nothing for one that works.
    static func note(_ link: OmasivKit.Link) -> String {
        switch link.status {
        case "ok": ""
        case "unchecked": "Not checked yet"
        default: link.detail.isEmpty ? link.status.capitalized : link.detail
        }
    }

    private func empty(_ text: String) -> some View {
        Text(text).font(.footnote).foregroundStyle(Palette.muted)
    }
}

/// An item of a map to read over the post.
private struct MapItemToRead: Identifiable {
    let place: LibraryPlace
    /// "Note", "Saved link" or "Post".
    let kind: String
    var id: LibraryPlace { place }
}

/// A note, a saved link or a post from a map, to read while writing. It is not changed here.
private struct MapItemSheet: View {
    let model: AppModel
    let item: MapItemToRead
    @State private var page: MapItemPage?
    @State private var problem: String?
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        Group {
            if let page {
                NotePreview(
                    note: NoteContent(body: page.text), isScratchpad: false, page: page.page,
                    reading: model.appearance.reading, onOpen: { _ in }, pictures: model.notePictures)
            } else if let problem {
                ContentUnavailableView(
                    "This can't be shown", systemImage: "exclamationmark.triangle", description: Text(problem))
            } else {
                ProgressView()
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        #if os(macOS)
            .frame(height: 460)
        #endif
        .formSheet(title: item.kind, closeTitle: "Done", onClose: { dismiss() })
        .task {
            do { page = try await model.page(of: item.place) } catch { problem = AppModel.describe(error) }
        }
    }
}

/// The settings' look for the lists of the phone's post sheet.
private struct SheetLists: ViewModifier {
    let isOn: Bool

    @ViewBuilder
    func body(content: Content) -> some View {
        if isOn { content.settingsForm() } else { content }
    }
}

/// Shows the open post's sidebar in place of the site's (ADR 0185). `hide` puts the site's back, unless another post's
/// sidebar has taken its place meanwhile.
struct PostSidebarAction {
    let show: (PostPanel) -> Void
    let hide: (PostPanel) -> Void
    /// Folds the sidebar away for focus mode, and brings it back (ADR 0188).
    var fold: (Bool) -> Void = { _ in }
}

extension EnvironmentValues {
    @Entry var postSidebar = PostSidebarAction(show: { _ in }, hide: { _ in })
}

/// A link in the post's sidebar, as Pressroom's links panel had it: its words over its address, a post's in the accent,
/// and on the right what is wrong with it and the line it is on.
struct LinkRow: View {
    let title: String
    let detail: String
    let isPost: Bool
    let note: String
    let isBroken: Bool
    let line: Int
    // They grow with the system's text size (ADR 0218).
    @ScaledMetric(relativeTo: .footnote) private var titleSize: CGFloat = 13
    @ScaledMetric(relativeTo: .caption2) private var detailSize: CGFloat = 10.5
    @ScaledMetric(relativeTo: .caption2) private var noteSize: CGFloat = 11

    var body: some View {
        HStack(alignment: .firstTextBaseline, spacing: 8) {
            VStack(alignment: .leading, spacing: 2) {
                Text(title)
                    .font(.system(size: titleSize, weight: .semibold))
                    .foregroundStyle(isPost ? Color.accentColor : Palette.text)
                    .lineLimit(2)
                if !detail.isEmpty {
                    Text(detail)
                        .font(.system(size: detailSize))
                        .foregroundStyle(Palette.muted)
                        .lineLimit(2)
                        .truncationMode(.middle)
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            VStack(alignment: .trailing, spacing: 4) {
                if !note.isEmpty {
                    Text(note)
                        .font(.system(size: noteSize, weight: isBroken ? .semibold : .regular))
                        .foregroundStyle(isBroken ? Palette.red : Palette.muted)
                        .padding(.horizontal, isBroken ? 6 : 0)
                        .padding(.vertical, isBroken ? 1 : 0)
                        .background { if isBroken { Capsule().fill(Palette.red.opacity(0.15)) } }
                        .lineLimit(1)
                }
                Text("Line \(line)")
                    .font(.system(size: noteSize))
                    .monospacedDigit()
                    .foregroundStyle(Palette.muted)
                    .padding(.horizontal, 6)
                    .padding(.vertical, 1)
                    .background(Palette.text.opacity(0.08), in: Capsule())
            }
        }
        .padding(.vertical, 3)
        .contentShape(Rectangle())
    }
}

/// One destination of a post: posted, with its link; or not yet, with Post (ADR 0200).
struct PostedCard: View {
    let preview: CrossPostPreview
    /// The entry is published with no changes waiting, so it can be posted, skipped or unlinked.
    let canPost: Bool
    let post: () -> Void
    /// The post in the Outbox, until its link is saved (ADR 0253).
    var job: OutboxJob?
    var device = ""
    var busy = false
    /// Skips, allows or unlinks this destination (ADR 0204).
    var mark: (SiteClient.CrossPostChange) -> Void = { _ in }
    /// The post's counts, or "Conversation" until they are known (ADR 0254). Nil without a conversation.
    var conversation: String?
    var openConversation: () -> Void = {}

    @State private var confirmingUnlink = false

    private var destination: CrossPostDestination? { CrossPostDestination(rawValue: preview.dest) }
    private var name: String { destination?.title ?? preview.dest }

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            HStack {
                Text(name).fontWeight(.semibold).foregroundStyle(Palette.text)
                Spacer()
                Text(preview.mode == CrossPostMode.auto.rawValue ? "Automatically" : "Ask")
                    .font(.caption).foregroundStyle(Palette.muted)
                if busy {
                    ProgressView().controlSize(.mini)
                } else {
                    more
                }
            }
            if !preview.posted.isEmpty, let url = URL(string: preview.posted) {
                Label("Posted", systemImage: "checkmark.circle.fill")
                    .font(.footnote).foregroundStyle(Palette.accent)
                Link(destination: url) {
                    Text(Self.short(preview.posted)).font(.footnote).lineLimit(1).truncationMode(.middle)
                }
                .help(preview.posted)
                if let conversation {
                    Button(action: openConversation) {
                        HStack {
                            Text(conversation).font(.footnote).foregroundStyle(Palette.text)
                            Spacer()
                            Image(systemName: "chevron.forward").font(.footnote.weight(.semibold))
                                .foregroundStyle(Palette.muted)
                                .accessibilityHidden(true)
                        }
                        .padding(.vertical, 6)
                        .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityHint("Shows the replies")
                }
            } else if let job, job.state == "posted" {
                Label("Posted", systemImage: "checkmark.circle.fill")
                    .font(.footnote).foregroundStyle(Palette.accent)
                if let url = job.address {
                    Link(destination: url) {
                        Text(Self.short(url.absoluteString)).font(.footnote).lineLimit(1).truncationMode(.middle)
                    }
                }
            } else if let job, job.isGoingOut {
                Text(OutboxText.status(job, device: device)).font(.footnote).foregroundStyle(Palette.muted)
            } else if let job, let why = OutboxText.reason(job) {
                Label(why, systemImage: "exclamationmark.triangle").font(.footnote).foregroundStyle(Palette.red)
                // One that may be out is settled in Activity.
                if job.state != "unknown" { postButton }
            } else if preview.skipped {
                Label("Skipped", systemImage: "nosign").font(.footnote).foregroundStyle(Palette.muted)
            } else {
                Text("Not posted").font(.footnote).foregroundStyle(Palette.muted)
                postButton
            }
        }
        .padding(.vertical, 4)
        .alert("Remove the \(name) link?", isPresented: $confirmingUnlink) {
            Button("Remove Link", role: .destructive) { mark(.unlink) }
            Button("Keep It", role: .cancel) {}
        } message: {
            Text(Self.unlinkMessage(preview.dest, name: name))
        }
    }

    private var postButton: some View {
        Button("Post…", action: post)
            .rowActionStyle()
            .controlSize(.small)
            .disabled(!canPost)
    }

    private var more: some View {
        Menu {
            ForEach(Self.actions(preview), id: \.self) { change in
                switch change {
                case .unlink:
                    Button("Remove Link…", systemImage: "minus.circle", role: .destructive) { confirmingUnlink = true }
                case .skip:
                    Button("Don't Post Here", systemImage: "nosign") { mark(.skip) }
                case .unskip:
                    Button("Allow Posting Here", systemImage: "arrow.uturn.backward") { mark(.unskip) }
                }
            }
        } label: {
            Label("More", systemImage: "ellipsis")
        }
        .labelStyle(.iconOnly)
        .menuIndicator(.hidden)
        .fixedSize()
        .disabled(!canPost)
        .help(canPost ? "More" : "Publish or discard the post's changes first")
    }

    /// What the card's menu offers: a post that is there can be unlinked; one that isn't can be skipped, or allowed
    /// again when it is skipped.
    nonisolated static func actions(_ p: CrossPostPreview) -> [SiteClient.CrossPostChange] {
        if !p.posted.isEmpty { return [.unlink] }
        return p.skipped ? [.unskip] : [.skip]
    }

    /// What removing a link does, as Pressroom says it.
    nonisolated static func unlinkMessage(_ dest: String, name: String) -> String {
        let place = dest == "fediverse" ? "the fediverse" : name
        return "The post itself stays on \(place); delete it there if you haven't. The post can then be posted again."
    }

    /// A post's address, short: its host and last part.
    nonisolated static func short(_ address: String) -> String {
        guard let u = URL(string: address), let host = u.host() else { return address }
        let parts = u.pathComponents.filter { $0 != "/" }
        guard let last = parts.last else { return host }
        return parts.count > 1 ? "\(host)/…/\(last)" : "\(host)/\(last)"
    }
}

/// The post's place in the site's Standard.site publication, in its Posted view (ADR 0207): whether it is in, its
/// record waiting after a publish, and including it, leaving it out or writing its record again.
struct StandardSiteCard: View {
    let entry: StandardSiteEntry
    /// Why its record is waiting; nil when it isn't.
    let waiting: String?
    /// The post is published with no changes waiting.
    let canChange: Bool
    var busy = false
    let choose: (SiteClient.StandardSiteChange) -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            HStack {
                Text("Standard.site").fontWeight(.semibold).foregroundStyle(Palette.text)
                Spacer()
                Text(entry.mode == "explicit" ? "Chosen posts" : "All posts").font(.caption).foregroundStyle(Palette.muted)
                if busy {
                    ProgressView().controlSize(.mini)
                } else if !Self.menu(entry, waiting: waiting).isEmpty {
                    more
                }
            }
            switch Self.state(entry, waiting: waiting) {
            case .waiting(let why):
                Label("Record waiting", systemImage: "exclamationmark.triangle.fill")
                    .font(.footnote).foregroundStyle(.orange)
                Text(why).font(.footnote).foregroundStyle(Palette.muted)
                button("Write Record Again", .retry)
            case .recorded:
                Label("In the publication", systemImage: "checkmark.circle.fill")
                    .font(.footnote).foregroundStyle(Palette.accent)
                Text(PostedCard.short(entry.uri)).font(.footnote).foregroundStyle(Palette.muted).lineLimit(1)
                    .truncationMode(.middle).help(entry.uri)
            case .notYet:
                Text("Not in the publication yet").font(.footnote).foregroundStyle(Palette.muted)
                button("Add to Publication", .include)
            case .leftOut:
                Label("Left out", systemImage: "nosign").font(.footnote).foregroundStyle(Palette.muted)
                button("Include", .include)
            }
        }
        .padding(.vertical, 4)
    }

    private func button(_ title: String, _ change: SiteClient.StandardSiteChange) -> some View {
        Button(title) { choose(change) }
            .rowActionStyle()
            .controlSize(.small)
            .disabled(!canChange || busy)
    }

    private var more: some View {
        Menu {
            ForEach(Self.menu(entry, waiting: waiting), id: \.self) { change in
                switch change {
                case .exclude: Button("Leave Out", systemImage: "nosign") { choose(.exclude) }
                case .retry: Button("Write Record Again", systemImage: "arrow.clockwise") { choose(.retry) }
                case .include: Button("Include", systemImage: "plus.circle") { choose(.include) }
                }
            }
        } label: {
            Label("More", systemImage: "ellipsis")
        }
        .labelStyle(.iconOnly)
        .menuIndicator(.hidden)
        .fixedSize()
        .disabled(!canChange)
        .help(canChange ? "More" : "Publish or discard the post's changes first")
    }

    enum State: Equatable {
        case waiting(String), recorded, notYet, leftOut
    }

    /// Where the post stands: a waiting record first, then in, not yet in, or left out.
    nonisolated static func state(_ e: StandardSiteEntry, waiting: String?) -> State {
        if let waiting, e.included, !e.uri.isEmpty { return .waiting(waiting) }
        if !e.included { return .leftOut }
        return e.uri.isEmpty ? .notYet : .recorded
    }

    /// What the menu offers beyond the card's own button: leaving an included post out, and writing a recorded one
    /// again.
    nonisolated static func menu(_ e: StandardSiteEntry, waiting: String?) -> [SiteClient.StandardSiteChange] {
        guard e.included else { return [] }
        return state(e, waiting: waiting) == .recorded ? [.retry, .exclude] : [.exclude]
    }
}
