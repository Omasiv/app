import Foundation
import OmasivKit
import OmasivSync
import Testing

@testable import OmasivUI

/// The browser page. It answers each time with the next answer, or closes without one.
@MainActor
private final class FakeBrowser: BrowserSignIn {
    var answers: [String]
    private(set) var opened: [(url: String, privately: Bool)] = []

    init(_ answers: [String]) { self.answers = answers }

    func open(_ url: URL, privately: Bool) async throws -> URL {
        opened.append((url.absoluteString, privately))
        guard !answers.isEmpty else { throw CancellationError() }
        return URL(string: answers.removeFirst())!
    }
}

private let firstDID = "did:plc:aaaaaaaaaaaaaaaaaaaaaaaa"
private let approved = "com.omasiv:/oauth/callback?code=c1&state=st&iss=https%3A%2F%2Fpds.example"

@Suite("Signing in through the browser")
@MainActor
struct ServiceSignInTests {
    private let services = FakeServices()

    private func launch() async -> (Device, AppModel) {
        var device = Device()
        device.services = services
        return (device, await device.launch())
    }

    private func signIn(
        _ service: Service, _ model: AppModel, _ browser: FakeBrowser, again: SyncedServiceAccount? = nil
    ) -> ServiceSignIn {
        ServiceSignIn(service: service, model: model, browser: browser, again: again)
    }

    @Test func aFediverseAccountIsAdded() async throws {
        let (device, model) = await launch()
        let browser = FakeBrowser([approved])
        let flow = signIn(.fediverse, model, browser)
        await flow.start(" social.example ").value
        let account = try #require(model.services.first)
        #expect(flow.phase == .done(account))
        #expect(account.identity == "sid@social.example" && account.label == "@sid@social.example")
        #expect(account.address == "https://social.example")
        #expect(browser.opened.map(\.url) == ["https://social.example/oauth/authorize"])
        #expect(
            await services.asked == [
                "begin social.example com.omasiv:/oauth/callback", "finish com.omasiv:/oauth/callback st c1",
            ])
        #expect(try await device.store.load(key: GitCredential.key(service: account.id))?.token == "at-c1")
    }

    @Test func closingTheSheetGoesBackToTheForm() async {
        let (_, model) = await launch()
        let flow = signIn(.fediverse, model, FakeBrowser([]))
        await flow.start("social.example").value
        #expect(flow.phase == .form)
        #expect(model.services.isEmpty)
    }

    @Test func decliningSaysSo() async {
        let (_, model) = await launch()
        for service in [Service.fediverse, .bluesky] {
            let flow = signIn(
                service, model, FakeBrowser(["com.omasiv:/oauth/callback?error=access_denied&state=st"]))
            await flow.start("social.example").value
            #expect(flow.phase == .failed("The sign-in was declined."))
        }
        #expect(model.services.isEmpty)
    }

    @Test func aWrongServerIsSaidBeforeAPageOpens() async {
        let (_, model) = await launch()
        await services.set { $0.beginProblem = OmasivError(code: "network", message: "no such server") }
        let browser = FakeBrowser([approved])
        let flow = signIn(.fediverse, model, browser)
        await flow.start("nope.example").value
        #expect(flow.phase == .failed("no such server"))
        await flow.start(" ").value
        #expect(flow.phase == .failed("Enter a server."))
        #expect(browser.opened.isEmpty)
    }

    /// The core takes an empty state for a pasted code, so a browser's answer without one must stop here.
    @Test func anAnswerWithoutAStateOrFromAnotherAddressIsRefused() async {
        let (_, model) = await launch()
        for answer in ["com.omasiv:/oauth/callback?code=c1", "com.omasiv:/other?code=c1&state=st"] {
            let flow = signIn(.fediverse, model, FakeBrowser([answer]))
            await flow.start("social.example").value
            #expect(flow.phase == .failed("The sign-in did not come from this app's request. Start again."))
        }
        #expect(model.services.isEmpty)
    }

    @Test func aRefusedAddressAsksForTheCode() async throws {
        let (_, model) = await launch()
        await services.set { $0.refusesRedirect = true }
        let browser = FakeBrowser([])
        let flow = signIn(.fediverse, model, browser)
        await flow.start("social.example").value
        #expect(flow.phase == .code)
        #expect(flow.codePage?.absoluteString == "https://social.example/oauth/authorize")
        #expect(browser.opened.isEmpty, "the code is shown on the page, so it opens in the browser itself")
        await flow.submit(code: " ").value
        #expect(flow.phase == .code && flow.codeProblem == "Enter the code.")
        await flow.submit(code: " c9 ").value
        #expect(flow.phase == .done(try #require(model.services.first)))
        #expect(await services.asked.last == "finish urn:ietf:wg:oauth:2.0:oob  c9")
    }

    @Test func signingInAgainNeverSwitchesAccounts() async throws {
        let (device, model) = await launch()
        let first = signIn(.fediverse, model, FakeBrowser([approved]))
        await first.start("social.example").value
        let account = try #require(model.services.first)
        await services.set { $0.acct = "other" }
        let flow = signIn(
            .fediverse, model, FakeBrowser(["com.omasiv:/oauth/callback?code=c2&state=st"]), again: account)
        await flow.start(account.address).value
        #expect(flow.phase == .failed("That is a different account. Try again to sign in to the right one."))
        #expect(model.services.count == 1)
        #expect(try await device.store.load(key: GitCredential.key(service: account.id))?.token == "at-c1")
    }

    /// The browser is signed in to an account the app does not know, and would give it back on every try.
    @Test func theTryAfterADifferentAccountIsPrivate() async throws {
        let (_, model) = await launch()
        let browser = FakeBrowser([approved, approved, approved])
        await signIn(.fediverse, model, browser).start("social.example").value
        let account = try #require(model.services.first)
        await services.set { $0.acct = "other" }
        let flow = signIn(.fediverse, model, browser, again: account)
        await flow.start("social.example").value
        await services.set { $0.acct = "sid" }
        await flow.start("social.example").value
        #expect(browser.opened.map(\.privately) == [false, false, true])
        #expect(flow.phase == .done(try #require(model.services.first)))
    }

    /// Once the account is being saved it cannot be taken back, so there is nothing left to cancel.
    @Test func savingCannotBeCancelled() async throws {
        let cloud = GatedCloud()
        var device = Device()
        device.services = services
        device.cloud = cloud
        try device.seed(DeviceState())
        let model = await device.launch()
        await cloud.gate.arm()
        let flow = signIn(.fediverse, model, FakeBrowser([approved]))
        let running = flow.start("social.example")
        await cloud.gate.untilHeld()
        #expect(flow.phase == .saving)
        flow.cancel()
        #expect(flow.phase == .saving)
        await cloud.gate.open()
        await running.value
        #expect(flow.phase == .done(try #require(model.services.first)))
        #expect(model.problem == nil)
    }

    /// The browser is still signed in to the first account, and would give it back.
    @Test func aSecondAccountOnAServerUsesAPrivateSession() async throws {
        let (_, model) = await launch()
        let browser = FakeBrowser([approved, approved, approved, approved])
        await signIn(.fediverse, model, browser).start("social.example").value
        let first = try #require(model.services.first)
        await signIn(.fediverse, model, browser, again: first).start("social.example").value
        await services.set { $0.acct = "other" }
        await signIn(.fediverse, model, browser).start("social.example").value
        await services.set { $0.acct = "sid" }
        await signIn(.fediverse, model, browser, again: first).start("social.example").value
        #expect(browser.opened.map(\.privately) == [false, false, true, true])
        #expect(model.services.count == 2)
    }

    @Test func leavingWhileItFinishesSavesNothing() async throws {
        for service in [Service.fediverse, .bluesky] {
            let (device, model) = await launch()
            await services.gate.arm()
            let flow = signIn(service, model, FakeBrowser([approved]))
            let running = flow.start("social.example")
            await services.gate.untilHeld()
            #expect(flow.phase == .waiting)
            flow.cancel()
            #expect(flow.phase == .form)
            await services.gate.open()
            await running.value
            #expect(flow.phase == .form)
            #expect(model.services.isEmpty)
            let id = SyncedServiceAccount.id(
                service: service.rawValue, identity: service == .bluesky ? firstDID : "sid@social.example")
            #expect(try await device.store.load(key: service.secretKey(id)) == nil)
        }
    }

    @Test func aBlueskySessionIsSavedOnThisDeviceOnly() async throws {
        let (device, model) = await launch()
        try await device.store.setSynchronizable(true)
        let flow = signIn(.bluesky, model, FakeBrowser([approved]))
        await flow.start("@sid.example").value
        let account = try #require(model.services.first)
        #expect(flow.phase == .done(account))
        #expect(account.identity == firstDID && account.label == "@sid.example")
        #expect(
            await services.asked == [
                "begin sid.example com.omasiv:/oauth/callback", "finish c1 st https://pds.example",
            ])
        let key = GitCredential.key(session: account.id)
        let saved = try #require(try await device.store.load(key: key))
        #expect(saved.username == "meta" && saved.token == "creds-c1")
        #expect(try await !device.store.isShared(key: key))
        let ends = try #require(await model.sessionEnd(of: account))
        #expect(abs(ends.timeIntervalSinceNow - Service.blueskySessionLength) < 60)
    }

    @Test func aNewHandleIsTakenFromTheNewSignIn() async throws {
        let (_, model) = await launch()
        await signIn(.bluesky, model, FakeBrowser([approved])).start("sid.example").value
        let account = try #require(model.services.first)
        await services.set { $0.handle = "new.example" }
        await signIn(.bluesky, model, FakeBrowser([approved]), again: account).start("new.example").value
        #expect(model.services.map(\.id) == [account.id])
        #expect(model.services.map(\.label) == ["@new.example"])
    }

    @Test func anotherBlueskyAccountIsRefusedBeforeAPageOpens() async throws {
        let (_, model) = await launch()
        await signIn(.bluesky, model, FakeBrowser([approved])).start("sid.example").value
        let account = try #require(model.services.first)
        await services.set { $0.did = "did:plc:bbbbbbbbbbbbbbbbbbbbbbbb" }
        let browser = FakeBrowser([approved])
        let flow = signIn(.bluesky, model, browser, again: account)
        await flow.start("other.example").value
        #expect(flow.phase == .failed("That is a different account."))
        #expect(browser.opened.isEmpty)
    }

    @Test func signingInAgainStartsWithTheAccountFilledIn() async {
        let (_, model) = await launch()
        func account(_ service: Service, label: String, address: String) -> SyncedServiceAccount {
            SyncedServiceAccount(
                id: UUID(), service: service.rawValue, identity: "x", label: label, address: address,
                updatedAt: Date())
        }
        let bluesky = account(.bluesky, label: "@sid.example", address: "")
        let fediverse = account(.fediverse, label: "@sid@social.example", address: "https://social.example")
        #expect(signIn(.bluesky, model, FakeBrowser([]), again: bluesky).startText == "sid.example")
        #expect(signIn(.fediverse, model, FakeBrowser([]), again: fediverse).startText == "social.example")
        #expect(signIn(.bluesky, model, FakeBrowser([])).startText == "")
    }
}

#if DEBUG
    @Suite("Bluesky's development sign-in")
    @MainActor
    struct LocalCallbackTests {
        @Test func onlyTheSignInsAddressIsTaken() {
            func address(_ line: String) -> String? {
                LocalCallback.address(Data("\(line)\r\nHost: x\r\n\r\n".utf8))?.absoluteString
            }
            #expect(
                address("GET /oauth/callback?code=c&state=s HTTP/1.1")
                    == "http://127.0.0.1/oauth/callback?code=c&state=s")
            for other in [
                "GET /favicon.ico HTTP/1.1", "POST /oauth/callback?code=c HTTP/1.1", "GET /oauth/callback HTTP/1.1", "",
            ] {
                #expect(address(other) == nil)
            }
        }

        /// On this device only, without a browser.
        @Test func theAnswerArrives() async throws {
            let local = LocalCallback()
            var got: [URL] = []
            local.onAnswer = { got.append($0) }
            let address = try await local.start()
            #expect(address.hasPrefix("http://127.0.0.1:") && address.hasSuffix("/oauth/callback"))
            let (_, wrong) = try await URLSession.shared.data(from: #require(URL(string: address)))
            #expect((wrong as? HTTPURLResponse)?.statusCode == 404 && got.isEmpty)
            let url = try #require(URL(string: "\(address)?code=c1&state=st&iss=https%3A%2F%2Fpds.example"))
            let (_, right) = try await URLSession.shared.data(from: url)
            #expect((right as? HTTPURLResponse)?.statusCode == 200)
            for _ in 0..<100 where got.isEmpty { try await Task.sleep(for: .milliseconds(10)) }
            let callback = try #require(got.first.flatMap(SignInCallback.init))
            #expect(callback.code == "c1" && callback.state == "st" && callback.issuer == "https://pds.example")
            local.stop()
            await #expect(throws: (any Error).self) { _ = try await URLSession.shared.data(from: url) }
        }
    }
#endif
