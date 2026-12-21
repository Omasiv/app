import OmasivKit
import SwiftUI

/// Turns a symbol while something runs. Before iOS 18 and macOS 15 the button is only dimmed.
private struct Turning: ViewModifier {
    let isOn: Bool

    func body(content: Content) -> some View {
        if #available(iOS 18, macOS 15, *) {
            content.symbolEffect(.rotate, options: .repeat(.continuous), isActive: isOn)
        } else {
            content
        }
    }
}

/// What the sync button shows (ADR 0169).
struct SyncGlance: Equatable {
    var pending = 0
    var incoming = false
    var isWorking = false
    var justSynced = false
    var failed = false
    var hasConflicts = false

    var symbol: String {
        if isWorking { return "arrow.triangle.2.circlepath" }
        if justSynced { return "checkmark" }
        if failed || hasConflicts { return "exclamationmark.arrow.triangle.2.circlepath" }
        switch (pending > 0, incoming) {
        case (true, true): return "arrow.up.arrow.down"
        case (true, false): return "arrow.up"
        case (false, true): return "arrow.down"
        case (false, false): return "arrow.triangle.2.circlepath"
        }
    }

    var title: String {
        if isWorking { return "Syncing" }
        if hasConflicts { return "Choose versions to finish syncing" }
        if failed { return "Sync failed" }
        return waiting
    }

    var waiting: String {
        let sending =
            switch pending {
            case 0: ""
            case 1: "1 change to send"
            default: "\(pending) changes to send"
            }
        switch (sending.isEmpty, incoming) {
        case (true, true): return "Changes from another device"
        case (false, true): return sending + ", and changes from another device"
        case (false, false): return sending
        case (true, false): return "Up to date"
        }
    }
}

/// Syncs a repository of the account, from the bar of its page, so nothing has to be opened first (ADR 0169).
///
/// Its symbol says what waits: arrows up for changes to send, down for changes from another device, both for both. Its
/// arrows turn while it syncs, a check shows for a moment when it is done, and a mark stays after a failure. A tap
/// syncs; a long press (a click on the menu on the Mac) shows when it last synced and what waits.
struct RepositorySyncButton: View {
    let model: AppModel
    let kind: AccountRepository
    @State private var form: SettingsForm?
    @State private var showsDone = false

    private var status: RepositoryStatus? { model.repositories[kind] }
    private var isWorking: Bool { model.repositoryWork[kind] != nil }
    private var problem: String? { model.repositoryProblems[kind] }
    private var hasConflicts: Bool { model.repositoryConflicts[kind] != nil }
    private var glance: SyncGlance {
        SyncGlance(
            pending: status?.pending ?? 0, incoming: model.repositoryIncoming[kind] == true, isWorking: isWorking,
            justSynced: showsDone, failed: problem != nil, hasConflicts: hasConflicts)
    }

    var body: some View {
        if let status, status.isLinked {
            Menu {
                Section(lastSync(status.lastSync)) {
                    if let problem { Text(problem) }
                    if hasConflicts {
                        Button("Choose Versions", systemImage: "doc.on.doc") { form = .repositoryConflicts(kind) }
                    }
                    Text(glance.waiting)
                }
                Button("Sync Now", systemImage: "arrow.triangle.2.circlepath") { Task { await run() } }
                    .disabled(isWorking)
            } label: {
                label
            } primaryAction: {
                Task { await run() }
            }
            .menuIndicator(.hidden)
            .help(glance.title)
            .settingsFormSheet(model: model, form: $form)
            .onChange(of: isWorking) { was, now in
                guard was, !now, problem == nil, !hasConflicts else { return }
                showsDone = true
            }
            .task(id: showsDone) {
                guard showsDone else { return }
                try? await Task.sleep(for: .seconds(1.5))
                showsDone = false
            }
            .task { await model.checkIncoming(kind) }
        }
    }

    /// The Mac turns the arrows while it syncs. On iOS the bar shows a still symbol, and the sync's bubble at the foot of
    /// the list says what happens, as in Mail.
    @ViewBuilder
    private var label: some View {
        #if os(iOS)
            Label(glance.title, systemImage: glance.symbol)
        #else
            Label(glance.title, systemImage: glance.symbol)
                .contentTransition(.symbolEffect(.replace))
                .modifier(Turning(isOn: isWorking))
        #endif
    }

    private func lastSync(_ date: Date?) -> String {
        guard let date else { return "Not synced yet" }
        return "Last synced " + date.formatted(.relative(presentation: .named))
    }

    private func run() async {
        // A failure shows above the page's list, and as the mark on this button.
        try? await model.syncRepository(kind)
        if model.repositoryConflicts[kind] != nil { form = .repositoryConflicts(kind) }
    }
}

extension View {
    /// On iOS, a bubble at the foot of a list while its repository syncs, then for a moment how it ended (ADR 0169).
    func syncBubble(model: AppModel, kind: AccountRepository) -> some View {
        #if os(iOS)
            overlay(alignment: .bottom) { SyncBubble(model: model, kind: kind) }
        #else
            self
        #endif
    }
}

#if os(iOS)
    private struct SyncBubble: View {
        let model: AppModel
        let kind: AccountRepository
        @State private var ended: String?

        private var isWorking: Bool { model.repositoryWork[kind] != nil }

        var body: some View {
            Group {
                if isWorking {
                    bubble {
                        ProgressView().controlSize(.small)
                        Text("Syncing…")
                    }
                } else if let ended {
                    bubble { Text(ended) }
                }
            }
            .animation(.smooth, value: isWorking)
            .animation(.smooth, value: ended)
            .onChange(of: isWorking) { was, now in
                guard was, !now else { return }
                if model.repositoryProblems[kind] != nil {
                    ended = "Couldn't sync"
                } else if model.repositoryConflicts[kind] != nil {
                    ended = "Choose versions to finish"
                } else {
                    ended = "Updated just now"
                }
            }
            .task(id: ended) {
                guard ended != nil else { return }
                try? await Task.sleep(for: .seconds(2))
                ended = nil
            }
        }

        private func bubble(@ViewBuilder _ content: () -> some View) -> some View {
            HStack(spacing: 8) { content() }
                .font(.footnote)
                .foregroundStyle(Palette.text)
                .padding(.horizontal, 14)
                .padding(.vertical, 8)
                .modifier(GlassCapsule())
                .padding(.bottom, 12)
                .transition(.move(edge: .bottom).combined(with: .opacity))
                .accessibilityElement(children: .combine)
                .accessibilityAddTraits(.updatesFrequently)
        }
    }
#endif
