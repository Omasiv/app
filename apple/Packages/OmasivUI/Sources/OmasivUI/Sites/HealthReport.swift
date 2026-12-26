import Foundation
import OmasivKit

/// A site's health as the page shows it (ADR 0124): its issues grouped by problem, broken things first, then what was
/// checked and what was left out.
struct HealthReport: Equatable {
    struct Row: Identifiable, Equatable {
        /// The issue's position in the overview: two issues can be alike in every other way.
        let id: Int
        let title: String
        /// What is wrong, when the group's title does not already say it.
        let reason: String?
        /// Where it is: the collection and the file, or an image's path.
        let place: String?
        /// The post to open for it; nil when the problem is not in a post (ADR 0223).
        let post: String?
    }

    struct Group: Identifiable, Equatable {
        let id: String
        let title: String
        let rows: [Row]
    }

    let groups: [Group]
    let summary: String
    /// What the check could not cover, one sentence each.
    let notes: [String]

    /// The core's checks (ADR 0063, 0080) in the order the page shows them. One not listed here goes under "Other".
    private static let order = ["missingImage", "brokenLink", "validation", "seo", "largeImage", "draft"]

    init(
        _ overview: SiteOverview, labels: [String: String], timeZone: TimeZone = .current, locale: Locale = .current
    ) {
        groups = Self.groups(overview.issues, labels: labels)
        summary = Self.summary(overview, timeZone: timeZone, locale: locale)
        notes = Self.notes(overview)
    }

    private static func groups(_ issues: [OverviewIssue], labels: [String: String]) -> [Group] {
        var found: [(rank: Int, id: String, title: String, rows: [Row])] = []
        var positions: [String: Int] = [:]
        for (index, issue) in issues.enumerated() {
            let title = title(for: issue)
            let rank = order.firstIndex(of: issue.check) ?? order.count
            let id = "\(rank)-\(title)"
            let row = row(issue, id: index, labels: labels)
            if let position = positions[id] {
                found[position].rows.append(row)
            } else {
                positions[id] = found.count
                found.append((rank, id, title, [row]))
            }
        }
        // By rank, then in the order the core gave them.
        return found.enumerated()
            .sorted { ($0.element.rank, $0.offset) < ($1.element.rank, $1.offset) }
            .map { Group(id: $0.element.id, title: $0.element.title, rows: $0.element.rows) }
    }

    private static func title(for issue: OverviewIssue) -> String {
        switch issue.check {
        case "missingImage": "Missing images"
        case "brokenLink": "Broken links"
        case "validation": issue.detail
        case "seo": "No description"
        case "largeImage": "Large images"
        case "draft": "Old drafts"
        default: "Other"
        }
    }

    private static func row(_ issue: OverviewIssue, id: Int, labels: [String: String]) -> Row {
        let path = issue.hasRef ? issue.ref.path : issue.file
        let file = path.split(separator: "/").last.map(String.init) ?? path
        let titleSaysWhy = issue.check == "validation" || issue.check == "seo"
        let place: String?
        if issue.hasRef {
            let label = labels[issue.ref.collection].flatMap { $0.isEmpty ? nil : $0 } ?? issue.ref.collection
            place = label.isEmpty ? file : "\(label) · \(file)"
        } else {
            place = path.isEmpty ? nil : path
        }
        return Row(
            id: id, title: issue.title.isEmpty ? file : issue.title,
            reason: titleSaysWhy || issue.detail.isEmpty ? nil : issue.detail, place: place,
            post: issue.hasRef && !issue.ref.path.isEmpty ? issue.ref.path : nil)
    }

    private static func summary(_ overview: SiteOverview, timeZone: TimeZone, locale: Locale) -> String {
        var checked = overview.entries == 1 ? "1 entry checked" : "\(overview.entries) entries checked"
        if let date = try? Date(overview.checkedAt, strategy: .iso8601) {
            let style = Date.FormatStyle(date: .omitted, time: .shortened, locale: locale, timeZone: timeZone)
            checked += " at \(date.formatted(style))"
        }
        return overview.issues.isEmpty ? checked : "\(overview.issues.count) to fix · \(checked)"
    }

    private static func notes(_ overview: SiteOverview) -> [String] {
        var notes: [String] = []
        if overview.skipped > 0 {
            notes.append(
                overview.skipped == 1
                    ? "1 entry could not be read." : "\(overview.skipped) entries could not be read.")
        }
        if overview.unmeasured > 0 {
            notes.append(
                overview.unmeasured == 1
                    ? "1 image is not on this device, so its size was not checked."
                    : "\(overview.unmeasured) images are not on this device, so their size was not checked.")
        }
        if overview.truncated {
            notes.append("This site is too large to check in full, so there may be more to fix.")
        }
        return notes
    }
}
