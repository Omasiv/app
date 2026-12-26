import OmasivKit
import OmasivSync
import SwiftUI

/// What a repository is picked for.
enum RepositoryPurpose: Hashable {
    /// To receive what is on this device. It must be empty.
    case attach
    /// To download a Library or a Reader that is in it already.
    case use
    /// As `use`, in place of the linked one.
    case replace
}

/// Picks the repository for the Library or the Reader.
struct RepositoryForm: View {
    let model: AppModel
    let kind: AccountRepository
    let purpose: RepositoryPurpose
    let onSaved: () -> Void

    @State private var chooser: RepositoryChooser
    @State private var problem: String?
    @State private var busy = false
    /// The sheet was closed while its repository was on the way. It must not close one that was opened since.
    @State private var isClosed = false

    init(model: AppModel, kind: AccountRepository, purpose: RepositoryPurpose, onSaved: @escaping () -> Void) {
        self.model = model
        self.kind = kind
        self.purpose = purpose
        self.onSaved = onSaved
        _chooser = State(initialValue: RepositoryChooser(model: model))
    }

    private var explanation: String {
        switch purpose {
        case .attach:
            return "Choose an empty repository, with no files in it. Your \(kind.title) is sent to it."
        case .use:
            return "Choose the repository that already holds your \(kind.title). It is downloaded to this device."
        case .replace:
            let warning = model.repositories[kind].flatMap {
                RepositoryRow(kind: kind, status: $0, offer: nil).replaceWarning
            }
            return [
                "Choose the repository that already holds your \(kind.title). It takes the place of the copy on this device.",
                warning,
            ].compactMap(\.self).joined(separator: " ")
        }
    }

    var body: some View {
        Form {
            Section {
                Text(explanation).foregroundStyle(Palette.muted)
                if let problem { Text(problem).foregroundStyle(Palette.red) }
            }
            .listRowBackground(Palette.sunk)
            RepositorySections(chooser: chooser)
                .listRowBackground(Palette.sunk)
                .disabled(busy)
        }
        .settingsForm()
        .task(id: chooser.listAccount?.id) { await chooser.load() }
        // A download cannot be stopped, so the sheet can be closed while it goes on. The page shows how it ends.
        .formSheet(
            title: purpose == .attach ? "Sync the \(kind.title)" : "Use a repository",
            state: FormSheetState(hasInput: busy || chooser.hasInput), closeTitle: busy ? "Close" : "Cancel",
            action: FormSheetAction(
                title: purpose == .attach ? "Sync" : "Use", isEnabled: !chooser.chosenURL.isEmpty, isRunning: busy
            ) { Task { await save() } }
        )
        .onDisappear {
            isClosed = true
            // The failure was shown here, and the user has left it.
            if !busy, problem != nil { model.repositoryProblems[kind] = nil }
        }
    }

    private func save() async {
        busy = true
        problem = nil
        defer { busy = false }
        let (url, account) = (chooser.chosenURL, chooser.listAccount?.id)
        do {
            if purpose == .attach {
                try await model.attachRepository(kind, url: url, account: account)
            } else {
                try await model.useRepository(kind, url: url, account: account)
            }
            if !isClosed { onSaved() }
        } catch {
            problem = AppModel.describe(error)
        }
    }
}

/// Asks which version to keep of each file that was changed on two devices.
struct RepositoryConflictForm: View {
    let model: AppModel
    let kind: AccountRepository
    let onDone: () -> Void

    /// For each file, whether to keep this device's version.
    @State private var keepingLocal: [String: Bool] = [:]
    @State private var problem: String?
    @State private var busy = false

    private var conflicts: [SyncConflict] { model.repositoryConflicts[kind]?.conflicts ?? [] }

    var body: some View {
        Form {
            Section {
                Text("These were changed here and on another device. Choose which to keep.")
                    .foregroundStyle(Palette.muted)
                if let problem { Text(problem).foregroundStyle(Palette.red) }
            }
            .listRowBackground(Palette.sunk)
            ForEach(conflicts, id: \.path) { conflict in
                Section {
                    version(conflict, local: true)
                    version(conflict, local: false)
                } header: {
                    Text(
                        kind == .reader && conflict.path == "subscriptions.opml" ? "Your list of feeds" : conflict.path
                    )
                    .textCase(nil)
                }
                .listRowBackground(Palette.sunk)
                .disabled(busy)
            }
        }
        .settingsForm()
        .onChange(of: model.repositoryConflicts[kind]?.revision) { _, new in
            // The files moved, so the choices were about other versions.
            keepingLocal = [:]
            if new == nil { onDone() }
        }
        .formSheet(
            title: "Choose versions", state: FormSheetState(hasInput: !keepingLocal.isEmpty, isSaving: busy),
            action: FormSheetAction(
                title: "Sync", isEnabled: !conflicts.isEmpty && conflicts.allSatisfy { keepingLocal[$0.path] != nil },
                isRunning: busy
            ) { Task { await save() } })
    }

    private func version(_ conflict: SyncConflict, local: Bool) -> some View {
        VersionButton(
            title: local ? "This device" : "The repository",
            excerpt: local
                ? ConflictExcerpt.text(conflict.local, isDeleted: conflict.localDeleted, other: conflict.remote)
                : ConflictExcerpt.text(conflict.remote, isDeleted: conflict.remoteDeleted, other: conflict.local),
            isChosen: keepingLocal[conflict.path] == local
        ) { keepingLocal[conflict.path] = local }
    }

    private func save() async {
        busy = true
        problem = nil
        defer { busy = false }
        do {
            try await model.resolveRepository(kind, keepingLocal: keepingLocal)
        } catch {
            problem = AppModel.describe(error)
        }
    }
}

/// One version of a file changed on both sides: where it is from, where it differs, and whether it is the one kept.
struct VersionButton: View {
    let title: String
    let excerpt: String
    let isChosen: Bool
    let onChoose: () -> Void

    var body: some View {
        Button(action: onChoose) {
            HStack(alignment: .top, spacing: 12) {
                VStack(alignment: .leading, spacing: 4) {
                    Text(title)
                        .fontWeight(.semibold)
                        .foregroundStyle(Palette.text)
                    Text(excerpt)
                        .font(.footnote.monospaced())
                        .foregroundStyle(Palette.muted)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                Image(systemName: isChosen ? "checkmark.circle.fill" : "circle")
                    .foregroundStyle(isChosen ? Palette.accent : Palette.muted)
                    .accessibilityHidden(true)
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(isChosen ? .isSelected : [])
    }
}
