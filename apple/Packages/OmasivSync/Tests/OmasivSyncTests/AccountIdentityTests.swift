import Foundation
import Testing

@testable import OmasivSync

private let t0 = Date(timeIntervalSince1970: 1_000)
private let t1 = Date(timeIntervalSince1970: 2_000)

private func account(
    _ username: String, host: String = "github.com", label: String? = nil, author: String = "", at time: Date = t0,
    removed: Bool = false
) -> SyncedAccount {
    SyncedAccount(
        host: host, provider: "github", username: username, label: label, authorName: author, updatedAt: time,
        removed: removed)
}

private func site(_ name: String, account: UUID? = nil, host: String = "github.com", at time: Date = t0) -> SyncedSite {
    let url = "https://\(host)/alice/\(name).git"
    var site = SyncedSite(
        id: SiteIdentity.id(url: url, branch: "main", prefix: "omasiv"), name: name, url: url, updatedAt: time)
    site.accountID = account
    return site
}

@Suite("Accounts by id")
struct AccountIdentityTests {
    @Test func theSameSignInHasTheSameIdInAnyLetterCase() {
        #expect(account("Alice", host: "GitHub.com").id == account("alice").id)
    }

    @Test func anotherUsernameOrHostIsAnotherAccount() {
        #expect(account("alice").id != account("bob").id)
        #expect(account("alice").id != account("alice", host: "gitlab.com").id)
    }

    @Test func aRecordWithoutAnIdOrLabelGetsThem() throws {
        let json = #"{"host":"github.com","provider":"github","username":"alice","updatedAt":0,"removed":false}"#
        let old = try JSONDecoder().decode(SyncedAccount.self, from: Data(json.utf8))
        #expect(old.id == account("alice").id)
        #expect(old.label == "alice@github.com")
        #expect(old.authorName.isEmpty && old.authorEmail.isEmpty)
    }

    @Test func aRecordReadsBackAsItWasWritten() throws {
        var kept = account("alice", label: "Work", author: "Alice")
        kept.authorEmail = "alice@example.com"
        #expect(try JSONDecoder().decode(SyncedAccount.self, from: JSONEncoder().encode(kept)) == kept)
    }

    @Test func twoAccountsOnOneHostBothSurviveAMerge() {
        let mac = DeviceState(accounts: [account("alice")])
        let phone = DeviceState(accounts: [account("bob", at: t1)])
        let merged = DeviceState.merged(mac, phone)
        #expect(merged.activeAccounts.map(\.username) == ["alice", "bob"])
        #expect(merged == DeviceState.merged(phone, mac))
        #expect(merged == DeviceState.merged(merged, mac))
    }

    @Test func atTheSameTimeEveryDevicePicksTheSameRecord() {
        for (x, y) in [
            (account("alice", label: "Home"), account("alice", label: "Work")),
            (account("alice", author: "A"), account("alice", author: "B")),
        ] {
            let (x, y) = (DeviceState(accounts: [x]), DeviceState(accounts: [y]))
            #expect(DeviceState.merged(x, y) == DeviceState.merged(y, x))
        }
        let x = DeviceState(sites: [site("blog", account: account("alice").id)])
        let y = DeviceState(sites: [site("blog", account: account("bob").id)])
        #expect(DeviceState.merged(x, y) == DeviceState.merged(y, x))
    }
}

@Suite("The account a site uses")
struct SiteAccountTests {
    private let alice = account("alice")
    private let bob = account("bob")

    @Test func aSiteUsesTheAccountItNames() {
        let state = DeviceState(accounts: [alice, bob])
        #expect(state.accountID(for: site("blog", account: bob.id)) == bob.id)
    }

    @Test func aSiteThatNamesNoneUsesTheOnlyAccountOnItsHost() {
        let state = DeviceState(accounts: [alice, account("alice", host: "gitlab.com"), account("eve", removed: true)])
        #expect(state.accountID(for: site("blog")) == alice.id)
        #expect(state.accountID(for: site("blog", host: "GitHub.com")) == alice.id)
    }

    @Test func withSeveralAccountsASiteThatNamesNoneUsesNone() {
        #expect(DeviceState(accounts: [alice, bob]).accountID(for: site("blog")) == nil)
    }

    @Test func anAccountOnAnotherHostIsNeverUsed() {
        let state = DeviceState(accounts: [alice])
        #expect(state.accountID(for: site("blog", host: "git.example.com")) == nil)
        #expect(state.accountID(for: site("blog", account: alice.id, host: "git.example.com")) == nil)
    }

    @Test func aSiteDoesNotMoveWhenItsAccountIsSignedOut() {
        let state = DeviceState(accounts: [account("alice", at: t1, removed: true), bob])
        #expect(state.accountID(for: site("blog", account: alice.id)) == alice.id)
    }

    @Test func namingAnAccountTouchesOnlySitesOnItsHostThatNameNone() {
        let state = DeviceState(
            accounts: [alice, bob],
            sites: [site("blog"), site("notes", account: bob.id), site("docs", host: "gitlab.com")])
        let named = state.namingAccounts(on: "github.com", as: alice.id, now: t1)
        let accounts = Dictionary(uniqueKeysWithValues: named.activeSites.map { ($0.name, $0.accountID) })
        #expect(accounts == ["blog": alice.id, "notes": bob.id, "docs": nil])
        #expect(named.activeSites.first { $0.name == "notes" }?.updatedAt == t0)
    }

    @Test func aSiteKeepsItsAccountWhenItsIdIsMigrated() {
        var old = SyncedSite(id: UUID(), name: "blog", url: "https://github.com/alice/blog.git", updatedAt: t0)
        old.accountID = alice.id
        old.deployHost = "netlify"
        let (migrated, _) = DeviceState(sites: [old]).migratingSiteIDs(now: t1)
        #expect(migrated.activeSites.first?.accountID == alice.id)
        #expect(migrated.activeSites.first?.deployHost == "netlify")
        #expect(migrated.activeSites.first?.updatedAt == t1)
    }
}
