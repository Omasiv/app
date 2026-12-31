import Foundation
import OmasivKit

/// One destination in the publish sheet: what it would send, and whether it is sent this time (ADR 0199).
struct CrossPublishRow: Identifiable, Equatable {
    let preview: CrossPostPreview
    let destination: CrossPostDestination
    /// This device has the account the settings name, signed in.
    let hasAccount: Bool
    /// The Outbox has this post: it waits, is being sent, or was sent and may be out (ADR 0253).
    let isQueued: Bool
    var on: Bool
    /// Text written for this entry; nil uses the collection's.
    var edited: String?
    var count: Int
    var limit: Int

    var id: String { preview.dest }

    /// "Automatically" rows start on; "Ask on each publish" rows start off. A row already posted, in the Outbox, or with
    /// no account here, starts off and cannot be turned on.
    init?(preview: CrossPostPreview, hasAccount: Bool, isQueued: Bool = false) {
        guard let d = CrossPostDestination(rawValue: preview.dest) else { return nil }
        self.preview = preview
        destination = d
        self.hasAccount = hasAccount
        self.isQueued = isQueued
        count = Int(preview.count)
        limit = Int(preview.limit)
        on = false
        // A post that skips this destination is not ticked; it can still be (ADR 0204).
        on = canTurnOn && isAuto && !preview.skipped
    }

    var isAuto: Bool { preview.mode == CrossPostMode.auto.rawValue }
    var alreadyPosted: Bool { !preview.posted.isEmpty }
    var canTurnOn: Bool { !alreadyPosted && !isQueued && hasAccount }
    var text: String { edited ?? preview.text }
    var overBy: Int { limit > 0 && count > limit ? count - limit : 0 }

    /// Why a row that is on cannot be sent as it is; nil when it can.
    var blocker: String? {
        guard on, !preview.whole else { return nil }
        // Pictures can go without text. Each warning is a picture that is left out.
        let hasPictures = Int(preview.images) > preview.warnings.count
        if !hasPictures, text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty { return "The text is empty." }
        if overBy > 0 {
            return "\(overBy) over the limit. Edit the text for this entry, or skip \(destination.title)."
        }
        return nil
    }
}

/// The rows of the publish sheet, in the core's order.
struct CrossPublishPlan: Equatable {
    var rows: [CrossPublishRow]

    init(
        previews: [CrossPostPreview], hasAccount: (CrossPostDestination) -> Bool,
        isQueued: (CrossPostDestination) -> Bool = { _ in false }
    ) {
        rows = previews.compactMap { p in
            CrossPostDestination(rawValue: p.dest).flatMap {
                CrossPublishRow(preview: p, hasAccount: hasAccount($0), isQueued: isQueued($0))
            }
        }
    }

    var chosen: [CrossPublishRow] { rows.filter(\.on) }
    /// Publishing waits until every chosen row can be sent.
    var canPublish: Bool { chosen.allSatisfy { $0.blocker == nil } }
}

extension CrossPostDestination {
    /// A post's address on the web, from what the service returned: Bluesky's at:// record becomes its bsky.app page.
    static func webAddress(ofBlueskyPost uri: String) -> String {
        let parts = uri.replacingOccurrences(of: "at://", with: "").split(separator: "/")
        guard uri.hasPrefix("at://"), parts.count == 3 else { return uri }
        return "https://bsky.app/profile/\(parts[0])/post/\(parts[2])"
    }
}
