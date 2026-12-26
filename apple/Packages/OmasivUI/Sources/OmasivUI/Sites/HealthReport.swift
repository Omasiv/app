import Foundation
import OmasivKit

/// A site's health as the page shows it (ADR 0124): its issues grouped by problem, broken things first, then what was
/// checked and what was left out.
/// A post to open from Health; in its fields when the problem is in one (ADR 0231).
struct HealthPost: Hashable {
    let path: String
    var inFields = false
}

struct HealthReport: Equatable {
    /// What a row offers besides opening its post (ADR 0231).
    enum Action: Equatable {
        case fix(LinkProblem)
        case discard(draft: String)
        /// The picture to show, by its path. The row has no post, so the row itself opens it.
        case picture(String)
    }

    struct Row: Identifiable, Equatable {
        /// The issue's position in the overview: two issues can be alike in every other way.
        let id: Int
        let title: String
        /// What is wrong, when the group's title does not already say it.
        let reason: String?
        /// Where it is: the collection and the file, or an image's path.
        let place: String?
        /// The post to open for it; nil when the problem is not in a post (ADR 0223).
        let post: HealthPost?
        var action: Action?
        /// The post's draft has put it right, and publishing it takes the row away.
        var isFixed = false
    }

    struct Group: Identifiable, Equatable {
        let id: String
        let title: String
        let rows: [Row]
        /// Something on the site does not work, as against something that could be better.
        var isBroken = false
    }

    let groups: [Group]
    /// The links to other sites that need a look, and the ones the person ignores.
    let elsewhere: [Row]
    let ignored: [Row]
    let summary: String
    /// What the check could not cover, one sentence each.
    let notes: [String]

    /// The core's checks (ADR 0063, 0080) in the order the page shows them. One not listed here goes under "Other".
    private static let order = ["missingImage", "brokenLink", "relation", "validation", "seo", "largeImage", "draft"]

    /// The most links one list shows, as the core caps its other checks.
    static let maxLinks = 500

    /// - Parameter links: the site's links. Nil when they could not be read: the overview's own list is shown, with no fixes.
    init(
        _ overview: SiteOverview, links: SiteLinks? = nil, labels: [String: String], timeZone: TimeZone = .current,
        locale: Locale = .current
    ) {
        var groups = Self.groups(
            links == nil ? overview.issues : overview.issues.filter { $0.check != "brokenLink" }, labels: labels)
        // Their ids are apart from the issues', which count from 0.
        let rows = (links?.problems ?? []).enumerated().map { (link: $1, row: Self.row($1, id: -1 - $0, labels: labels)) }
        let inside = rows.filter { $0.link.kind == "internal" }.map(\.row)
        if !inside.isEmpty {
            let at = groups.firstIndex { $0.title != "Missing images" } ?? groups.count
            groups.insert(
                Group(id: "links", title: "Broken links", rows: Array(inside.prefix(Self.maxLinks)), isBroken: true), at: at)
        }
        self.groups = groups
        let outside = rows.filter { $0.link.kind == "external" }
        elsewhere = Array(outside.filter { !$0.link.ignored }.map(\.row).prefix(Self.maxLinks))
        ignored = outside.filter(\.link.ignored).map(\.row)
        let toFix = (groups.flatMap(\.rows) + elsewhere).count { !$0.isFixed }
        summary = Self.summary(overview, toFix: toFix, timeZone: timeZone, locale: locale)
        let isCut = inside.count > Self.maxLinks || outside.count - ignored.count > Self.maxLinks
        notes = Self.notes(overview, isTruncated: overview.truncated || isCut)
    }

    private static func row(_ link: LinkProblem, id: Int, labels: [String: String]) -> Row {
        Row(
            id: id, title: link.title.isEmpty ? file(link.ref.path) : link.title,
            reason: "\(link.url): \(LinkFixText.problem(link))", place: place(link.ref, labels: labels),
            post: HealthPost(path: link.ref.path), action: .fix(link), isFixed: link.fixed)
    }

    private static func file(_ path: String) -> String { path.split(separator: "/").last.map(String.init) ?? path }

    private static func place(_ ref: EntryRef, labels: [String: String]) -> String {
        let label = labels[ref.collection].flatMap { $0.isEmpty ? nil : $0 } ?? ref.collection
        return label.isEmpty ? file(ref.path) : "\(label) · \(file(ref.path))"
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
            .map {
                Group(
                    id: $0.element.id, title: $0.element.title, rows: $0.element.rows,
                    isBroken: $0.element.rank <= order.firstIndex(of: "validation")!)
            }
    }

    private static func title(for issue: OverviewIssue) -> String {
        switch issue.check {
        case "missingImage": "Missing images"
        case "brokenLink": "Broken links"
        case "relation": "Missing related posts"
        case "validation": issue.detail
        case "seo": "No description"
        case "largeImage": "Large images"
        case "draft": "Old drafts"
        default: "Other"
        }
    }

    private static func row(_ issue: OverviewIssue, id: Int, labels: [String: String]) -> Row {
        let path = issue.hasRef ? issue.ref.path : issue.file
        let file = file(path)
        let titleSaysWhy = issue.check == "validation" || issue.check == "seo"
        let place: String? = issue.hasRef ? place(issue.ref, labels: labels) : path.isEmpty ? nil : path
        let action: Action? =
            switch issue.check {
            case "draft": issue.draft.isEmpty ? nil : .discard(draft: issue.draft)
            case "largeImage": issue.file.isEmpty ? nil : .picture(issue.file)
            default: nil
            }
        return Row(
            id: id, title: issue.title.isEmpty ? file : issue.title,
            reason: titleSaysWhy || issue.detail.isEmpty ? nil : issue.detail, place: place,
            post: issue.hasRef && !issue.ref.path.isEmpty
                ? HealthPost(path: issue.ref.path, inFields: (titleSaysWhy && issue.field != "body") || issue.check == "relation") : nil,
            action: action)
    }

    private static func summary(_ overview: SiteOverview, toFix: Int, timeZone: TimeZone, locale: Locale) -> String {
        var checked = overview.entries == 1 ? "1 entry checked" : "\(overview.entries) entries checked"
        if let date = try? Date(overview.checkedAt, strategy: .iso8601) {
            let style = Date.FormatStyle(date: .omitted, time: .shortened, locale: locale, timeZone: timeZone)
            checked += " at \(date.formatted(style))"
        }
        return toFix == 0 ? checked : "\(toFix) to fix · \(checked)"
    }

    private static func notes(_ overview: SiteOverview, isTruncated: Bool) -> [String] {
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
        if isTruncated {
            notes.append("This site is too large to check in full, so there may be more to fix.")
        }
        return notes
    }
}
