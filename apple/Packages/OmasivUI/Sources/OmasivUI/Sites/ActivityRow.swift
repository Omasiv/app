import OmasivKit
import SwiftUI

/// One line of the activity (ADR 0123): the site's badge, what happened and to which site, and when. A failure is red with
/// a symbol, and shows its whole error. An action that is nil is not offered.
struct ActivityRow: View {
    let row: ActivityGroups.Row
    var isFetching = false
    var onOpen: (() -> Void)?
    var onFetchAgain: (() -> Void)?

    /// The post of a cross-post's row, on its service. A run leads to the newest.
    private var post: URL? { row.event.action == .crossPost ? row.event.address.flatMap(URL.init(string:)) : nil }

    #if os(iOS)
        private static let minimumHeight: CGFloat = 44
    #else
        private static let minimumHeight: CGFloat = 28
    #endif

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            if let onOpen {
                Button(action: onOpen) { summary }
                    .buttonStyle(.plain)
                    .accessibilityHint("Opens the site")
            } else {
                summary
            }
            if let post {
                Link(destination: post) {
                    Text("Open post")
                        .frame(minHeight: Self.minimumHeight)
                        .contentShape(Rectangle())
                }
                .padding(.leading, ActivityLine.inset)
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
                .padding(.leading, ActivityLine.inset)
            }
        }
    }

    private var summary: some View {
        let text = ActivityRowText(row)
        return ActivityLine(
            badge: text.siteName, title: text.title, detail: text.siteName, note: text.error ?? "",
            isProblem: text.error != nil, trailing: time)
    }

    private var time: String {
        switch row {
        case .event(let e), .run(_, _, let e): e.at.formatted(date: .omitted, time: .shortened)
        }
    }
}

/// The activity's line: a site's badge, what happened and where, and on the right when, or how it stands. A problem is red
/// with a symbol, and shows the whole reason.
struct ActivityLine: View {
    /// The name the badge is made from.
    let badge: String
    let title: String
    let detail: String
    var note = ""
    var isProblem = false
    var trailing = ""

    #if os(iOS)
        private static let minimumHeight: CGFloat = 44
    #else
        private static let minimumHeight: CGFloat = 28
    #endif
    private static let badgeSize: CGFloat = 28
    private static let spacing: CGFloat = 12
    /// Where the words start, for what goes under them.
    static let inset = badgeSize + spacing

    var body: some View {
        HStack(alignment: .top, spacing: Self.spacing) {
            SiteBadge(name: badge, size: Self.badgeSize)
                .accessibilityHidden(true)
            VStack(alignment: .leading, spacing: 2) {
                if isProblem {
                    Label(title, systemImage: "exclamationmark.triangle").foregroundStyle(Palette.red)
                } else {
                    Text(title).foregroundStyle(Palette.text)
                }
                Text(detail)
                    .font(.subheadline)
                    .foregroundStyle(Palette.muted)
                if !note.isEmpty {
                    Text(note)
                        .font(.subheadline)
                        .foregroundStyle(isProblem ? Palette.text : Palette.muted)
                        .fixedSize(horizontal: false, vertical: true)
                }
            }
            Spacer(minLength: 8)
            Text(trailing)
                .font(.subheadline.monospacedDigit())
                .foregroundStyle(Palette.muted)
                .multilineTextAlignment(.trailing)
                .layoutPriority(1)
        }
        .padding(.vertical, 4)
        .frame(minHeight: Self.minimumHeight)
        .contentShape(Rectangle())
        .accessibilityElement(children: .combine)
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
