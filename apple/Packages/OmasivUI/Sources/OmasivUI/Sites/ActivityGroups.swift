import Foundation
import OmasivKit

/// The home screen's activity, grouped by day (ADR 0104). Newest first. A run of successful fetches or syncs of one
/// site, or of its posts to one service, collapses into one row with a count. Adds, removals and failures always keep their own row (ADR 0123).
public enum ActivityGroups {
    /// The newest events the home screen shows. The activity page shows the whole log.
    public static let shown = 50

    public enum Row: Identifiable, Equatable, Sendable {
        case event(ActivityEvent)
        case run(siteName: String, count: Int, newest: ActivityEvent)

        public var id: String {
            switch self {
            case .event(let e): e.id.uuidString
            case .run(_, _, let newest): "run-\(newest.id.uuidString)"
            }
        }
    }

    public struct Day: Identifiable, Equatable, Sendable {
        public let id: Date
        public let title: String
        public let rows: [Row]
    }

    public static func make(
        _ events: [ActivityEvent], limit: Int = shown, calendar: Calendar = .current,
        now: Date = Date()
    ) -> [Day] {
        // Sorted by time, not by the order the log holds them, in case the clock has moved.
        let sorted = events.sorted { $0.at < $1.at }
        let newest = Array(sorted.suffix(limit).reversed())
        var rows: [(day: Date, row: Row)] = []
        var index = 0
        while index < newest.count {
            let event = newest[index]
            let day = calendar.startOfDay(for: event.at)
            if event.ok, [.fetch, .sync, .crossPost].contains(event.action) {
                var end = index + 1
                while end < newest.count, newest[end].ok, newest[end].action == event.action, newest[end].dest == event.dest,
                    newest[end].siteID == event.siteID,
                    calendar.startOfDay(for: newest[end].at) == day
                {
                    end += 1
                }
                let count = end - index
                if count > 1 {
                    rows.append((day, .run(siteName: event.siteName, count: count, newest: event)))
                    index = end
                    continue
                }
            }
            rows.append((day, .event(event)))
            index += 1
        }
        var days: [Day] = []
        for (day, row) in rows {
            if let last = days.last, last.id == day {
                days[days.count - 1] = Day(id: day, title: last.title, rows: last.rows + [row])
            } else {
                days.append(Day(id: day, title: title(for: day, calendar: calendar, now: now), rows: [row]))
            }
        }
        return days
    }

    /// The events of one site, or all of them when there is no filter.
    static func events(_ events: [ActivityEvent], for siteID: UUID?) -> [ActivityEvent] {
        guard let siteID else { return events }
        return events.filter { $0.siteID == siteID }
    }

    /// The filter to use: a site that is no longer listed falls back to all sites.
    static func validFilter(_ siteID: UUID?, listed: [UUID]) -> UUID? {
        siteID.flatMap { listed.contains($0) ? $0 : nil }
    }

    /// The events that offer "Fetch again": a failed fetch that is still the newest event of a listed site. The newest
    /// is by time, and the later entry in the log wins a tie.
    static func retryable(_ events: [ActivityEvent], listed: Set<UUID>) -> Set<UUID> {
        var newest: [UUID: ActivityEvent] = [:]
        for event in events where listed.contains(event.siteID) {
            if let held = newest[event.siteID], held.at > event.at { continue }
            newest[event.siteID] = event
        }
        return Set(newest.values.filter { !$0.ok && $0.action == .fetch }.map(\.id))
    }

    static func title(for day: Date, calendar: Calendar, now: Date) -> String {
        if calendar.isDate(day, inSameDayAs: now) { return "Today" }
        if let yesterday = calendar.date(byAdding: .day, value: -1, to: now),
            calendar.isDate(day, inSameDayAs: yesterday)
        {
            return "Yesterday"
        }
        return day.formatted(date: .abbreviated, time: .omitted)
    }
}
