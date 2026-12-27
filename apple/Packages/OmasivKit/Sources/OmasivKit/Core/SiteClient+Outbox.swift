import Foundation
import OmasivCore

/// Who keeps the Outbox and sends its posts (ADR 0253): the core, or a stand-in for tests.
public protocol OutboxKeeper: Sendable {
    func outbox() async throws -> Outbox
    /// Queues the posts and returns how many were new. `first` puts them before a long run.
    func outboxAdd(_ items: [OutboxItem], first: Bool, device: String) async throws -> Int
    /// What is due. The job in it is marked as being sent.
    func outboxNext(device: String, accounts: [String], sites: [String]) async throws -> OutboxDue
    /// Lets a job `outboxNext` returned wait again, not sent.
    func outboxPutBack(_ id: String) async throws
    /// Sends a job `outboxNext` returned, and records how it went. address and secret depend on the service.
    func outboxSend(_ id: String, site: Site, address: String, secret: String) async throws -> OutboxSent
    func outboxSaveLinks(_ site: Site, session: (metadata: String, credentials: String), author: (name: String, email: String))
        async throws -> OutboxLinked
    func outboxReleaseLinks(site: String) async throws
    func outboxStop() async throws
    func outboxResume() async throws
    func outboxRetry(_ ids: [String], device: String) async throws
    func outboxRemove(_ ids: [String]) async throws
    func outboxRemoveSite(_ site: String) async throws
    func outboxRecover(device: String) async throws
    func outboxUnsaved() async throws -> [OutboxRecord]
    func outboxSaved(_ id: String, rev: Int64) async throws
    func outboxMerge(_ payloads: [String]) async throws
    func outboxYield(_ payload: String) async throws
}

extension SiteClient: OutboxKeeper {
    private var outboxFile: String {
        dataDir.appendingPathComponent(Self.shellFolder, isDirectory: true).appendingPathComponent("outbox.json").path
    }

    private nonisolated static func json(_ value: some Encodable) throws -> String {
        String(decoding: try JSONEncoder().encode(value), as: UTF8.self)
    }

    /// Runs a call on the queue's file, off the main actor.
    private func onOutbox<T: Sendable>(_ call: @escaping @Sendable (_ file: String) throws -> T) async throws -> T {
        let file = outboxFile
        return try await Task.detached { try call(file) }.value
    }

    public func outbox() async throws -> Outbox {
        try await onOutbox { try CoreReply.value(Outbox.self, from: BridgeOutboxRead($0)) }
    }

    public func outboxAdd(_ items: [OutboxItem], first: Bool, device: String) async throws -> Int {
        let list = try Self.json(items)
        return try await onOutbox {
            Int(try CoreReply.check(BridgeOutboxAdd($0, list, first, device)).value) ?? 0
        }
    }

    public func outboxNext(device: String, accounts: [String], sites: [String]) async throws -> OutboxDue {
        let (accounts, sites) = (try Self.json(accounts), try Self.json(sites))
        return try await onOutbox {
            try CoreReply.value(OutboxDue.self, from: BridgeOutboxNext($0, device, accounts, sites))
        }
    }

    public func outboxPutBack(_ id: String) async throws {
        try await onOutbox { try CoreReply.empty(BridgeOutboxPutBack($0, id)) }
    }

    public func outboxSend(_ id: String, site: Site, address: String, secret: String) async throws -> OutboxSent {
        let (file, dir) = (outboxFile, folder(for: site).path)
        let user, token: String
        do {
            (user, token) = try await auth(for: site)
        } catch {
            // Nothing was sent, so the job is not in doubt.
            try await outboxPutBack(id)
            throw error
        }
        return try await Task.detached {
            try CoreReply.value(
                OutboxSent.self,
                from: BridgeOutboxSend(file, id, dir, site.branch, site.prefix, user, token, address, secret))
        }.value
    }

    public func outboxSaveLinks(
        _ site: Site, session: (metadata: String, credentials: String), author: (name: String, email: String)
    ) async throws -> OutboxLinked {
        let file = outboxFile
        return try await onSite(site) { dir, user, token in
            try CoreReply.value(
                OutboxLinked.self,
                from: BridgeOutboxSaveLinks(
                    file, site.id.uuidString, dir, site.branch, site.prefix, user, token, session.metadata,
                    session.credentials, author.name, author.email))
        }
    }

    public func outboxReleaseLinks(site: String) async throws {
        try await onOutbox { try CoreReply.empty(BridgeOutboxReleaseLinks($0, site)) }
    }

    public func outboxStop() async throws { try await onOutbox { try CoreReply.empty(BridgeOutboxStop($0)) } }

    public func outboxResume() async throws { try await onOutbox { try CoreReply.empty(BridgeOutboxResume($0)) } }

    public func outboxRetry(_ ids: [String], device: String) async throws {
        let list = try Self.json(ids)
        try await onOutbox { try CoreReply.empty(BridgeOutboxRetry($0, list, device)) }
    }

    public func outboxRemove(_ ids: [String]) async throws {
        let list = try Self.json(ids)
        try await onOutbox { try CoreReply.empty(BridgeOutboxRemove($0, list)) }
    }

    public func outboxRemoveSite(_ site: String) async throws {
        try await onOutbox { try CoreReply.empty(BridgeOutboxRemoveSite($0, site)) }
    }

    public func outboxRecover(device: String) async throws {
        try await onOutbox { try CoreReply.empty(BridgeOutboxRecover($0, device)) }
    }

    public func outboxUnsaved() async throws -> [OutboxRecord] {
        try await onOutbox { try CoreReply.value([OutboxRecord].self, from: BridgeOutboxUnsaved($0)) }
    }

    public func outboxSaved(_ id: String, rev: Int64) async throws {
        try await onOutbox { try CoreReply.empty(BridgeOutboxSaved($0, id, Int(rev))) }
    }

    public func outboxMerge(_ payloads: [String]) async throws {
        let list = try Self.json(payloads)
        try await onOutbox { try CoreReply.empty(BridgeOutboxMerge($0, list)) }
    }

    public func outboxYield(_ payload: String) async throws {
        try await onOutbox { try CoreReply.empty(BridgeOutboxYield($0, payload)) }
    }

    /// What a bulk send would do, oldest entry first. refs nil takes every published entry; dest "" is every destination.
    /// It fetches what this device does not have.
    public func outboxReview(_ site: Site, refs: [EntryRef]?, dest: String) async throws -> OutboxReview {
        let file = outboxFile
        let list = try refs.map { try Self.json($0) } ?? ""
        return try await onSite(site) { dir, user, token in
            try CoreReply.value(
                OutboxReview.self,
                from: BridgeOutboxReview(
                    file, site.id.uuidString, dir, site.branch, site.prefix, user, token, list, dest))
        }
    }
}
