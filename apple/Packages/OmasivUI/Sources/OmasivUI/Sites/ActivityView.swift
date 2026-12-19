import OmasivKit
import SwiftUI

/// The device's activity: every save, publish and sync the shell made here, newest first, grouped by day (ADR 0104).
public struct ActivityView: View {
    let model: AppModel
    /// When set, only this site's activity is shown (its sidebar page). Nil shows every site.
    let site: Site?

    public init(model: AppModel, site: Site? = nil) {
        self.model = model
        self.site = site
    }

    public var body: some View {
        let events = site.map { s in model.activity.filter { $0.siteID == s.id } } ?? model.activity
        let days = ActivityGroups.make(events, limit: ActivityLog.limit)
        Group {
            if days.isEmpty {
                ContentUnavailableView(
                    "No activity yet", systemImage: "clock.arrow.circlepath",
                    description: Text(
                        site == nil
                            ? "Adding a site and fetching its changes appear here."
                            : "Fetching this site's changes appears here."))
            } else {
                List {
                    ForEach(days) { day in
                        Section {
                            ForEach(day.rows) { row in
                                ActivityRow(row: row)
                            }
                        } header: {
                            Text(day.title)
                        }
                    }
                }
                #if os(iOS)
                    // Full width on a wide screen, so the rows use the sheet's space rather than an inset column.
                    .listStyle(.plain)
                #else
                    .listStyle(.inset)
                #endif
            }
        }
        .navigationTitle("Activity")
    }
}

/// One line of the home screen's activity (ADR 0104). A failure is red and shows its message.
struct ActivityRow: View {
    let row: ActivityGroups.Row

    var body: some View {
        HStack(spacing: 10) {
            Image(systemName: failed ? "exclamationmark.triangle" : "arrow.triangle.2.circlepath")
                .foregroundStyle(failed ? .red : .secondary)
                .frame(width: 20)
            VStack(alignment: .leading, spacing: 2) {
                Text(title)
                if case .event(let e) = row, !e.ok {
                    Text(e.message)
                        .font(.caption)
                        .foregroundStyle(.secondary)
                        .lineLimit(2)
                }
            }
            Spacer()
            Text(time)
                .font(.caption.monospacedDigit())
                .foregroundStyle(.secondary)
        }
        .padding(.vertical, 2)
    }

    private var failed: Bool {
        if case .event(let e) = row { return !e.ok }
        return false
    }

    private var title: String {
        switch row {
        case .event(let e): e.ok ? e.message : "Sync failed for \(e.siteName)"
        case .run(let name, let count, _): "\(count) syncs of \(name)"
        }
    }

    private var time: String {
        switch row {
        case .event(let e), .run(_, _, let e): e.at.formatted(date: .omitted, time: .shortened)
        }
    }
}
