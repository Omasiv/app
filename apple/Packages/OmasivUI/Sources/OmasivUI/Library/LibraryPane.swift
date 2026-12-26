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
    /// What is sent: a change of the Library, or a site's draft.
    var noun = "change"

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
            case 1: "1 \(noun) to send"
            default: "\(pending) \(noun)s to send"
            }
        switch (sending.isEmpty, incoming) {
        case (true, true): return "Changes from another device"
        case (false, true): return sending + ", and changes from another device"
        case (false, false): return sending
        case (true, false): return "Up to date"
        }
    }
}

/// The sync button of a bar: a tap syncs, a long press (the arrow on the Mac) shows when it last synced and what waits
/// (ADR 0169, 0220).
struct SyncMenu: View {
    let glance: SyncGlance
    let lastSync: String
    let problem: String?
    let onChoose: () -> Void
    let onSync: () -> Void

    var body: some View {
        Menu {
            Section(lastSync) {
                if let problem { Text(problem) }
                if glance.hasConflicts {
                    Button("Choose Versions", systemImage: "doc.on.doc", action: onChoose)
                }
                Text(glance.waiting)
            }
            Button("Sync Now", systemImage: "arrow.triangle.2.circlepath", action: onSync)
                .disabled(glance.isWorking)
        } label: {
            SyncLabel(glance: glance, title: glance.title)
        } primaryAction: {
            onSync()
        }
        .menuIndicator(.hidden)
        .help(glance.title)
    }
}

/// The symbol of a button that syncs or refreshes, the same on every page. The Mac turns the arrows in place while it works.
/// On iOS the bar shows a still symbol, and the sync's bubble at the foot of the list says what happens, as in Mail.
struct SyncLabel: View {
    let glance: SyncGlance
    let title: String

    var body: some View {
        #if os(iOS)
            Label(title, systemImage: glance.symbol)
        #else
            Label(title, systemImage: glance.symbol)
                .contentTransition(.symbolEffect(.replace))
                .modifier(Turning(isOn: glance.isWorking))
        #endif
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
            SyncMenu(
                glance: glance, lastSync: lastSync(status.lastSync), problem: problem,
                onChoose: { form = .repositoryConflicts(kind) }, onSync: { Task { await run() } }
            )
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
            syncBubble(isWorking: model.repositoryWork[kind] != nil) {
                if model.repositoryProblems[kind] != nil { return "Couldn't sync" }
                return model.repositoryConflicts[kind] != nil ? "Choose versions to finish" : "Updated just now"
            }
        #else
            self
        #endif
    }

    /// The same bubble for any sync or refresh. `ending` says how it went, once it stops.
    func syncBubble(
        isWorking: Bool, working: String = "Syncing…", ending: @escaping () -> String
    ) -> some View {
        #if os(iOS)
            overlay(alignment: .bottom) { SyncBubble(isWorking: isWorking, working: working, ending: ending) }
        #else
            self
        #endif
    }
}

/// A note at the foot of a page about work that runs, or has just ended. It is over the page, so nothing moves.
struct WorkBubble: View {
    let text: String
    var isWorking = false

    var body: some View {
        HStack(spacing: 8) {
            if isWorking { ProgressView().controlSize(.small) }
            Text(text)
        }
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

#if os(iOS)
    private struct SyncBubble: View {
        let isWorking: Bool
        let working: String
        let ending: () -> String
        @State private var ended: String?

        var body: some View {
            Group {
                if isWorking {
                    WorkBubble(text: working, isWorking: true)
                } else if let ended {
                    WorkBubble(text: ended)
                }
            }
            .animation(.smooth, value: isWorking)
            .animation(.smooth, value: ended)
            .onChange(of: isWorking) { was, now in
                guard was, !now else { return }
                ended = ending()
            }
            .task(id: ended) {
                guard ended != nil else { return }
                try? await Task.sleep(for: .seconds(2))
                ended = nil
            }
        }
    }
#endif
