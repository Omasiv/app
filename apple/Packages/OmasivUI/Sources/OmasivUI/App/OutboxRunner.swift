import Foundation
import Observation
import OmasivKit
import OmasivSync

/// What the Outbox needs from the app: the sites and sign-ins on this device, and where to note what it did.
@MainActor
protocol OutboxHost: AnyObject {
    /// Whether this device syncs through iCloud, so that the queue is shared (ADR 0110).
    var sharesOutbox: Bool { get }
    /// The sites with a copy on this device.
    var outboxSites: [Site] { get }
    /// The address and the secret `outboxSend` takes for an account. Nil when this device has no sign-in for it.
    func outboxSignIn(dest: String, account: String) async -> (address: String, secret: String)?
    /// Runs a call while nothing else uses an account.
    func outboxUsing(dest: String, account: String, _ call: @MainActor () async throws -> Void) async throws
    func outboxSent(_ job: OutboxJob, _ sent: OutboxSent) async
    func outboxSaveLinks(_ site: Site) async throws
    /// The user sent posts.
    func outboxStarted()
    func outboxEnded(_ run: OutboxRun) async
}

/// How a run of this device ended, for its notification (ADR 0259). The counts are of the run, not of the whole queue.
struct OutboxRun: Equatable {
    var sent = 0
    var needsUser = 0
    /// What still waits because the system ended the time early.
    var paused = 0
}

/// The time the system gives a run while the app is in the background (ADR 0253).
@MainActor
protocol OutboxBackground: AnyObject {
    /// Called when the system or the user ends the time early.
    var onEnd: (() -> Void)? { get set }
    /// Asks for the time. Only after a tap: the system refuses it otherwise.
    func begin(_ progress: OutboxProgress)
    func update(_ progress: OutboxProgress)
    func finish()
}

/// How far a run is. Waiting between two posts counts, so that it moves all the time.
struct OutboxProgress: Equatable {
    var done = 0
    var total = 0
    /// The part of the next post's wait that is over, 0 to 1.
    var waited = 0.0

    var subtitle: String { "\(min(done, total)) of \(total)" }
    var fraction: Double {
        total == 0 ? 0 : min((Double(done) + min(max(waited, 0), 0.95)) / Double(total), 1)
    }
}

/// Sends the Outbox's posts, one at a time (ADR 0253). The core says what is due and keeps how it went; this waits, reads
/// the secrets, and has each job's record accepted before its post is sent.
@MainActor
@Observable
final class OutboxRunner {
    /// Every job that is not settled, in the order they go out.
    private(set) var jobs: [OutboxJob] = []
    /// About how long the waiting posts take, in seconds.
    private(set) var seconds = 0
    /// Why the queue can't be read or changed.
    private(set) var problem: String?
    /// iCloud is on and can't be reached, so posts wait.
    private(set) var waitsForICloud = false

    /// This device, as the queue names it. Read at the first use, when the app's folder is there.
    @ObservationIgnored private(set) lazy var device = readDevice()
    @ObservationIgnored private let readDevice: () -> String
    @ObservationIgnored weak var host: (any OutboxHost)?
    @ObservationIgnored private let keeper: any OutboxKeeper
    @ObservationIgnored private let records: (any CrossPostRecords)?
    @ObservationIgnored private let background: (any OutboxBackground)?
    @ObservationIgnored private var loop: Task<Void, Never>?
    @ObservationIgnored private var sleeper: Task<Void, Never>?
    @ObservationIgnored private var isStarted = false
    /// Something changed since the last look at the queue.
    @ObservationIgnored private var isWoken = false
    /// The last look at the shared records reached them.
    @ObservationIgnored private var isShared = false
    /// The sites whose links could not be saved for a reason the core does not know, such as a sign-in, until when.
    @ObservationIgnored private var linksLater: [String: Date] = [:]
    @ObservationIgnored private var progress = OutboxProgress()
    /// What this run tried to send, and what of it is out.
    @ObservationIgnored private var tried: Set<String> = []
    @ObservationIgnored private var sent: Set<String> = []
    /// The run was stopped, so its end says nothing.
    @ObservationIgnored private var isStopped = false

    /// How long before what could not be reached is tried again.
    static let again: TimeInterval = 60

    init(
        keeper: any OutboxKeeper, records: (any CrossPostRecords)?, background: (any OutboxBackground)?,
        device: @escaping () -> String
    ) {
        self.keeper = keeper
        self.records = records
        self.background = background
        self.readDevice = device
        background?.onEnd = { [weak self] in Task { await self?.endEarly() } }
    }

    // MARK: What the screens show

    /// What is sending, waiting or paused.
    var goingOut: [OutboxJob] { jobs.filter(\.isGoingOut) }
    /// What will not go out by itself.
    var needsUser: [OutboxJob] { jobs.filter(\.needsUser) }

    func job(site: UUID, path: String, dest: String) -> OutboxJob? {
        jobs.first { $0.site == site.uuidString && $0.path == path && $0.dest == dest }
    }

    // MARK: What the user does

    /// Queues posts and starts sending. It returns how many were new.
    @discardableResult
    func add(_ items: [OutboxItem], first: Bool) async throws -> Int {
        let added = try await keeper.outboxAdd(items, first: first, device: device)
        await started()
        return added
    }

    func stop() async {
        // Only a run can end: without one this would silence the next.
        isStopped = loop != nil
        await change { try await $0.outboxStop() }
    }

    /// The system ended the time in the background. It says so at once: the app can be stopped before the run ends.
    func endEarly() async {
        await AppModel.finishingInBackground {
            let before = Set(jobs.filter { $0.state == "paused" }.map(\.id))
            await stop()
            let paused = jobs.count { $0.state == "paused" && !before.contains($0.id) }
            if paused > 0 {
                await host?.outboxEnded(OutboxRun(paused: paused))
            } else {
                // Only the post being sent was left, so the run's end says how it went.
                isStopped = false
            }
        }
    }

    func resume() async {
        await change { try await $0.outboxResume() }
        await started()
    }

    func retry(_ ids: [String]) async {
        await change { [device] in try await $0.outboxRetry(ids, device: device) }
        await started()
    }

    func remove(_ ids: [String]) async { await change { try await $0.outboxRemove(ids) } }

    func removeSite(_ id: UUID) async { await change { try await $0.outboxRemoveSite(id.uuidString) } }

    /// Lets a site's links that could not be saved be tried again, after a sync or a publish.
    func releaseLinks(_ id: UUID) async {
        linksLater[id.uuidString] = nil
        guard jobs.contains(where: { $0.site == id.uuidString && !$0.linkProblem.isEmpty }) else { return }
        await change { try await $0.outboxReleaseLinks(site: id.uuidString) }
    }

    private func change(_ call: (any OutboxKeeper) async throws -> Void) async {
        do {
            try await call(keeper)
            problem = nil
        } catch {
            problem = AppModel.describe(error)
        }
        await read()
        wake()
    }

    /// After a tap that sends posts.
    private func started() async {
        isStopped = false
        await read()
        if !goingOut.isEmpty {
            background?.begin(progress)
            host?.outboxStarted()
        }
        wake()
    }

    // MARK: Running

    /// Settles what a quit left as being sent, then goes on. Call it once, when the app has read its sites.
    func start() async {
        guard !isStarted else { return }
        // Before the first post is sent: recovering later would put that one in doubt.
        await change { [device] in try await $0.outboxRecover(device: device) }
        isStarted = true
        wake()
    }

    /// Looks at the queue again: something may be due, or another device changed it.
    func wake() {
        isWoken = true
        sleeper?.cancel()
        guard isStarted, loop == nil else { return }
        loop = Task {
            await run()
            loop = nil
            if isWoken { wake() }
        }
    }

    /// Waits until nothing is left to do now. For tests.
    func settled() async {
        while let loop { await loop.value }
    }

    private func run() async {
        #if os(macOS)
            // Keeps the timers right with the window closed. The Mac can still sleep.
            let activity = ProcessInfo.processInfo.beginActivity(
                options: .userInitiatedAllowingIdleSystemSleep, reason: "Sending cross-posts")
            defer { ProcessInfo.processInfo.endActivity(activity) }
        #endif
        while true {
            isWoken = false
            let wait = await step()
            await read()
            if isWoken { continue }
            guard let wait else { break }
            // Only another device's links are left to wait for.
            if !goingOut.contains(where: \.isWaiting) {
                await ended()
                background?.finish()
            }
            if wait > 0 { await sleep(wait) }
        }
        await ended()
        progress = OutboxProgress()
        background?.finish()
    }

    /// Nothing is left to send: says how the run went, before the system can stop the app.
    private func ended() async {
        let run = OutboxRun(sent: sent.count, needsUser: jobs.count { $0.needsUser && tried.contains($0.id) })
        let isSilent = isStopped || run == OutboxRun()
        (tried, sent, isStopped) = ([], [], false)
        if !isSilent { await host?.outboxEnded(run) }
    }

    /// Does what is due and returns how long to wait before the next look; nil when nothing is left.
    private func step() async -> TimeInterval? {
        guard let host else { return nil }
        do {
            try await share()
            waitsForICloud = false
        } catch {
            waitsForICloud = !goingOut.isEmpty
            return jobs.contains { $0.isWaiting || $0.state == "posted" } ? Self.again : nil
        }
        do {
            let sites = host.outboxSites
            let due = try await keeper.outboxNext(
                device: device, accounts: await accounts(host), sites: sites.map(\.id.uuidString))
            problem = nil
            if let job = due.jobs.first {
                try await send(job, from: sites, host: host)
                return 0
            }
            let now = Date()
            let links = due.links.filter { (linksLater[$0] ?? .distantPast) <= now }
            if let site = sites.first(where: { links.contains($0.id.uuidString) }) {
                do {
                    try await host.outboxSaveLinks(site)
                } catch {
                    linksLater[site.id.uuidString] = now.addingTimeInterval(Self.again)
                }
                return 0
            }
            if due.wait < 0 {
                try? await share()
                return nil
            }
            return due.links.isEmpty ? max(TimeInterval(due.wait), 1) : Self.again
        } catch {
            await read()
            problem = AppModel.describe(error)
            return goingOut.contains(where: \.isWaiting) ? Self.again : nil
        }
    }

    /// The accounts of the waiting jobs that this device can sign in to, as the core names them.
    private func accounts(_ host: any OutboxHost) async -> [String] {
        var out: [String] = []
        let wanted = Set(((try? await keeper.outbox().jobs) ?? jobs).map { [$0.dest, $0.account] })
        for pair in wanted where await host.outboxSignIn(dest: pair[0], account: pair[1]) != nil {
            out.append(pair.joined(separator: "|"))
        }
        return out
    }

    private func send(_ job: OutboxJob, from sites: [Site], host: any OutboxHost) async throws {
        guard let site = sites.first(where: { $0.id.uuidString == job.site }),
            await host.outboxSignIn(dest: job.dest, account: job.account) != nil
        else { return try await keeper.outboxPutBack(job.id) }
        guard try await claim(job.id) else { return }
        tried.insert(job.id)
        await read()
        var failure: (any Error)?
        await AppModel.finishingInBackground {
            do {
                try await host.outboxUsing(dest: job.dest, account: job.account) {
                    // Read now: the call before can have renewed the session.
                    guard let signIn = await host.outboxSignIn(dest: job.dest, account: job.account) else {
                        return try await keeper.outboxPutBack(job.id)
                    }
                    let sent = try await keeper.outboxSend(
                        job.id, site: site, address: signIn.address, secret: signIn.secret)
                    if sent.jobs.first?.state == "posted" { self.sent.insert(job.id) }
                    await host.outboxSent(job, sent)
                }
            } catch {
                failure = error
            }
            // The other devices learn of it before the system can stop the app.
            if failure == nil { try? await share() }
        }
        if let failure {
            // It may have been sent. One that was not is waiting already, and stays as it is.
            try await keeper.outboxRecover(device: device)
            throw failure
        }
    }

    // MARK: Sharing

    /// Takes in what the other devices changed, and sends what this one did. A failure leaves both for the next time.
    private func share() async throws {
        guard let records, host?.sharesOutbox == true else {
            isShared = false
            return
        }
        do {
            let changed = try await records.changes()
            if !changed.isEmpty { try await keeper.outboxMerge(changed) }
            // A refused save can leave this device's change to be saved over the other's.
            for _ in 0..<3 {
                let unsaved = try await keeper.outboxUnsaved()
                if unsaved.isEmpty { break }
                let refused = try await records.save(
                    Dictionary(unsaved.map { ($0.id, $0.payload) }, uniquingKeysWith: { $1 }))
                for job in unsaved where refused[job.id] == nil { try await keeper.outboxSaved(job.id, rev: job.rev) }
                if !refused.isEmpty { try await keeper.outboxMerge(Array(refused.values)) }
            }
            isShared = true
        } catch is NoCloudAccount {
            isShared = false
        } catch {
            await records.startOver()
            throw error
        }
    }

    /// Has the shared record accept that this device sends the job. False when another device has it.
    private func claim(_ id: String) async throws -> Bool {
        guard isShared, let records else { return true }
        do {
            guard let mine = try await keeper.outboxUnsaved().first(where: { $0.id == id }) else {
                throw OmasivError(code: "invalid", message: "The post's place in the Outbox was not kept.")
            }
            guard let theirs = try await records.save([id: mine.payload])[id] else {
                try await keeper.outboxSaved(id, rev: mine.rev)
                return true
            }
            try await keeper.outboxYield(theirs)
            // An earlier claim of this device whose answer was lost. It is made again, so that it holds from now.
            let held = try await keeper.outbox().jobs.first { $0.id == id }
            if held?.state == "sending", held?.holder == device { try await keeper.outboxPutBack(id) }
            return false
        } catch {
            try await keeper.outboxPutBack(id)
            throw error
        }
    }

    // MARK: Waiting

    private func read() async {
        do {
            let now = try await keeper.outbox()
            jobs = now.jobs
            seconds = Int(now.seconds)
        } catch {
            problem = AppModel.describe(error)
        }
        let left = jobs.filter { $0.isGoingOut && $0.state != "paused" }.count
        // A run's total only grows: posts can be added to it.
        progress.total = max(progress.total, progress.done + left)
        progress.done = progress.total - left
        progress.waited = 0
        background?.update(progress)
    }

    private func sleep(_ wait: TimeInterval) async {
        guard !isWoken else { return }
        let task = Task { [background] in
            let start = Date()
            while !Task.isCancelled {
                let over = Date().timeIntervalSince(start)
                if over >= wait { return }
                if background != nil {
                    progress.waited = over / wait
                    background?.update(progress)
                }
                // In short steps while the system shows the progress: a task that seems to stand still can be ended.
                try? await Task.sleep(for: .seconds(background == nil ? wait - over : min(5, wait - over)))
            }
        }
        sleeper = task
        await task.value
        sleeper = nil
    }
}

extension OutboxJob: @retroactive Identifiable {
    var isWaiting: Bool { state == "waiting" || state == "sending" }
    var isGoingOut: Bool { isWaiting || state == "paused" }
    var needsUser: Bool { ["failed", "signedOut", "unknown", "leftOut"].contains(state) }
    /// The post's address on the web; nil before it is made.
    var address: URL? {
        url.isEmpty ? nil : URL(string: CrossPostDestination.webAddress(ofBlueskyPost: url))
    }
}

/// This device's own id for the Outbox. It is left out of backups: a new device set up from one must not pass for the old
/// one, or both could believe that they send the same post.
enum OutboxDevice {
    static func id(in folder: URL) -> String {
        var file = folder.appendingPathComponent("outbox-device")
        if let known = try? String(contentsOf: file, encoding: .utf8), UUID(uuidString: known) != nil { return known }
        let made = UUID().uuidString
        try? FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
        try? made.write(to: file, atomically: true, encoding: .utf8)
        var values = URLResourceValues()
        values.isExcludedFromBackup = true
        try? file.setResourceValues(values)
        return made
    }
}
