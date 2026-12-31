import Foundation
import OmasivKit
import OmasivSync

/// The accounts on the services a site can use (ADR 0128). A secret is saved before its record, so that a listed account
/// is one that was saved.
extension AppModel {
    /// An account's secret from this device's keychain, for a call that needs it (ADR 0197). Nil when it is not here.
    func serviceSecret(_ account: SyncedServiceAccount) async -> GitCredential? {
        guard let service = Service(rawValue: account.service) else { return nil }
        return try? await credentials.load(key: service.secretKey(account.id))
    }

    /// Keeps the Bluesky tokens a post refreshed, so the account stays signed in. The session's end is kept.
    func keepBlueskySession(_ account: SyncedServiceAccount, metadata: String, credentials: String) async {
        guard !metadata.isEmpty, !credentials.isEmpty, let old = await serviceSecret(account) else { return }
        try? await self.credentials.save(
            GitCredential(provider: old.provider, username: metadata, token: credentials, expiresAt: old.expiresAt),
            key: Service.bluesky.secretKey(account.id))
    }

    // MARK: - Standard.site (ADR 0206, 0207)

    /// The Bluesky account Standard.site publishes from, and its sign-in; nil without one.
    func blueskySignIn() async -> (account: SyncedServiceAccount, session: (metadata: String, credentials: String))? {
        guard let account = services.first(where: { $0.service == Service.bluesky.rawValue && !$0.removed }),
            let secret = await serviceSecret(account)
        else { return nil }
        return (account, (secret.username, secret.token))
    }

    /// Publishes a draft of the site's own files, such as its settings.
    func publish(
        _ site: Site, draft: String, message: String, expectTip: String, author: (name: String, email: String)
    ) async throws {
        let commit = try await client.publish(
            site, draft: draft, message: message, expectTip: expectTip, author: author)
        published(site, commit: commit)
        if draft == SiteClient.collectionsDraft { siteContents[site.id, default: 0] += 1 }
    }

    /// The key a post's waiting record is kept under.
    static func recordKey(_ site: Site, _ path: String) -> String { "\(site.id)|\(path)" }

    /// Publishes a draft that holds posts, with the Bluesky sign-in for their Standard.site records: the tokens it hands
    /// back are kept, and each post whose record is waiting is noted for its card.
    /// resolve gives the version chosen for each file that changed on both sides (ADR 0220).
    func publishPost(
        _ site: Site, draft: String, expectTip: String, author: (name: String, email: String),
        resolve: [String: VersionChoice] = [:]
    ) async throws {
        let out = try await usingBluesky { signIn in
            let out = try await holdingPosts(of: site) {
                try await self.client.publishPost(
                    site, draft: draft, message: "", expectTip: expectTip, session: signIn?.session ?? ("", ""),
                    author: author, resolve: resolve)
            }
            if let account = signIn?.account, let records = out.records {
                await keepBlueskySession(account, metadata: records.metadata, credentials: records.credentials)
            }
            return out
        }
        published(site, commit: out.commit)
        await outbox.releaseLinks(site.id)
        guard let records = out.records else { return }
        for o in records.outcomes {
            let key = Self.recordKey(site, o.path)
            recordsWaiting[key] = Self.recordWaiting(o)
        }
    }

    /// Publishes a site's drafts in one push (ADR 0212), keeping the Bluesky tokens and noting each waiting record, as
    /// publishPost does.
    func publishBatch(_ site: Site, drafts: [Draft], author: (name: String, email: String)) async throws {
        let out = try await usingBluesky { signIn in
            let out = try await holdingPosts(of: site) {
                try await self.client.publishBatch(
                    site, drafts: drafts.map { ($0.name, $0.tip) }, session: signIn?.session ?? ("", ""), author: author)
            }
            if let account = signIn?.account, let records = out.records {
                await keepBlueskySession(account, metadata: records.metadata, credentials: records.credentials)
            }
            return out
        }
        published(site, commit: out.commit)
        await outbox.releaseLinks(site.id)
        guard let records = out.records else { return }
        for o in records.outcomes {
            recordsWaiting[Self.recordKey(site, o.path)] = Self.recordWaiting(o)
        }
    }

    private func published(_ post: PostDraft, of site: Site) async -> Entry? {
        if let file = post.file { return try? await client.siteFile(site, name: file.name).entry }
        return try? await client.entry(site, path: post.path)
    }

    /// Publishes with the site's open posts held: what is typed in them meanwhile is saved after it, on the version the
    /// site then has (ADR 0221).
    func holdingPosts<T>(of site: Site, _ publish: @MainActor () async throws -> T) async throws -> T {
        // Held here too, so a post closed meanwhile still saves.
        let posts = openPosts.filter { $0.siteID == site.id }.compactMap(\.draft)
        for post in posts { await post.hold() }
        do {
            let out = try await publish()
            for post in posts {
                post.resume(on: post.isNew ? nil : await published(post, of: site))
                await post.settle()
            }
            return out
        } catch {
            for post in posts {
                post.resume(on: nil)
                await post.settle()
            }
            throw error
        }
    }

    /// Why a record is waiting, or nil when it is written (or removed).
    nonisolated static func recordWaiting(_ o: RecordOutcome) -> String? {
        switch o.state {
        case "pending": return o.detail.isEmpty ? "The record could not be written." : o.detail
        case "signedOut": return "Not signed in to Bluesky, which Standard.site publishes from."
        default: return nil
        }
    }

    /// Each cross-post destination's status for a site, in the form's terms (ADR 0197).
    func crossPostStatuses(_ site: Site) async throws -> [CrossPostDestination: CrossPostStatus] {
        let client = client
        async let b = client.blueskyStatus(site)
        async let f = client.fediverseStatus(site)
        async let m = client.micropubStatus(site)
        async let v = client.devtoStatus(site)
        let (bs, fs, ms, vs) = try await (b, f, m, v)
        return [
            .bluesky: CrossPostStatus(
                on: bs.on, problem: bs.problem, settings: .init(bs.settings), suggestion: .init(bs.suggestion)),
            .fediverse: CrossPostStatus(
                on: fs.on, problem: fs.problem, settings: .init(fs.settings), suggestion: .init(fs.suggestion)),
            .micropub: CrossPostStatus(
                on: ms.on, problem: ms.problem, settings: .init(ms.settings), suggestion: .init(ms.suggestion)),
            .devto: CrossPostStatus(
                on: vs.on, problem: vs.problem, settings: .init(vs.settings), suggestion: .init(vs.suggestion)),
        ]
    }

    /// The account on this device that a destination's settings name, when there is one.
    func crossPostAccount(_ d: CrossPostDestination, identity: String) -> SyncedServiceAccount? {
        services.first { $0.service == d.service.rawValue && !$0.removed && CrossPostForm.names($0, identity, for: d) }
    }

    // MARK: - Micropub and dev.to

    /// Checks a token with its endpoint and keeps it. The same endpoint added again replaces the saved token.
    @discardableResult
    public func addMicropub(endpoint: String, token: String) async throws -> SyncedServiceAccount {
        let endpoint = try Self.httpsEndpoint(endpoint, allowsQuery: true)
        let token = try Self.entered(token, "Enter the Micropub token.")
        let got = try await serviceReader.micropubSignIn(endpoint: endpoint, token: token)
        return try await keepService(
            .micropub, identity: got.endpoint, label: got.label, address: got.endpoint,
            secret: GitCredential(provider: Service.micropub.rawValue, username: "", token: token))
    }

    /// Checks a key with dev.to and keeps it. A key for an account that is already here replaces the saved one, and the
    /// account keeps its name unless a new one is given.
    @discardableResult
    public func addDevto(key: String, label: String) async throws -> SyncedServiceAccount {
        let key = try Self.entered(key, "Enter the dev.to key.")
        let user = try await serviceReader.devtoSignIn(key: key)
        let label = label.trimmed
        return try await keepService(
            .devto, identity: user, label: label.isEmpty ? user : label, renames: !label.isEmpty,
            secret: GitCredential(provider: Service.devto.rawValue, username: user, token: key))
    }

    /// Replaces a Micropub token or a dev.to key with a new one for the same account.
    public func replaceSecret(_ secret: String, for account: SyncedServiceAccount) async throws {
        let identity: String
        switch Service(rawValue: account.service) {
        case .micropub:
            let token = try Self.entered(secret, "Enter the Micropub token.")
            identity = try await serviceReader.micropubSignIn(endpoint: account.address, token: token).endpoint
        case .devto:
            identity = try await serviceReader.devtoSignIn(key: Self.entered(secret, "Enter the dev.to key."))
        default: return
        }
        guard account.identity == identity else { throw Self.differentAccount }
        // Read again, because the account may have been removed while the service answered.
        guard let current = services.first(where: { $0.id == account.id }) else { throw Self.removedAccount }
        try await keep(
            GitCredential(provider: account.service, username: identity, token: secret.trimmed), as: current)
    }

    // MARK: - Object storage

    /// Keeps a storage and its keys. The keys are not checked here, because they cannot be without a bucket.
    @discardableResult
    public func addStorage(
        label: String, endpoint: String, region: String, accessKey: String, secret: String
    ) async throws -> SyncedServiceAccount {
        let record = try Self.storage(UUID(), label: label, endpoint: endpoint, region: region)
        guard !accessKey.trimmed.isEmpty, !secret.trimmed.isEmpty else {
            throw OmasivError(code: "invalid", message: "Enter both keys.")
        }
        return try await keep(Self.storageKeys(accessKey, secret), as: record)
    }

    /// Changes a storage. Empty keys keep the saved ones, which are only ever sent to the server they were entered for.
    public func updateStorage(
        _ storage: SyncedServiceAccount, label: String, endpoint: String, region: String, accessKey: String,
        secret: String
    ) async throws {
        guard let current = services.first(where: { $0.id == storage.id }) else { throw Self.removedAccount }
        let record = try Self.storage(storage.id, label: label, endpoint: endpoint, region: region)
        switch (accessKey.trimmed.isEmpty, secret.trimmed.isEmpty) {
        case (false, false):
            try await keep(Self.storageKeys(accessKey, secret), as: record)
        case (true, true):
            guard Self.origin(record.address) == Self.origin(current.address) else {
                throw OmasivError(code: "invalid", message: "Enter both keys for the new endpoint.")
            }
            try await keep(nil, as: record)
        default:
            throw OmasivError(code: "invalid", message: "Enter both keys, or leave both empty.")
        }
    }

    /// Reads the first page of a bucket's list with the saved keys. It writes nothing.
    public func testStorage(_ storage: SyncedServiceAccount, bucket: String) async throws {
        let bucket = try Self.entered(bucket, "Enter a bucket.")
        guard let keys = try await credentials.load(key: GitCredential.key(service: storage.id)) else {
            throw OmasivError(code: "invalid", message: "This device has no keys for \(storage.label).")
        }
        try await serviceReader.storageTest(
            endpoint: storage.address, region: storage.region, accessKey: keys.username, secret: keys.token,
            bucket: bucket)
    }

    /// This device's keys for a site's buckets: each target gets the storage account whose endpoint is the target's (ADR
    /// 0202). The keys go to the account's own endpoint, whatever the site's settings say beyond the match. A target
    /// without an account, or whose keys are not on this device, has none.
    func storageIdentities(for media: [SchemaMedia]) async -> [MediaS3Identity] {
        let accounts = services.filter { $0.service == Service.storage.rawValue && !$0.removed }
        var found: [MediaS3Identity] = []
        for target in media where target.storage == "s3" {
            guard let endpoint = target.s3?.endpoint.trimmed, !endpoint.isEmpty else { continue }
            for account in accounts where Self.origin(account.address) == Self.origin(endpoint) {
                guard let keys = await serviceSecret(account) else { continue }
                found.append(
                    MediaS3Identity(
                        target: target.name, endpoint: account.address, region: account.region,
                        accessKey: keys.username, secret: keys.token))
                break
            }
        }
        return found
    }

    private static func storage(
        _ id: UUID, label: String, endpoint: String, region: String
    ) throws -> SyncedServiceAccount {
        let label = try entered(label, "Enter a name for the storage.")
        guard !endpoint.contains("<") else {
            throw OmasivError(code: "invalid", message: "Replace <account> in the endpoint with your own.")
        }
        let endpoint = try httpsEndpoint(endpoint)
        var region = region.trimmed
        if region.isEmpty, URL(string: endpoint)?.host?.hasSuffix(".r2.cloudflarestorage.com") == true {
            region = "auto"
        }
        return SyncedServiceAccount(
            id: id, service: Service.storage.rawValue, identity: "", label: label, address: endpoint, region: region,
            updatedAt: Date())
    }

    private static func storageKeys(_ accessKey: String, _ secret: String) -> GitCredential {
        GitCredential(provider: Service.storage.rawValue, username: accessKey.trimmed, token: secret.trimmed)
    }

    // MARK: - Every service

    /// Whether this device has the account's secret. One that came from another device may not be here.
    public func hasSecret(for account: SyncedServiceAccount) async -> Bool {
        guard let service = Service(rawValue: account.service) else { return false }
        return (try? await credentials.load(key: service.secretKey(account.id))) != nil
    }

    /// When this device's Bluesky sign-in ends. Nil for the other services, whose secrets do not end by themselves.
    func sessionEnd(of account: SyncedServiceAccount) async -> Date? {
        guard account.service == Service.bluesky.rawValue else { return nil }
        return (try? await credentials.load(key: GitCredential.key(session: account.id)))?.expiresAt
    }

    /// The names of the sites that use each account, from the settings in their clones. It uses no network, and a site
    /// that cannot be read here names none.
    func serviceUses() async -> [UUID: [String]] {
        var found: [(name: String, services: SiteServices)] = []
        for site in sites {
            if let services = try? await serviceReader.siteServices(site) { found.append((site.name, services)) }
        }
        return ServiceAccounts.uses(of: services, in: found)
    }

    /// Whether removing an account here removes its secret from the user's other devices, as `isDeployTokenShared` says
    /// for a token.
    func isServiceShared(_ account: SyncedServiceAccount) async -> Bool {
        guard let service = Service(rawValue: account.service) else { return false }
        return (try? await credentials.isShared(key: service.secretKey(account.id))) ?? true
    }

    /// Removes an account from this device and from the other devices that sync. When its secret cannot be deleted it
    /// stays listed.
    public func removeService(_ account: SyncedServiceAccount) async throws {
        guard let service = Service(rawValue: account.service),
            var record = services.first(where: { $0.id == account.id })
        else { return }
        try await credentials.remove(key: service.secretKey(record.id))
        record.removed = true
        record.updatedAt = Date()
        state.upsert(record)
        try await keepChange()
        await myPosts.forget(account)
        replyDrafts.forget(identity: account.identity)
    }

    /// Deletes this device's secrets of accounts that were removed on another device. One in iCloud Keychain is left
    /// alone: the other device deleted it there, so one that is here now is newer.
    func deleteRemovedSecrets() async {
        for account in state.services where account.removed {
            guard let service = Service(rawValue: account.service) else { continue }
            let key = service.secretKey(account.id)
            guard (try? await credentials.isShared(key: key)) == false,
                !savingServices.contains(account.id),
                state.services.first(where: { $0.id == account.id })?.removed == true
            else { continue }
            do {
                try await credentials.remove(key: key)
            } catch {
                logRemovalFailure(error)
            }
        }
    }

    /// Keeps an account its service names. One that is already here keeps its id, and its name unless `renames` is set.
    func keepService(
        _ service: Service, identity: String, label: String, address: String = "", renames: Bool = false,
        secret: GitCredential
    ) async throws -> SyncedServiceAccount {
        let id = SyncedServiceAccount.id(service: service.rawValue, identity: identity)
        let saved = services.first { $0.id == id }
        let record = SyncedServiceAccount(
            id: id, service: service.rawValue, identity: identity,
            label: renames ? label : saved?.label ?? label, address: address, updatedAt: Date())
        return try await keep(secret, as: record)
    }

    /// Saves a secret, when there is a new one, and then the record.
    @discardableResult
    private func keep(
        _ secret: GitCredential?, as record: SyncedServiceAccount
    ) async throws -> SyncedServiceAccount {
        guard let service = Service(rawValue: record.service) else { return record }
        var record = record
        savingServices.insert(record.id)
        defer { savingServices.remove(record.id) }
        if let secret { try await credentials.save(secret, key: service.secretKey(record.id)) }
        record.updatedAt = Date()
        state.upsert(record)
        try await keepChange()
        return record
    }

    static let differentAccount = OmasivError(code: "wrongAccount", message: "That is a different account.")
    private static let removedAccount = OmasivError(
        code: "invalid", message: "This account was removed. Add it again instead.")

    private static func entered(_ text: String, _ missing: String) throws -> String {
        guard !text.trimmed.isEmpty else { throw OmasivError(code: "invalid", message: missing) }
        return text.trimmed
    }

    private static func httpsEndpoint(_ text: String, allowsQuery: Bool = false) throws -> String {
        guard let url = URL(string: text.trimmed), url.scheme?.lowercased() == "https", url.host?.isEmpty == false
        else { throw OmasivError(code: "invalid", message: "The endpoint must start with https://.") }
        // The endpoint is synced and shown, so it must not hold a secret.
        let names = URLComponents(url: url, resolvingAgainstBaseURL: false)?.queryItems?.map { $0.name.lowercased() }
        let hasSecret = names?.contains { name in ["token", "password", "secret", "key"].contains(where: name.contains) }
        guard url.user == nil, url.password == nil, url.fragment == nil, allowsQuery || url.query == nil,
            hasSecret != true
        else {
            throw OmasivError(code: "invalid", message: "Leave names, passwords and tokens out of the endpoint.")
        }
        return text.trimmed
    }

    private static func origin(_ address: String) -> String {
        guard let url = URL(string: address), let host = url.host else { return address }
        return "\(host.lowercased()):\(url.port ?? 443)"
    }
}

extension String {
    var trimmed: String { trimmingCharacters(in: .whitespacesAndNewlines) }
}
