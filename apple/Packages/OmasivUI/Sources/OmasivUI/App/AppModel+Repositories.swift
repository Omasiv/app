import Foundation
import OmasivKit
import OmasivSync

/// The Library and the Reader: where they are kept, and their syncs (ADR 0131).
extension AppModel {
    /// Reads where both are on this device. It uses no network.
    func readRepositories() async {
        for kind in AccountRepository.allCases { await readRepository(kind) }
    }

    func readRepository(_ kind: AccountRepository) async {
        do {
            repositories[kind] = try await repositoryKeeper.status(kind)
        } catch {
            repositoryProblems[kind] = Self.describe(error)
        }
    }

    /// The repository the user chose on another device, or here before, when this device does not use it.
    func offeredRepository(_ kind: AccountRepository) -> SyncedRepository? {
        guard let choice = repositoryChoices.first(where: { $0.id == kind.rawValue }) else { return nil }
        if let status = repositories[kind], status.isLinked, Self.isSame(status.url, choice.url) { return nil }
        return choice
    }

    /// Starts one on this device, with no repository behind it.
    func startRepository(_ kind: AccountRepository) async throws {
        try await change(kind, "Starting") { try await self.repositoryKeeper.create(kind) }
    }

    /// Sends what is on this device to an empty repository, and keeps them in step from then on.
    func attachRepository(_ kind: AccountRepository, url: String, account: UUID?) async throws {
        let (url, account) = try address(url, account: account)
        try await change(kind, "Connecting") {
            try await self.repositoryKeeper.attach(kind, url: url, account: account)
            try await self.share(kind, url: url, account: account)
        }
    }

    /// Downloads a repository that holds a Library or a Reader already. It takes the place of the linked one.
    func useRepository(_ kind: AccountRepository, url: String, account: UUID?) async throws {
        let (url, account) = try address(url, account: account)
        let replacing = repositories[kind]?.isLinked == true
        try await change(kind, "Downloading") {
            try await self.repositoryKeeper.use(kind, url: url, account: account, replacing: replacing)
            self.repositoryConflicts[kind] = nil
            try await self.share(kind, url: url, account: account)
        }
    }

    /// Stops syncing and keeps the copy on this device.
    func unlinkRepository(_ kind: AccountRepository) async throws {
        try await change(kind, "Unlinking") {
            try await self.repositoryKeeper.unlink(kind)
            self.repositoryConflicts[kind] = nil
        }
    }

    /// Deletes this device's copy.
    /// - Parameter onlyCopy: the user was told that there is no other copy, and agreed.
    func removeRepository(_ kind: AccountRepository, onlyCopy: Bool) async throws {
        // The core refuses to delete what was not sent, so it has to know of it.
        if kind == .library { await saveNotes() }
        try await change(kind, "Removing") {
            try await self.repositoryKeeper.remove(kind, onlyCopy: onlyCopy)
            self.repositoryConflicts[kind] = nil
        }
    }

    /// Asks the remote whether another device sent changes (ADR 0169), at most every two minutes unless `now` is set. It
    /// fetches nothing, and a failure is kept quiet: the next sync says what is wrong.
    func checkIncoming(_ kind: AccountRepository, now: Bool = false) async {
        guard let status = repositories[kind], status.isLinked, repositoryWork[kind] == nil else { return }
        if !now, let last = repositoryChecked[kind], Date().timeIntervalSince(last) < 120 { return }
        repositoryChecked[kind] = Date()
        if let incoming = try? await repositoryKeeper.incoming(kind, account: status.accountID) {
            repositoryIncoming[kind] = incoming
        }
    }

    /// Asks for both, as the app comes to the front.
    func checkIncoming() async {
        for kind in AccountRepository.allCases { await checkIncoming(kind) }
    }

    func syncRepository(_ kind: AccountRepository) async throws {
        // What is being written goes with this sync.
        if kind == .library { await saveNotes() }
        let account = repositories[kind]?.accountID
        try await change(kind, "Syncing") {
            self.show(try await self.repositoryKeeper.sync(kind, account: account), for: kind)
        }
        if repositoryConflicts[kind] == nil { repositoryIncoming[kind] = false }
    }

    /// Finishes a sync with the version the user chose for each file. When something moved since the files were shown, they
    /// are read again and the user chooses again.
    func resolveRepository(_ kind: AccountRepository, keepingLocal: [String: Bool]) async throws {
        guard let shown = repositoryConflicts[kind] else { return }
        let account = repositories[kind]?.accountID
        try await change(kind, "Syncing") {
            do {
                let state = try await self.repositoryKeeper.resolve(
                    kind, account: account, revision: shown.revision, keepingLocal: keepingLocal)
                self.show(state, for: kind)
            } catch let error as OmasivError where error.code == "stale" {
                self.show(try await self.repositoryKeeper.sync(kind, account: account), for: kind)
                guard self.repositoryConflicts[kind] != nil else { return }
                throw OmasivError(code: "stale", message: "Something changed since these were shown. Choose again.")
            }
        }
    }

    private func show(_ state: SyncState, for kind: AccountRepository) {
        repositoryConflicts[kind] = state.conflicts.isEmpty ? nil : state
    }

    /// Runs one change at a time for each of the two, and reads the result. A press while one runs does nothing.
    private func change(
        _ kind: AccountRepository, _ work: String, _ body: @MainActor () async throws -> Void
    ) async throws {
        guard repositoryWork[kind] == nil else { return }
        repositoryWork[kind] = work
        repositoryProblems[kind] = nil
        defer { repositoryWork[kind] = nil }
        do {
            try await body()
        } catch {
            repositoryProblems[kind] = Self.describe(error)
            await readRepository(kind)
            throw error
        }
        await readRepository(kind)
        // The change may have brought other files, or taken them all away.
        if kind == .library {
            await readSavedItems()
            await readNotes()
            await readMaps()
        } else if repositories[kind]?.isSet == true {
            await reader.read(keepingRead: true)
        }
    }

    /// Tells the user's other devices which repository was chosen. They ask before they download it.
    private func share(_ kind: AccountRepository, url: String, account: UUID?) async throws {
        state.upsert(
            SyncedRepository(
                id: kind.rawValue, url: url, branch: AccountRepository.branch, accountID: account, updatedAt: Date()))
        try await keepChange()
    }

    /// Checks an address and finds the account for it: the given one when it is on that host, or the only one there.
    private func address(_ text: String, account: UUID?) throws -> (String, UUID?) {
        let text = text.trimmed
        guard let url = URL(string: text), url.scheme?.lowercased() == "https", let host = url.host, !host.isEmpty,
            url.user == nil, url.password == nil
        else { throw OmasivError(code: "invalid", message: "Enter an https address for the repository.") }
        let onHost = accounts.filter { $0.host == host.lowercased() }
        let chosen = onHost.first { $0.id == account } ?? (onHost.count == 1 ? onHost[0] : nil)
        // An account chosen on another device may not be listed here. Naming it makes the user sign in to it.
        let isUnknown = account != nil && !accounts.contains { $0.id == account }
        return (text, isUnknown ? account : chosen?.id)
    }

    private static func isSame(_ a: String, _ b: String) -> Bool {
        SiteIdentity.id(url: a, branch: "", prefix: "") == SiteIdentity.id(url: b, branch: "", prefix: "")
    }
}
