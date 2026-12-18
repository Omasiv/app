import OmasivKit
import SwiftUI

/// The device's activity: every save, publish and sync the shell made here, newest first, grouped by day (ADR 0104).
public struct ActivityView: View {
    let model: AppModel

    public init(model: AppModel) {
        self.model = model
    }

    public var body: some View {
        let days = ActivityGroups.make(model.activity, limit: ActivityLog.limit)
        Group {
            if days.isEmpty {
                ContentUnavailableView("No activity yet", systemImage: "clock.arrow.circlepath",
                                       description: Text("Adding a site and fetching its changes appear here."))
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
                .listStyle(.inset)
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
