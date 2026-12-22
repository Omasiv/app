import OmasivKit
import SwiftUI

/// The sidebar while a post is open on the Mac and the iPad, as Craft's document sidebar is (ADR 0185): the post's title,
/// state and last save, a switch between its outline, checklist and links, and the chosen one below.
struct PostSidebar: View {
    @Bindable var panel: PostPanel

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            header
                .padding(.horizontal, 16)
                .padding(.top, 8)
                .padding(.bottom, 12)
            PillSegments(
                title: "View", options: PostPanel.View.allCases, label: \.rawValue, selection: $panel.view,
                symbol: \.symbol)
                .frame(maxWidth: .infinity)
                .padding(.horizontal, 12)
                .padding(.bottom, 8)
            switch panel.view {
            case .outline: outline
            case .checklist: checklist
            case .links: links
            }
        }
        .background(Palette.page.opacity(0.001))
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
                set: { line in if let line { panel.editor.reveal(line: line) } })
        ) {
            ForEach(headings) { heading in
                Text(heading.title)
                    .lineLimit(1)
                    .padding(.leading, CGFloat(max(0, heading.level - minLevel(headings))) * 12)
                    .tag(heading.id)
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

    @ViewBuilder
    private var links: some View {
        if let links = panel.links {
            List {
                Section("In this post") {
                    if links.outgoing.isEmpty { empty("No links") }
                    ForEach(Array(links.outgoing.enumerated()), id: \.offset) { _, link in
                        Button {
                            panel.editor.reveal(line: Int(link.bodyLine))
                        } label: {
                            linkRow(
                                link.text.isEmpty ? link.url : link.text, detail: link.url,
                                broken: link.status == "broken")
                        }
                        .buttonStyle(.plain)
                    }
                }
                Section("Linking here") {
                    if links.incoming.isEmpty { empty("No posts link here") }
                    ForEach(Array(links.incoming.enumerated()), id: \.offset) { _, link in
                        Button {
                            panel.openPost(link.ref.path)
                        } label: {
                            linkRow(link.title.isEmpty ? link.ref.path : link.title, detail: link.text, broken: false)
                        }
                        .buttonStyle(.plain)
                    }
                }
            }
        } else {
            ContentUnavailableView(
                panel.path.isEmpty ? "Not saved yet" : "Reading links…", systemImage: "link",
                description: Text(panel.path.isEmpty ? "Links show once the post is saved." : ""))
        }
    }

    private func linkRow(_ title: String, detail: String, broken: Bool) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: 6) {
            if broken {
                Image(systemName: "exclamationmark.triangle.fill").foregroundStyle(Palette.red).font(.caption)
            }
            VStack(alignment: .leading, spacing: 2) {
                Text(title).foregroundStyle(Palette.text).lineLimit(1)
                if !detail.isEmpty {
                    Text(detail).font(.caption).foregroundStyle(Palette.muted).lineLimit(1).truncationMode(.middle)
                }
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .contentShape(Rectangle())
    }

    private func empty(_ text: String) -> some View {
        Text(text).font(.footnote).foregroundStyle(Palette.muted)
    }
}

/// Shows the open post's sidebar in place of the site's (ADR 0185). `hide` puts the site's back, unless another post's
/// sidebar has taken its place meanwhile.
struct PostSidebarAction {
    let show: (PostPanel) -> Void
    let hide: (PostPanel) -> Void
}

extension EnvironmentValues {
    @Entry var postSidebar = PostSidebarAction(show: { _ in }, hide: { _ in })
}
