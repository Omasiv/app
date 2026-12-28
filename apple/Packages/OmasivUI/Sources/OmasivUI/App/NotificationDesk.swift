import Foundation
import Observation
import OmasivKit
import OmasivSync

/// What the user can be notified about. Kept as text in the device's settings.
enum NotificationKind: String, CaseIterable {
    case crossPosts
    case builds
    case replies
}

/// A publish whose build is awaited.
struct DeployWatch: Codable, Equatable {
    let site: UUID
    let commit: String
    let since: Date
}

/// Replies to one row of My Posts that the user was not told of.
struct NewReplies: Equatable {
    let subject: MyPostSubject
    let title: String
    let count: Int
}

/// What the desk needs from the app to look for builds and replies.
@MainActor
protocol NotificationHost: AnyObject {
    var notifiedSites: [Site] { get }
    /// There is an account whose posts can have replies.
    var hasReplyAccounts: Bool { get }
    func canReach() async -> Bool
    /// How the publish ended, as `DeployOutcome` names it.
    func buildOutcome(_ watch: DeployWatch, of site: Site) async throws -> String
    /// Finds replies and keeps that they were told of, so each is found once.
    func findNewReplies() async throws -> [NewReplies]
}

/// Decides what the user is notified of, looks for it, and says it in words (ADR 0259).
@MainActor
@Observable
final class NotificationDesk {
    /// What the system allowed when it was last asked.
    private(set) var permission = NotificationPermission.notAsked
    /// The system does not start the app to look for builds and replies.
    private(set) var isRefreshOff = false
    /// Where a tap on a notification leads. The main screen goes there and clears this.
    var placeToOpen: NotificationPlace?
    private var off: Set<String>
    @ObservationIgnored weak var host: (any NotificationHost)?
    /// The publishes whose builds are awaited, one for a site.
    @ObservationIgnored private(set) var watches: [DeployWatch]
    @ObservationIgnored private let notifier: (any Notifier)?
    @ObservationIgnored private let settings: DeviceSettingsStore
    @ObservationIgnored private let watchFile: URL
    @ObservationIgnored private var repliesLooked: Date?
    @ObservationIgnored private var isLookingForReplies = false
    /// Replies were just turned on: the next look only counts what is there.
    @ObservationIgnored private var startsRepliesFromNow = false
    @ObservationIgnored private var timer: Task<Void, Never>?
    @ObservationIgnored private var sleeper: Task<Void, Never>?

    static let buildsEvery: TimeInterval = 30
    static let repliesEvery: TimeInterval = 15 * 60
    /// How long before a look is tried again that found no network.
    static let again: TimeInterval = 60
    /// A build takes about this long, so the phone asks for no turn before.
    static let buildTakes: TimeInterval = 2 * 60
    static let watchedFor: TimeInterval = 24 * 3600
    /// More posts than this with new replies share one notification.
    static let mostPosts = 3

    init(notifier: (any Notifier)?, file: URL) {
        self.notifier = notifier
        settings = DeviceSettingsStore(file: file)
        off = (try? settings.load())?.notificationsOff ?? []
        watchFile = file.deletingLastPathComponent().appendingPathComponent("deploy-watches.json")
        watches =
            (try? Data(contentsOf: watchFile)).flatMap { try? JSONDecoder().decode([DeployWatch].self, from: $0) } ?? []
        notifier?.onOpen = { [weak self] in self?.placeToOpen = $0 }
    }

    // MARK: What the settings show

    func isOn(_ kind: NotificationKind) -> Bool { !off.contains(kind.rawValue) }

    /// Replies need an account that can have some.
    func isAvailable(_ kind: NotificationKind) -> Bool { kind != .replies || host?.hasReplyAccounts == true }

    /// It holds also when it can't be saved, and is then gone at the next start.
    func set(_ kind: NotificationKind, _ on: Bool) {
        if on { off.remove(kind.rawValue) } else { off.insert(kind.rawValue) }
        let off = off
        try? settings.change { $0.notificationsOff = off.isEmpty ? nil : off }
        if kind == .builds, !on { keep([]) }
        if kind == .replies, on {
            startsRepliesFromNow = true
            Task { await look([.replies]) }
        }
    }

    /// How the settings' row stands.
    var state: String {
        guard NotificationKind.allCases.contains(where: { isOn($0) && isAvailable($0) }) else { return "Off" }
        return permission == .refused ? "Not allowed" : "On"
    }

    // MARK: The permission

    func readPermission() async {
        guard let notifier else { return }
        isRefreshOff = !notifier.canLook
        permission = await notifier.permission()
    }

    func ask() async {
        guard let notifier else { return }
        permission = await notifier.ask()
    }

    /// Asks when the user first does what can lead to a notification, if they were never asked.
    func askIfNeeded(for kind: NotificationKind) async {
        guard isOn(kind), isAvailable(kind) else { return }
        await readPermission()
        if permission == .notAsked { await ask() }
    }

    // MARK: Telling

    var isInFront: Bool { notifier?.isInFront == true }

    /// What is found in front shows in the app, and is not told later.
    func tell(_ run: OutboxRun) async {
        guard isOn(.crossPosts), let words = NotificationText.words(run) else { return }
        await send(words, .activity)
    }

    private func send(_ words: (title: String, body: String), _ place: NotificationPlace) async {
        guard let notifier, !notifier.isInFront else { return }
        await notifier.send(AppNotification(id: place.id, title: words.title, body: words.body, place: place))
    }

    /// The user opened the page that says it.
    func takeAway(_ place: NotificationPlace) { notifier?.takeAway(place.id) }

    // MARK: Builds

    /// Awaits the build of a publish from this device, in place of an earlier one of the site.
    func watch(_ site: Site, commit: String, now: Date = Date()) {
        guard isOn(.builds), site.deployHost != nil, !commit.isEmpty else { return }
        keep(watches.filter { $0.site != site.id } + [DeployWatch(site: site.id, commit: commit, since: now)])
        sleeper?.cancel()
    }

    private func keep(_ new: [DeployWatch]) {
        guard new != watches else { return }
        watches = new
        try? FileManager.default.createDirectory(
            at: watchFile.deletingLastPathComponent(), withIntermediateDirectories: true)
        try? JSONEncoder().encode(new).write(to: watchFile, options: .atomic)
    }

    /// The site's Deploys were read: what they show is not awaited any more.
    func lookAtBuild(of site: UUID, now: Date = Date()) async {
        if let watch = watches.first(where: { $0.site == site }) { await look(at: watch, now: now) }
    }

    private func look(at watch: DeployWatch, now: Date) async {
        func drop() { keep(watches.filter { $0 != watch }) }
        guard let host, let site = host.notifiedSites.first(where: { $0.id == watch.site }), site.deployHost != nil,
            now.timeIntervalSince(watch.since) < Self.watchedFor
        else { return drop() }
        // A host that can't be read is asked again the next time.
        guard let status = try? await host.buildOutcome(watch, of: site),
            let words = NotificationText.build(status, of: site.name),
            // Another look or a later publish can have ended it meanwhile.
            watches.contains(watch)
        else { return }
        drop()
        await send(words, .deploys(site.id))
    }

    // MARK: Looking

    /// Looks for what ended or arrived. False when there is no network, and then nothing was asked.
    @discardableResult
    func look(_ kinds: Set<NotificationKind> = [.builds, .replies], now: Date = Date()) async -> Bool {
        let awaited = kinds.contains(.builds) && isOn(.builds) ? watches : []
        let wantsReplies = kinds.contains(.replies) && isOn(.replies) && isAvailable(.replies)
        guard let host, !awaited.isEmpty || wantsReplies else { return true }
        // Set before the first wait, so that two looks don't tell of the same replies.
        let looksForReplies = wantsReplies && !isLookingForReplies
        if looksForReplies { isLookingForReplies = true }
        defer { if looksForReplies { isLookingForReplies = false } }
        guard await host.canReach() else { return false }
        for watch in awaited where !Task.isCancelled { await look(at: watch, now: now) }
        guard looksForReplies, !Task.isCancelled else { return true }
        repliesLooked = now
        guard let found = try? await host.findNewReplies() else { return true }
        let isSilent = startsRepliesFromNow
        startsRepliesFromNow = false
        // The switch can have been turned off meanwhile.
        if !isSilent, isOn(.replies) { await tell(found) }
        return true
    }

    private func tell(_ found: [NewReplies]) async {
        guard found.count <= Self.mostPosts else {
            return await send(NotificationText.replies(found), .myPosts)
        }
        for one in found {
            let subject = one.subject
            await send(
                NotificationText.replies(one),
                .myPost(key: subject.key, site: subject.site, collection: subject.collection, path: subject.path))
        }
    }

    /// When the phone should next be started to look. Nil when there is nothing to look for.
    func nextTurn(now: Date = Date()) -> Date? {
        var times: [Date] = []
        if isOn(.builds) { times += watches.map { $0.since.addingTimeInterval(Self.buildTakes) } }
        if isOn(.replies), isAvailable(.replies) {
            times.append((repliesLooked ?? now).addingTimeInterval(Self.repliesEvery))
        }
        return times.min().map { max($0, now) }
    }

    #if os(macOS)
        /// Looks while the app is open, also with its window closed. A wait that the Mac slept through is over when it wakes.
        func startLooking() {
            guard notifier != nil, timer == nil else { return }
            timer = Task { [weak self] in
                while let wait = await self?.lookOnTime() { await self?.sleep(wait) }
            }
        }

        private func lookOnTime() async -> TimeInterval {
            let isDue = repliesLooked.map { Date().timeIntervalSince($0) >= Self.repliesEvery } ?? true
            guard await look(isDue ? [.builds, .replies] : [.builds]) else { return Self.again }
            if !watches.isEmpty { return Self.buildsEvery }
            return repliesLooked.map { max(Self.repliesEvery - Date().timeIntervalSince($0), 1) } ?? Self.repliesEvery
        }

        private func sleep(_ wait: TimeInterval) async {
            // Keeps the timer right with the window closed while a build is awaited. The Mac can still sleep.
            let activity =
                watches.isEmpty
                ? nil
                : ProcessInfo.processInfo.beginActivity(
                    options: .userInitiatedAllowingIdleSystemSleep, reason: "Waiting for a site's build")
            defer { if let activity { ProcessInfo.processInfo.endActivity(activity) } }
            let task = Task { _ = try? await Task.sleep(for: .seconds(wait)) }
            sleeper = task
            await task.value
            sleeper = nil
        }
    #endif
}

extension NotificationPlace {
    /// The id of its notification, so that a later one of the same thing takes its place.
    var id: String {
        switch self {
        case .activity: "crossPosts"
        case .deploys(let site): "build|\(site.uuidString)"
        case .myPost(let key, _, _, _): "post|\(key)"
        case .myPosts: "posts"
        }
    }

    /// The place as a notification keeps it.
    var info: [String: String] {
        guard let json = try? JSONEncoder().encode(self) else { return [:] }
        return ["place": String(decoding: json, as: UTF8.self)]
    }

    init?(info: [AnyHashable: Any]) {
        guard let json = info["place"] as? String,
            let place = try? JSONDecoder().decode(NotificationPlace.self, from: Data(json.utf8))
        else { return nil }
        self = place
    }
}

enum NotificationText {
    /// Nil when there is nothing to tell of.
    static func words(_ run: OutboxRun) -> (title: String, body: String)? {
        if run.paused > 0 {
            let wait = run.paused == 1 ? "waits" : "wait"
            return ("Cross-posts paused", "\(run.paused) still \(wait). Open Omasiv to go on")
        }
        if run.needsUser > 0 {
            let need = run.needsUser == 1 ? "needs you" : "need you"
            return (
                "Cross-posts need you",
                run.sent > 0
                    ? "\(run.sent) sent, \(run.needsUser) \(need)"
                    : "\(run.needsUser) \(run.needsUser == 1 ? "post" : "posts") \(need)"
            )
        }
        guard run.sent > 0 else { return nil }
        return ("Cross-posts sent", run.sent == 1 ? "1 post is out" : "\(run.sent) posts are out")
    }

    /// Nil while the build has not ended.
    static func build(_ status: String, of site: String) -> (title: String, body: String)? {
        switch status {
        case "success": ("\(site) is live", "Your changes are on the site")
        case "failure": ("\(site) didn't build", "Open its log to see why")
        case "canceled": ("\(site)'s build was cancelled", "")
        default: nil
        }
    }

    static func replies(_ one: NewReplies) -> (title: String, body: String) { (count(one.count), one.title) }

    static func replies(_ all: [NewReplies]) -> (title: String, body: String) {
        ("\(count(all.reduce(0) { $0 + $1.count })) on \(all.count) posts", "")
    }

    private static func count(_ replies: Int) -> String { replies == 1 ? "1 new reply" : "\(replies) new replies" }
}
