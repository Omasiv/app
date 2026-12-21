import Foundation
import OmasivKit
import OmasivSync
import Testing

@testable import OmasivUI

private let one = "https://github.com/sid/one.git"
private let two = "https://github.com/sid/two.git"
private let clash = SyncConflict(
    path: "a.md", local: "mine", remote: "theirs", localDeleted: false, remoteDeleted: false)

/// Keeps the Library and the Reader in memory.
actor FakeKeeper: RepositoryKeeper {
    var kept: [AccountRepository: RepositoryStatus] = [:]
    var refusal: OmasivError?
    /// What the next syncs and resolves answer, in order. With none left a sync succeeds.
    var answers: [Result<SyncState, OmasivError>] = []
    let gate = Gate()
    private(set) var asked: [String] = []

    func set(_ change: @Sendable (isolated FakeKeeper) -> Void) { change(self) }

    private func ask(_ what: String) async throws {
        asked.append(what)
        _ = await gate.pass()
        if let refusal { throw refusal }
    }

    func status(_ kind: AccountRepository) async throws -> RepositoryStatus { kept[kind] ?? RepositoryStatus() }
    /// What the remote answers when asked for changes from another device.
    var remoteChanged: [AccountRepository: Bool] = [:]
    func incoming(_ kind: AccountRepository, account: UUID?) async throws -> Bool {
        asked.append("incoming")
        if let refusal { throw refusal }
        return remoteChanged[kind] ?? false
    }
    func create(_ kind: AccountRepository) async throws {
        try await ask("create")
        kept[kind] = RepositoryStatus(isSet: true)
    }
    func attach(_ kind: AccountRepository, url: String, account: UUID?) async throws {
        try await ask("attach \(url)")
        kept[kind] = RepositoryStatus(isSet: true, url: url, accountID: account)
    }
    func use(_ kind: AccountRepository, url: String, account: UUID?, replacing: Bool) async throws {
        try await ask("\(replacing ? "replace" : "use") \(url)")
        kept[kind] = RepositoryStatus(isSet: true, url: url, accountID: account)
    }
    func unlink(_ kind: AccountRepository) async throws {
        try await ask("unlink")
        kept[kind] = RepositoryStatus(isSet: true)
    }
    func remove(_ kind: AccountRepository, onlyCopy: Bool) async throws {
        try await ask("remove \(onlyCopy)")
        kept[kind] = nil
    }
    func sync(_ kind: AccountRepository, account: UUID?) async throws -> SyncState {
        try await ask("sync")
        return try answer()
    }
    func resolve(
        _ kind: AccountRepository, account: UUID?, revision: String, keepingLocal: [String: Bool]
    ) async throws -> SyncState {
        try await ask("resolve \(revision) \(keepingLocal)")
        return try answer()
    }
    private func answer() throws -> SyncState {
        answers.isEmpty ? held("", []) : try answers.removeFirst().get()
    }
}

private func held(_ revision: String, _ conflicts: [SyncConflict] = [clash]) -> SyncState {
    SyncState(synced: conflicts.isEmpty, pending: Int64(conflicts.count), revision: revision, conflicts: conflicts)
}

@Suite("Where the Library and the Reader are kept")
@MainActor
struct RepositoryModelTests {
    private let keeper = FakeKeeper()
    private let account = SyncedAccount(
        host: "github.com", provider: "github", username: "sid", updatedAt: Date(timeIntervalSince1970: 1))

    private func launch(cloud: MemoryStateBacking = MemoryStateBacking(), _ keeper: FakeKeeper) async throws -> AppModel
    {
        let device = Device(cloud: cloud, repositories: keeper)
        try device.seed(DeviceState(accounts: [account]))
        let model = await device.launch()
        await model.readRepositories()
        return model
    }

    private func message(_ body: () async throws -> Void) async -> String? {
        do {
            try await body()
            return nil
        } catch { return AppModel.describe(error) }
    }

    @Test func anotherDeviceIsOfferedTheChoiceAndDownloadsNothingByItself() async throws {
        let cloud = MemoryStateBacking()
        let mac = try await launch(cloud: cloud, keeper)
        try await mac.startRepository(.library)
        #expect(mac.repositoryChoices.isEmpty)
        try await mac.attachRepository(.library, url: one, account: account.id)
        #expect(mac.offeredRepository(.library) == nil)

        let phoneKeeper = FakeKeeper()
        let phone = try await launch(cloud: cloud, phoneKeeper)
        let offer = try #require(phone.offeredRepository(.library))
        #expect(offer.url == one && offer.accountID == account.id)
        #expect(phone.offeredRepository(.reader) == nil)
        #expect(await phoneKeeper.asked.isEmpty)
        try await phone.useRepository(.library, url: offer.url, account: offer.accountID)
        #expect(await phoneKeeper.asked == ["use \(one)"])
        #expect(phone.offeredRepository(.library) == nil)
    }

    @Test func unlinkingAndRemovingLeaveTheChoice() async throws {
        let model = try await launch(keeper)
        try await model.useRepository(.reader, url: one, account: account.id)
        try await model.unlinkRepository(.reader)
        #expect(model.repositories[.reader]?.isLinked == false)
        #expect(model.offeredRepository(.reader)?.url == one)
        try await model.removeRepository(.reader, onlyCopy: true)
        #expect(model.offeredRepository(.reader)?.url == one)
    }

    @Test func aFailedChangeLeavesEverythingAsItWas() async throws {
        let model = try await launch(keeper)
        try await model.useRepository(.library, url: one, account: account.id)
        await keeper.set { $0.refusal = OmasivError(code: "network", message: "offline") }
        #expect(await message { try await model.useRepository(.library, url: two, account: account.id) } == "offline")
        #expect(await keeper.asked.last == "replace \(two)")
        #expect(model.repositories[.library]?.url == one)
        #expect(model.repositoryChoices.map(\.url) == [one])
        #expect(model.repositoryProblems[.library] == "offline")
        #expect(model.repositoryWork.isEmpty)
    }

    @Test func aSecondPressDoesNothing() async throws {
        let model = try await launch(keeper)
        await keeper.gate.arm()
        let first = Task { try await model.startRepository(.library) }
        await keeper.gate.untilHeld()
        try await model.startRepository(.library)
        #expect(model.repositoryWork[.library] == "Starting")
        await keeper.gate.open()
        try await first.value
        #expect(await keeper.asked == ["create"])
    }

    @Test func anAccountIsUsedOnlyOnItsHost() async throws {
        let model = try await launch(keeper)
        try await model.useRepository(.library, url: "https://git.example.com/a/b.git", account: account.id)
        #expect(model.repositories[.library]?.accountID == nil)
        try await model.useRepository(.library, url: one, account: nil)
        #expect(model.repositories[.library]?.accountID == account.id)
        for address in ["http://github.com/a/b", "git@github.com:a/b.git", "https://sid:secret@github.com/a/b"] {
            #expect(
                await message { try await model.useRepository(.reader, url: address, account: nil) }
                    == "Enter an https address for the repository.")
        }
    }

    @Test func conflictsWaitForTheUser() async throws {
        let model = try await launch(keeper)
        try await model.useRepository(.library, url: one, account: account.id)
        await keeper.set { $0.answers = [.success(held("r1"))] }
        try await model.syncRepository(.library)
        #expect(model.repositoryConflicts[.library]?.conflicts == [clash])
        try await model.resolveRepository(.library, keepingLocal: ["a.md": true])
        #expect(await keeper.asked.last == "resolve r1 [\"a.md\": true]")
        #expect(model.repositoryConflicts[.library] == nil)
    }

    @Test func conflictsThatMovedAreShownAgain() async throws {
        let model = try await launch(keeper)
        try await model.useRepository(.library, url: one, account: account.id)
        await keeper.set {
            $0.answers = [
                .success(held("r1")), .failure(OmasivError(code: "stale", message: "moved")), .success(held("r2")),
            ]
        }
        try await model.syncRepository(.library)
        let said = await message { try await model.resolveRepository(.library, keepingLocal: ["a.md": false]) }
        #expect(said == "Something changed since these were shown. Choose again.")
        #expect(model.repositoryConflicts[.library]?.revision == "r2")
    }
}

@Suite("What the settings say about the Library and the Reader")
struct RepositoryRowTests {
    private let now = Date(timeIntervalSince1970: 1_000_000)
    private let offer = SyncedRepository(
        id: "library", url: two, branch: "main", updatedAt: Date(timeIntervalSince1970: 1))

    private func row(_ status: RepositoryStatus, offer: SyncedRepository? = nil) -> RepositoryRow {
        RepositoryRow(kind: .library, status: status, offer: offer, now: now)
    }

    @Test func eachStateHasItsActions() {
        let linked = RepositoryStatus(isSet: true, url: one)
        #expect(row(RepositoryStatus()).actions == [.start, .choose])
        #expect(row(RepositoryStatus(), offer: offer).actions == [.useOffer, .start, .choose])
        #expect(row(linked).actions == [.sync, .replace, .unlink, .remove])
        #expect(row(linked, offer: offer).actions.first == .useOffer)
        // A copy that is only here is not replaced.
        #expect(row(RepositoryStatus(isSet: true), offer: offer).actions == [.attach, .remove])
    }

    @Test func thePhoneKeepsTheMainActionsInView() {
        let linked = row(RepositoryStatus(isSet: true, url: one))
        #expect(linked.mainActions == [.sync] && linked.menuActions == [.replace, .unlink, .remove])
        #expect(linked.swipeActions == [.remove, .sync])
        let only = row(RepositoryStatus(isSet: true))
        #expect(only.mainActions == [.attach] && only.menuActions == [.remove])
        #expect(only.swipeActions == [.remove, .attach])
        // Choosing where to keep it is the point of the page, so nothing is hidden.
        let none = row(RepositoryStatus(), offer: offer)
        #expect(none.mainActions == none.actions && none.menuActions.isEmpty && none.swipeActions.isEmpty)
    }

    @Test func theOnlyCopyHasAStrongerWarning() {
        let only = row(RepositoryStatus(isSet: true))
        #expect(only.removeTitle == "Remove for good" && only.removeMessage.contains("only copy"))
        let linked = row(RepositoryStatus(isSet: true, url: one))
        #expect(linked.removeMessage.contains("github.com/sid/one is not changed"))
        #expect(linked.replaceWarning == nil)
    }

    @Test func unsentChangesAreCounted() {
        let linked = row(RepositoryStatus(isSet: true, url: one, lastSync: now, pending: 2))
        #expect(linked.title == "github.com/sid/one")
        #expect(linked.note == "main · Synced just now · 2 changes are not sent yet")
        #expect(linked.removeMessage.hasSuffix("2 changes are not sent yet, and will be lost."))
        #expect(linked.replaceWarning == "2 changes are not sent yet, and will be lost.")
    }

    @Test func anExcerptStartsWhereTheVersionsDiffer() {
        #expect(ConflictExcerpt.text("a\nb\nc", isDeleted: false, other: "a\nx") == "b\nc")
        #expect(ConflictExcerpt.text("a", isDeleted: false, other: "a\nb") == "Nothing more than the other version")
        #expect(ConflictExcerpt.text("", isDeleted: true, other: "a") == "Deleted")
        let long = (1...9).map(String.init).joined(separator: "\n")
        #expect(ConflictExcerpt.text(long, isDeleted: false, other: "") == "1\n2\n3\n4\n5\n6\n…")
    }
}

extension RepositoryModelTests {
    @Test func theRemoteIsAskedAtMostEveryTwoMinutesAndASyncClearsIt() async throws {
        let model = try await launch(keeper)
        try await model.useRepository(.library, url: one, account: account.id)
        await keeper.set { $0.remoteChanged[.library] = true }
        await model.checkIncoming(.library)
        #expect(model.repositoryIncoming[.library] == true)
        await model.checkIncoming(.library)
        #expect(await keeper.asked.filter { $0 == "incoming" }.count == 1)
        await model.checkIncoming(.library, now: true)
        #expect(await keeper.asked.filter { $0 == "incoming" }.count == 2)
        try await model.syncRepository(.library)
        #expect(model.repositoryIncoming[.library] == false)
    }

    @Test func aRepositoryOnThisDeviceOnlyIsNeverAsked() async throws {
        let model = try await launch(keeper)
        try await model.startRepository(.reader)
        await model.checkIncoming(.reader)
        #expect(await !keeper.asked.contains("incoming"))
    }
}
