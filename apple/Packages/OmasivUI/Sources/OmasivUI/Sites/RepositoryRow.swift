import Foundation
import OmasivKit
import OmasivSync

/// What the settings say about the Library or the Reader, and what can be done with it (ADR 0131).
struct RepositoryRow: Equatable {
    enum Action: Hashable {
        /// Use the repository the user chose on another device.
        case useOffer
        case start
        case choose
        case attach
        case sync
        case replace
        case unlink
        case remove

        var title: String {
            switch self {
            case .useOffer: "Use it here"
            case .start: "Start on this device"
            case .choose: "Use a repository"
            case .attach: "Sync with a repository"
            case .sync: "Sync now"
            case .replace: "Use another"
            case .unlink: "Unlink"
            case .remove: "Remove from this device"
            }
        }

        var symbol: String {
            switch self {
            case .useOffer, .choose: "arrow.down.circle"
            case .start: "plus.circle"
            case .attach: "link"
            case .sync: "arrow.triangle.2.circlepath"
            case .replace: "arrow.left.arrow.right"
            case .unlink: "personalhotspot.slash"
            case .remove: "trash"
            }
        }

        /// The few actions the phone keeps in view. The others are in the row's menu.
        var isMain: Bool { ![.replace, .unlink, .remove].contains(self) }
    }

    let title: String
    let note: String
    /// Where the user keeps it on their other devices, when this one does not use that.
    let offer: String?
    let actions: [Action]
    /// What the phone shows as rows, and what it keeps in the menu.
    var mainActions: [Action] { actions.filter(\.isMain) }
    var menuActions: [Action] { actions.filter { !$0.isMain } }
    /// What a swipe on the phone offers, from the edge inward, in the order of the site list: Remove, then the everyday action.
    var swipeActions: [Action] { [.remove, .sync, .attach].filter(actions.contains) }
    let removeTitle: String
    let removeMessage: String
    let unlinkMessage: String
    /// What is lost when another repository takes the place of this one. Nil when nothing is.
    let replaceWarning: String?

    init(
        kind: AccountRepository, status: RepositoryStatus, offer: SyncedRepository?, now: Date = Date(),
        locale: Locale = .current
    ) {
        let name = kind.title
        let place = Self.short(status.url)
        let waiting =
            status.pending == 0
            ? nil : status.pending == 1 ? "1 change is not sent yet" : "\(status.pending) changes are not sent yet"
        replaceWarning = waiting.map { "\($0), and will be lost." }
        unlinkMessage =
            "Your \(name) stays on this device and stops syncing. Nothing at \(place) is deleted. To sync with it again, you download it in place of this copy."
        if !status.isSet {
            title = "Not set up"
            note = "Keep your \(name) on this device, or in a git repository you own."
            actions = (offer == nil ? [] : [.useOffer]) + [.start, .choose]
            self.offer = offer.map { "You keep your \(name) at \(Self.short($0.url))." }
            removeTitle = ""
            removeMessage = ""
        } else if status.isLinked {
            title = place
            var parts = [status.branch]
            if let last = status.lastSync {
                // A sync a moment ago reads as now, also when the clock was set back.
                let style = Date.RelativeFormatStyle(presentation: .named, unitsStyle: .wide, locale: locale)
                parts.append(now.timeIntervalSince(last) < 60 ? "Synced just now" : "Synced \(last.formatted(style))")
            }
            if let waiting { parts.append(waiting) }
            note = parts.joined(separator: " · ")
            actions = (offer == nil ? [] : [.useOffer]) + [.sync, .replace, .unlink, .remove]
            self.offer = offer.map { "Your last choice, here or on another device, was \(Self.short($0.url))." }
            removeTitle = "Remove from this device"
            removeMessage =
                "The copy on this device is deleted. \(place) is not changed, so you can download it again."
                + (waiting.map { " \($0), and will be lost." } ?? "")
        } else {
            title = "On this device only"
            note = "Your \(name) has no other copy yet."
            actions = [.attach, .remove]
            self.offer = offer.map {
                "You also keep a \(name) at \(Self.short($0.url)). To use it here, remove this copy first."
            }
            removeTitle = "Remove for good"
            removeMessage =
                "This is the only copy of this \(name). Everything in it will be gone for good, and this can't be undone."
        }
    }

    /// An address without its scheme and ending, as "github.com/sid/library".
    static func short(_ url: String) -> String {
        var text = url
        if let scheme = text.range(of: "://") { text = String(text[scheme.upperBound...]) }
        return text.hasSuffix(".git") ? String(text.dropLast(4)) : text
    }
}

/// The part of a file's version that shows how it differs from the other one.
enum ConflictExcerpt {
    static let lines = 6

    static func text(_ version: String, isDeleted: Bool, other: String) -> String {
        if isDeleted { return "Deleted" }
        let mine = version.components(separatedBy: "\n")
        let theirs = other.components(separatedBy: "\n")
        let same = zip(mine, theirs).prefix { $0 == $1 }.count
        let rest = mine.dropFirst(same)
        guard rest.contains(where: { !$0.trimmed.isEmpty }) else { return "Nothing more than the other version" }
        return rest.prefix(lines).joined(separator: "\n") + (rest.count > lines ? "\n…" : "")
    }
}
