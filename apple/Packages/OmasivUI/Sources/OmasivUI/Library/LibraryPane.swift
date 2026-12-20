import OmasivKit
import SwiftUI

/// What the Library says about its sync, at the foot of the list. It is the sync button too.
struct LibrarySync: Equatable {
    let title: String
    /// Nothing can be sent while this is false: there is no repository behind the Library, or a sync is running.
    let canSync: Bool
    let isWorking: Bool

    init?(_ status: RepositoryStatus?, work: String?) {
        guard let status, status.isSet else { return nil }
        isWorking = work != nil
        canSync = status.isLinked && work == nil
        if let work {
            title = work
        } else if !status.isLinked {
            title = "On this device only"
        } else {
            switch status.pending {
            case 0: title = "Sync"
            case 1: title = "1 change to sync"
            default: title = "\(status.pending) changes to sync"
            }
        }
    }
}

struct LibrarySyncLine: View {
    let sync: LibrarySync
    var name = "Library"
    let onSync: () -> Void

    var body: some View {
        Group {
            if sync.canSync {
                Button(action: onSync) {
                    Label(sync.title, systemImage: "arrow.triangle.2.circlepath")
                }
                .pillStyle()
                .help("Sync the \(name)")
            } else {
                HStack(spacing: 8) {
                    if sync.isWorking { ProgressView().controlSize(.small) }
                    Text(sync.title).foregroundStyle(Palette.muted)
                }
                .padding(.horizontal, 14)
                .padding(.vertical, 8)
                .modifier(GlassCapsule())
                .accessibilityElement(children: .combine)
            }
        }
        .font(.subheadline)
        .padding(.horizontal, 14)
        .padding(.vertical, 10)
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}
