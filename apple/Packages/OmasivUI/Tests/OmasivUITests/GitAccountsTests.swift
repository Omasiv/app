import Foundation
import OmasivKit
import OmasivSync
import Testing

@testable import OmasivUI

private func account(
    _ username: String, host: String = "github.com", provider: String = "github", name: String = "", email: String = ""
) -> SyncedAccount {
    SyncedAccount(
        host: host, provider: provider, username: username, authorName: name, authorEmail: email,
        updatedAt: Date(timeIntervalSince1970: 0))
}

private func site(_ name: String, _ account: SyncedAccount?, host: String = "github.com") -> Site {
    Site(name: name, url: "https://\(host)/a/\(name).git", accountID: account?.id)
}

@Suite("What the Git accounts page says")
struct GitAccountsTests {
    private let alice = account("alice")
    private let bob = account("bob")

    private func rows(
        _ accounts: [SyncedAccount], sites: [Site] = [], missing: [SyncedAccount] = [],
        checks: [UUID: AccountCheck] = [:], shared: Bool = false,
        repositories: [AccountRepository: RepositoryStatus] = [:]
    ) -> [GitAccounts.Row] {
        GitAccounts(
            accounts: accounts, sites: sites, present: Set(accounts.map(\.id)).subtracting(missing.map(\.id)),
            checks: checks, shared: shared ? Set(accounts.map(\.id)) : [], repositories: repositories
        ).rows
    }

    @Test func theStateSaysWhatTheUserHasToDo() {
        let pasted = account("carol", host: "git.example.com", provider: "token")
        #expect(rows([alice])[0].state == .signedIn)
        #expect(rows([alice], checks: [alice.id: .unknown])[0].state == .signedIn)
        #expect(rows([alice], checks: [alice.id: .working(avatar: nil)])[0].state == .signedIn)
        #expect(rows([alice], checks: [alice.id: .refused])[0].state == .expired)
        #expect(rows([alice], missing: [alice], checks: [alice.id: .refused])[0].state == .missing)
        #expect(rows([pasted], checks: [pasted.id: .unknown])[0].state == .token)
        #expect(rows([pasted], missing: [pasted])[0].state == .missing)
        #expect(
            [SignInState.signedIn, .token, .expired, .missing].map(\.title)
                == ["Signed in", "Token", "Sign-in expired", "Needs sign-in"])
    }

    @Test func thePictureIsTheOneTheHostGave() {
        let picture = URL(string: "https://example.com/a.png")
        #expect(rows([alice], checks: [alice.id: .working(avatar: picture)])[0].avatar == picture)
        #expect(rows([alice])[0].avatar == nil)
    }

    @Test func theLibraryAndTheReaderCountAsUses() {
        func linked(_ account: SyncedAccount?) -> RepositoryStatus {
            RepositoryStatus(isSet: true, url: "https://github.com/a/own.git", accountID: account?.id)
        }
        let both = rows(
            [alice, bob], sites: [site("Docs", bob)], repositories: [.library: linked(bob), .reader: linked(bob)])
        #expect(both.map(\.uses) == ["No sites", "Library, Reader, Docs"])
        #expect(both[1].identityUses == "All sites")
        #expect(both[0].signOutMessage.hasPrefix("You can sign in again later."))
        #expect(both[1].signOutMessage.hasPrefix("Your Library, your Reader and Docs use this account."))

        let one = rows([alice], repositories: [.library: linked(alice), .reader: linked(nil)])[0]
        #expect(one.uses == "Library" && one.identityUses == "No sites")
        #expect(one.signOutMessage.hasPrefix("Your Library uses this account. It stays on this device"))
        // On this device only, so no account is used.
        #expect(rows([alice], repositories: [.library: RepositoryStatus(isSet: true)])[0].uses == "No sites")
    }

    @Test func eachAccountNamesTheSitesThatUseIt() {
        let sites = [site("Field Notes", alice), site("Darkroom", alice), site("Docs", bob), site("Public", nil)]
        let rows = rows([alice, bob, account("eve")], sites: sites)
        #expect(rows.map(\.uses) == ["Field Notes, Darkroom", "Docs", "No sites"])
        #expect(rows.map(\.identityUses) == ["All sites except Docs", "Docs", "No sites"])
        #expect(rows.map(\.isDefault) == [true, false, false])
    }

    @Test func oneAccountIsForAllSites() {
        #expect(rows([alice], sites: [site("Blog", alice)])[0].identityUses == "All sites")
        #expect(rows([alice])[0].identityUses == "No sites")
    }

    @Test func theDefaultIsTheAccountMostSitesUse() {
        let sites = [site("a", bob), site("b", bob), site("c", alice)]
        #expect(GitAccounts.defaultAccount([alice, bob], sites: sites) == bob)
        #expect(GitAccounts.defaultAccount([alice, bob], sites: []) == alice)
        #expect(GitAccounts.defaultAccount([], sites: sites) == nil)
    }

    @Test func theAuthorIsShownWhenThereIsOne() {
        let both = account("a", name: "Alice", email: "alice@example.com")
        #expect(rows([both])[0].commitsAs == "commits as Alice <alice@example.com>")
        #expect(rows([account("a", name: "Alice")])[0].commitsAs == "commits as Alice")
        #expect(rows([account("a", email: "alice@example.com")])[0].commitsAs == "commits as <alice@example.com>")
        #expect(rows([alice])[0].commitsAs == nil)
    }

    @Test func signingOutSaysWhatHappensToTheSites() {
        func message(_ names: [String], shared: Bool = false) -> String {
            rows([alice], sites: names.map { site($0, alice) }, shared: shared)[0].signOutMessage
        }
        #expect(
            message(["Field Notes", "Darkroom"])
                == "Field Notes and Darkroom use this account. They stay on this device, and signing in to it again reconnects them."
        )
        #expect(
            message(["Blog"], shared: true)
                == "Blog uses this account. It stays on this device, and signing in to it again reconnects it. Your other devices are signed out too."
        )
        #expect(message(["A", "B", "C"]).hasPrefix("A, B and C use this account."))
        #expect(message(["A", "B", "C", "D"]).hasPrefix("A, B and 2 more use this account."))
        #expect(message([]) == "You can sign in again later.")
        #expect(message([], shared: true) == "You can sign in again later. Your other devices are signed out too.")
    }

    @Test func initialsComeFromTheNameBeforeAnAt() {
        #expect(GitAccounts.initials("alice") == "AL")
        #expect(GitAccounts.initials("sam@example.com") == "SA")
        #expect(GitAccounts.initials("x") == "X")
    }

    @Test func signingInAsSomeoneElseIsPointedOut() {
        #expect(GitAccounts.noteAfterSignIn(wanted: alice, got: account("Alice")) == nil)
        #expect(
            GitAccounts.noteAfterSignIn(wanted: alice, got: bob)
                == "You signed in as bob. alice still needs signing in.")
    }
}

@Suite("Choosing a site's account")
struct SiteAccountChoiceTests {
    private let alice = account("alice")
    private let bob = account("bob")
    private let other = account("alice", host: "gitlab.com", provider: "gitlab")

    private func choice(_ used: SyncedAccount?, _ accounts: [SyncedAccount]) -> SiteAccountChoice {
        SiteAccountChoice(site: site("blog", used, host: "GitHub.com"), accounts: accounts)
    }

    @Test func itShowsOnlyWhenThereIsSomethingToChoose() {
        #expect(choice(alice, [alice, other]).isShown == false)
        #expect(choice(alice, [alice, bob]).isShown)
        #expect(choice(nil, [alice, bob]).isShown)
        #expect(choice(nil, [other]).isShown == false)
    }

    @Test func itShowsWhenTheSitesAccountIsSignedOut() {
        #expect(choice(alice, [bob]).isShown)
        #expect(choice(alice, [bob]).signedOut)
        #expect(choice(alice, []).isShown)
        #expect(choice(alice, [alice, bob]).signedOut == false)
        #expect(choice(nil, [alice, bob]).signedOut == false)
    }

    @Test func onlyAccountsOnTheSitesHostAreOffered() {
        #expect(choice(nil, [alice, bob, other]).options == [alice, bob])
    }
}
