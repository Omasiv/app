import Foundation
import OmasivKit

/// The Outbox's words (ADR 0253).
enum OutboxText {
    static func service(_ dest: String) -> String { CrossPostDestination(rawValue: dest)?.title ?? dest }

    /// "12 left, about 6 min", for the heading of what is going out.
    static func summary(_ jobs: [OutboxJob], seconds: Int, waitsForICloud: Bool) -> String {
        let left = jobs.filter(\.isWaiting).count
        if left == 0 { return "\(jobs.count) paused" }
        return "\(left) left, " + (waitsForICloud ? "waiting for iCloud" : duration(seconds))
    }

    static func duration(_ seconds: Int) -> String {
        if seconds < 60 { return "less than a minute" }
        let minutes = Int((Double(seconds) / 60).rounded(.up))
        if minutes < 60 { return "about \(minutes) min" }
        return "about \(minutes / 60) h" + (minutes % 60 == 0 ? "" : " \(minutes % 60) min")
    }

    /// Where a job that is going out stands, seen from a device.
    static func status(_ job: OutboxJob, device: String) -> String {
        switch job.state {
        case "sending": job.holder == device ? "Sending" : "Sending from another device"
        case "paused": "Paused"
        default: "Waiting"
        }
    }

    /// Why a job needs the user. Nil for one that does not.
    static func reason(_ job: OutboxJob) -> String? {
        let name = service(job.dest)
        switch job.state {
        case "unknown": return "It isn't known whether this was posted. Check the account first."
        case "signedOut":
            return job.code == "wrongAccount"
                ? "The \(name) sign-in is for another account." : "Signed out of \(name)."
        case "leftOut":
            switch job.code {
            case "draftPending": return "The post has changes that are not published."
            case "notFound": return "The post is no longer on the site."
            case "skipped": return "The post is marked not to go to \(name)."
            case "collectionOff", "featureOff": return "Its collection no longer posts to \(name)."
            default: return job.reason
            }
        case "failed": return job.reason.isEmpty ? "\(name) refused it." : job.reason
        default: return nil
        }
    }

    static func retry(_ job: OutboxJob) -> String { job.state == "unknown" ? "Post Again" : "Retry" }

    /// The words that removing a site adds when some of its posts have not gone out; "" when all have.
    static func removal(_ jobs: [OutboxJob], of site: UUID) -> String {
        let left = jobs.filter { $0.site == site.uuidString && ($0.isGoingOut || $0.needsUser) }.count
        if left == 0 { return "" }
        return left == 1 ? " One post in the Outbox won't be sent." : " \(left) posts in the Outbox won't be sent."
    }
}

/// A part of the Outbox as Activity lists it.
struct OutboxPart: Identifiable {
    enum Kind { case goingOut, needsUser }

    let kind: Kind
    let jobs: [OutboxJob]
    /// How many more there are than `jobs`.
    let hidden: Int
    var id: Kind { kind }

    /// The rows of what is going out before Show All.
    static let shown = 5

    /// The parts with something in them, of one site or of all.
    static func make(_ jobs: [OutboxJob], site: UUID?, showsAll: Bool) -> [OutboxPart] {
        let mine = jobs.filter { site == nil || $0.site == site?.uuidString }
        // What is being sent is first, wherever it is in the queue.
        let going = mine.filter { $0.state == "sending" } + mine.filter { $0.isGoingOut && $0.state != "sending" }
        let listed = showsAll ? going : Array(going.prefix(shown))
        return [
            OutboxPart(kind: .goingOut, jobs: listed, hidden: going.count - listed.count),
            OutboxPart(kind: .needsUser, jobs: mine.filter(\.needsUser), hidden: 0),
        ].filter { !$0.jobs.isEmpty }
    }
}
