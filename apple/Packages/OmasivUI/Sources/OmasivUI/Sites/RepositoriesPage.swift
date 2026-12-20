import OmasivKit
import OmasivSync
import SwiftUI

/// Where the Library and the Reader are kept (ADR 0131). The Mac and the iPad have the actions side by side. The iPhone and
/// every Duo posture keep the main ones as rows. The others are in the row's menu, which a long press opens too.
struct RepositoriesPage: View {
    let model: AppModel
    @State private var form: SettingsForm?

    var body: some View {
        page
            .navigationTitle("Library & Reader")
            .settingsFormSheet(model: model, form: $form)
            .task { await model.readRepositories() }
    }

    @ViewBuilder
    private var page: some View {
        #if os(macOS)
            Form { sections }
                .settingsForm()
        #else
            List { sections }
                .settingsList()
                .navigationBarTitleDisplayMode(.inline)
        #endif
    }

    private var sections: some View {
        ForEach(AccountRepository.allCases) { kind in
            RepositorySection(model: model, kind: kind) { form = $0 }
        }
    }
}

private struct RepositorySection: View {
    let model: AppModel
    let kind: AccountRepository
    let open: (SettingsForm) -> Void
    @Environment(\.layoutTarget) private var layoutTarget
    /// The action the user has been asked to confirm.
    @State private var confirming: RepositoryRow.Action?

    private var hasRowActions: Bool { layoutTarget == .mac || layoutTarget == .iPad }
    private var work: String? { model.repositoryWork[kind] }
    private var row: RepositoryRow? {
        model.repositories[kind].map { RepositoryRow(kind: kind, status: $0, offer: model.offeredRepository(kind)) }
    }

    var body: some View {
        Section {
            Group {
                if let row { content(row) }
                if let problem = model.repositoryProblems[kind] { Text(problem).foregroundStyle(Palette.red) }
            }
            .listRowBackground(Palette.sunk)
        } header: {
            Text(kind.title)
        } footer: {
            Text(kind == .library ? "The links and notes you save." : "The feeds you follow.")
        }
        .confirmationDialog(
            question, isPresented: Binding(get: { confirming != nil }, set: { if !$0 { confirming = nil } }),
            titleVisibility: .visible, presenting: confirming
        ) { action in
            Button(confirmTitle(action), role: action == .unlink ? nil : .destructive) { run(action) }
            Button("Cancel", role: .cancel) {}
        } message: { action in
            Text(message(action))
        }
    }

    @ViewBuilder
    private func content(_ row: RepositoryRow) -> some View {
        if hasRowActions {
            summary(row)
        } else {
            let isBusy = work != nil
            HStack(alignment: .top, spacing: 8) {
                summary(row).frame(maxWidth: .infinity, alignment: .leading)
                if !row.menuActions.isEmpty { moreMenu(row).disabled(isBusy) }
            }
            .contentShape(Rectangle())
            .contextMenu { if !isBusy { menuItems(row.actions) } }
            .swipeActions(edge: .trailing) {
                if !isBusy {
                    ForEach(row.swipeActions, id: \.self) { action in
                        // Remove asks first, so it has no destructive role: the list would take the row away at once.
                        Button {
                            press(action)
                        } label: {
                            Label(action == .remove ? "Remove" : "Sync", systemImage: action.symbol)
                        }
                        .tint(action == .remove ? Palette.dangerFill : Palette.accentFill)
                    }
                }
            }
        }
        state(row)
    }

    private func moreMenu(_ row: RepositoryRow) -> some View {
        Menu {
            menuItems(row.menuActions)
        } label: {
            Image(systemName: "ellipsis")
                .frame(width: 44, height: 44)
                .contentShape(Rectangle())
        }
        // The touch target is larger than the row's text, and must not make the row taller.
        .padding(.vertical, -10)
        .padding(.trailing, -12)
        .accessibilityLabel("More actions, \(kind.title)")
    }

    @ViewBuilder
    private func menuItems(_ actions: [RepositoryRow.Action]) -> some View {
        ForEach(actions.filter { $0 != .remove }, id: \.self) { action in
            Button(action.title, systemImage: action.symbol) { press(action) }
        }
        if actions.contains(.remove) {
            Divider()
            Button(RepositoryRow.Action.remove.title, systemImage: "trash", role: .destructive) { press(.remove) }
        }
    }

    private func summary(_ row: RepositoryRow) -> some View {
        VStack(alignment: .leading, spacing: 2) {
            Text(row.title)
                .fontWeight(.semibold)
                .foregroundStyle(Palette.text)
            ForEach([row.note, row.offer].compactMap(\.self), id: \.self) { line in
                Text(line)
                    .font(.subheadline)
                    .foregroundStyle(Palette.muted)
            }
        }
        .accessibilityElement(children: .combine)
    }

    /// What is running or waiting, and the actions in view.
    @ViewBuilder
    private func state(_ row: RepositoryRow) -> some View {
        if let work {
            HStack(spacing: 8) {
                ProgressView().controlSize(.small)
                Text(work).foregroundStyle(Palette.muted)
            }
            .accessibilityElement(children: .combine)
        } else {
            if let count = model.repositoryConflicts[kind]?.conflicts.count {
                Text("\(count == 1 ? "1 file was" : "\(count) files were") changed on two devices. Nothing was sent.")
                    .foregroundStyle(Palette.red)
                Button("Choose versions") { open(.repositoryConflicts(kind)) }
                    .rowActionStyle()
                    .accessibilityLabel("Choose versions, \(kind.title)")
            }
            if hasRowActions {
                WrappingButtons { buttons(row.actions) }
                    .pillStyle()
            } else {
                buttons(row.mainActions)
            }
        }
    }

    private func buttons(_ actions: [RepositoryRow.Action]) -> some View {
        ForEach(actions, id: \.self) { action in
            Button(role: action == .remove ? .destructive : nil) {
                press(action)
            } label: {
                if action == .remove {
                    Text(action.title).foregroundStyle(Palette.red)
                } else {
                    Text(action.title)
                }
            }
            .accessibilityLabel("\(action.title), \(kind.title)")
        }
    }

    /// Asks first when something would be lost or would stop.
    private func press(_ action: RepositoryRow.Action) {
        switch action {
        case .choose: open(.repository(kind, .use))
        case .attach: open(.repository(kind, .attach))
        case .replace: open(.repository(kind, .replace))
        case .unlink, .remove: confirming = action
        case .useOffer where model.repositories[kind]?.isLinked == true: confirming = action
        case .useOffer, .start, .sync: run(action)
        }
    }

    /// A failure shows in the section, from the model.
    private func run(_ action: RepositoryRow.Action) {
        // What the user was told decides this, and not what is true by the time it runs: the core checks again.
        let onlyCopy = model.repositories[kind]?.isLinked == false
        let offer = model.offeredRepository(kind)
        Task {
            switch action {
            case .start: try? await model.startRepository(kind)
            case .sync: try? await model.syncRepository(kind)
            case .unlink: try? await model.unlinkRepository(kind)
            case .remove: try? await model.removeRepository(kind, onlyCopy: onlyCopy)
            case .useOffer:
                if let offer { try? await model.useRepository(kind, url: offer.url, account: offer.accountID) }
            case .choose, .attach, .replace: break
            }
        }
    }

    private var question: String {
        switch confirming {
        case .unlink: "Unlink \(row?.title ?? "")?"
        case .useOffer: "Use the other repository here?"
        default: "Remove the \(kind.title) from this device?"
        }
    }

    private func confirmTitle(_ action: RepositoryRow.Action) -> String {
        action == .remove ? row?.removeTitle ?? "" : action.title
    }

    private func message(_ action: RepositoryRow.Action) -> String {
        switch action {
        case .unlink: row?.unlinkMessage ?? ""
        case .useOffer:
            ["It is downloaded and takes the place of the copy on this device.", row?.replaceWarning]
                .compactMap(\.self).joined(separator: " ")
        default: row?.removeMessage ?? ""
        }
    }
}
