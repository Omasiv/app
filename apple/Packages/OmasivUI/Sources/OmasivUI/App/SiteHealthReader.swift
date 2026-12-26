import Foundation
import Observation
import OmasivKit

/// Reads each site's overview and deploy for the sites list, and keeps the results (ADR 0103, 0104). The reads run on
/// this device with no network calls of their own, except the deploy status, which asks the deploy host. A read that
/// takes too long is replaced by the reason it did not finish.
@MainActor
@Observable
public final class SiteHealthReader {
    /// Each site's counts, from its overview on this device.
    public private(set) var health: [UUID: SiteHealth] = [:]
    /// Each site's last deploy on the publish branch, from the last read of its host.
    public private(set) var deploy: [UUID: DeployHealth] = [:]
    /// When each site's host last answered.
    @ObservationIgnored private var deployRead: [UUID: Date] = [:]
    /// The read of a host that runs for each site. One whose site changed its host meanwhile is dropped.
    @ObservationIgnored private var askingDeploy: [UUID: UUID] = [:]
    @ObservationIgnored private let askDeploy: @Sendable (Site) async -> DeployHealth
    /// Sites whose overview read has not finished yet, so a slow read is not started again.
    private var reading: Set<UUID> = []
    private let client: SiteClient

    public init(client: SiteClient) {
        self.client = client
        askDeploy = { await Self.readDeploy($0, client: client) }
    }

    init(client: SiteClient, askDeploy: @escaping @Sendable (Site) async -> DeployHealth) {
        self.client = client
        self.askDeploy = askDeploy
    }

    /// How long an answer of a deploy host is shown before a page that opens asks again.
    static let deployAge: TimeInterval = 5 * 60

    /// How long one site's counts may take before the list says so instead of waiting.
    static let healthTimeout: Duration = .seconds(60)

    /// Reads each site's overview from this device, for the list's columns and grouping. Makes no network calls. Each
    /// site's counts appear as soon as they are read, and a site that takes too long (or is not set up here) shows why.
    /// Reads each site's overview. With includeDeploy, also asks each site's deploy host for its last build on the publish
    /// branch (ADR 0103), whatever its age. A page that opens uses `readDeploys` for them.
    public func refresh(sites: [Site], includeDeploy: Bool) async {
        let current = sites.filter { !reading.contains($0.id) }
        let client = self.client
        for site in current { reading.insert(site.id) }
        await withTaskGroup(of: Void.self) { group in
            for site in current {
                group.addTask {
                    // The read keeps running after the timeout, since a blocking core call cannot be cancelled.
                    // It is marked as done only when it really finishes, so a stuck site is not read again on top.
                    let value = await Self.race(
                        Self.healthTimeout,
                        fallback: .unavailable("Reading this site took too long.")
                    ) {
                        let result = await Self.measure(site, client: client)
                        await self.finishHealthRead(site.id)
                        return result
                    }
                    await self.setHealth(value, for: site.id)
                }
            }
            if includeDeploy { group.addTask { await self.readDeploys(of: sites, olderThan: 0) } }
        }
    }

    /// Asks the deploy hosts of the sites whose last build is not known, could not be read, or was read longer ago than
    /// `age` (ADR 0238). A site without a host is not asked about.
    func readDeploys(of sites: [Site], olderThan age: TimeInterval = deployAge) async {
        let due = sites.filter { site in
            guard site.deployHost != nil, askingDeploy[site.id] == nil else { return false }
            guard case .status? = deploy[site.id], let read = deployRead[site.id] else { return true }
            return Date().timeIntervalSince(read) >= age
        }
        let ask = askDeploy
        await withTaskGroup(of: Void.self) { group in
            for site in due {
                let id = UUID()
                askingDeploy[site.id] = id
                group.addTask {
                    let value = await Self.race(
                        Self.healthTimeout, fallback: .unavailable("Reading the deploy took too long.")
                    ) { await ask(site) }
                    await self.setDeploy(value, for: site.id, read: id)
                }
            }
        }
    }

    /// Drops a site's deploy result, for when its deploy settings change.
    public func forgetDeploy(_ id: UUID) {
        deploy[id] = nil
        askingDeploy[id] = nil
    }

    private func setDeploy(_ value: DeployHealth, for id: UUID, read: UUID) {
        guard askingDeploy[id] == read else { return }
        askingDeploy[id] = nil
        deployRead[id] = Date()
        deploy[id] = value
    }

    /// The last deploy on the publish branch, or why it could not be read.
    nonisolated static func readDeploy(_ site: Site, client: SiteClient) async -> DeployHealth {
        do {
            return .status(try await client.deployStatus(site))
        } catch {
            return .unavailable(AppModel.describe(error))
        }
    }

    private func setHealth(_ value: SiteHealth, for id: UUID) {
        health[id] = value
    }

    private func finishHealthRead(_ id: UUID) {
        reading.remove(id)
    }

    /// One site's counts from its overview, or why they could not be read.
    nonisolated static func measure(_ site: Site, client: SiteClient) async -> SiteHealth {
        do {
            return .measured(SiteStatus(overview: try await client.overview(site)))
        } catch {
            return .unavailable(AppModel.describe(error))
        }
    }

    /// Returns the result of work, or fallback if work has not finished within timeout. Work that is still running
    /// when the timeout passes is not cancelled, since a blocking core call cannot be; its result is dropped.
    nonisolated static func race<T: Sendable>(
        _ timeout: Duration, fallback: T,
        _ work: @escaping @Sendable () async -> T
    ) async -> T {
        await withCheckedContinuation { continuation in
            let once = OnceGate(continuation)
            Task {
                once.finish(await work())
            }
            Task {
                try? await Task.sleep(for: timeout)
                once.finish(fallback)
            }
        }
    }
}

/// Resumes a continuation once, whichever of two racing tasks finishes first.
private final class OnceGate<T: Sendable>: @unchecked Sendable {
    private let lock = NSLock()
    private var continuation: CheckedContinuation<T, Never>?

    init(_ continuation: CheckedContinuation<T, Never>) {
        self.continuation = continuation
    }

    func finish(_ value: T) {
        lock.lock()
        let next = continuation
        continuation = nil
        lock.unlock()
        next?.resume(returning: value)
    }
}
