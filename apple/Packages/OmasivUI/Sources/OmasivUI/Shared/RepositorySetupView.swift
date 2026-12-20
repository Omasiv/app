import OmasivKit
import SwiftUI

/// Asks where to keep the Library or the Reader before anything is in it. A copy started here could not take the place of a
/// repository the user has already (ADR 0131).
struct RepositorySetupView: View {
    let model: AppModel
    let kind: AccountRepository
    let status: RepositoryStatus
    let symbol: String
    let text: String
    let open: (SettingsForm) -> Void

    var body: some View {
        let row = RepositoryRow(kind: kind, status: status, offer: model.offeredRepository(kind))
        ContentUnavailableView {
            Label("Set up your \(row.title)", systemImage: symbol)
        } description: {
            Text(text)
            Text(row.offer ?? row.note)
            if kind == .library, !model.waitingItems.isEmpty {
                Text(
                    model.waitingItems.count == 1
                        ? "1 shared item waits until then."
                        : "\(model.waitingItems.count) shared items wait until then.")
            }
            if let problem = model.repositoryProblems[kind] { Text(problem).foregroundStyle(Palette.red) }
        } actions: {
            if let work = model.repositoryWork[kind] {
                ProgressView(work)
            } else {
                VStack(spacing: 10) {
                    ForEach(row.actions, id: \.self) { action in
                        Button(action.title) { press(action) }.pillStyle()
                    }
                }
            }
        }
    }

    private func press(_ action: RepositoryRow.Action) {
        switch action {
        case .start: Task { try? await model.startRepository(kind) }
        case .useOffer:
            guard let offer = model.offeredRepository(kind) else { return }
            Task { try? await model.useRepository(kind, url: offer.url, account: offer.accountID) }
        default: open(.repository(kind, .use))
        }
    }
}
