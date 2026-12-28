import OmasivInbox
import SwiftUI

/// Files from another app on their way to a site, on the activity's own line (ADR 0262).
struct SharedFilesRow: View {
    let share: SharedFiles
    let model: AppModel

    var body: some View {
        let isSending = model.fileShares.sending == share.id
        VStack(alignment: .leading, spacing: 4) {
            ActivityLine(
                badge: share.site.name, title: Self.title(share), detail: share.site.name, note: share.problem ?? "",
                isProblem: share.problem != nil,
                trailing: isSending ? "Adding…" : share.problem == nil ? "Waiting" : "")
            if share.problem != nil {
                WrappingButtons {
                    Button("Try Again") { Task { await model.sendSharedFiles() } }
                    Button("Remove", role: .destructive) { model.fileShares.remove(share.id) }
                }
                .disabled(isSending)
                .pillStyle()
                .controlSize(.small)
                .padding(.leading, ActivityLine.inset)
                .padding(.bottom, 6)
            }
        }
    }

    static func title(_ share: SharedFiles) -> String {
        share.files.count == 1 ? share.files[0] : "\(share.files.count) files"
    }
}
