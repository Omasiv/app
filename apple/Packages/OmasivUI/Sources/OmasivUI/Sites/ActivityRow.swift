import OmasivKit
import SwiftUI

/// One line of the activity (ADR 0123): the site's badge, what happened and to which site, and when. A failure is red with
/// a symbol, and shows its whole error. An action that is nil is not offered.
struct ActivityRow: View {
    let row: ActivityGroups.Row
    var isFetching = false
    var onOpen: (() -> Void)?
    var onFetchAgain: (() -> Void)?

    #if os(iOS)
        private static let minimumHeight: CGFloat = 44
    #else
        private static let minimumHeight: CGFloat = 28
    #endif
    private static let badgeSize: CGFloat = 28
    private static let spacing: CGFloat = 12

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            if let onOpen {
                Button(action: onOpen) { summary }
                    .buttonStyle(.plain)
                    .accessibilityHint("Opens the site")
            } else {
                summary
            }
            if let onFetchAgain {
                Button(action: onFetchAgain) {
                    // The height is the label's, so the whole target takes the tap.
                    Text(isFetching ? "Fetching…" : "Fetch again")
                        .frame(minHeight: Self.minimumHeight)
                        .contentShape(Rectangle())
                }
                .buttonStyle(.borderless)
                .disabled(isFetching)
                .padding(.leading, Self.badgeSize + Self.spacing)
            }
        }
    }

    private var summary: some View {
        let text = ActivityRowText(row)
        return HStack(alignment: .top, spacing: Self.spacing) {
            SiteBadge(name: text.siteName, size: Self.badgeSize)
                .accessibilityHidden(true)
            VStack(alignment: .leading, spacing: 2) {
                title(text)
                Text(text.siteName)
                    .font(.subheadline)
                    .foregroundStyle(Palette.muted)
                if let error = text.error {
                    Text(error)
                        .font(.subheadline)
                        .foregroundStyle(Palette.text)
                        .fixedSize(horizontal: false, vertical: true)
                }
            }
            Spacer(minLength: 8)
            Text(time)
                .font(.subheadline.monospacedDigit())
                .foregroundStyle(Palette.muted)
                .layoutPriority(1)
        }
        .padding(.vertical, 4)
        .frame(minHeight: Self.minimumHeight)
        .contentShape(Rectangle())
        .accessibilityElement(children: .combine)
    }

    @ViewBuilder
    private func title(_ text: ActivityRowText) -> some View {
        if text.error == nil {
            Text(text.title).foregroundStyle(Palette.text)
        } else {
            Label(text.title, systemImage: "exclamationmark.triangle")
                .foregroundStyle(Palette.red)
        }
    }

    private var time: String {
        switch row {
        case .event(let e), .run(_, _, let e): e.at.formatted(date: .omitted, time: .shortened)
        }
    }
}

extension ActivityGroups.Row {
    /// The event the row stands for: its own, or the newest of a run.
    var event: ActivityEvent {
        switch self {
        case .event(let e), .run(_, _, let e): e
        }
    }
}
