import Foundation
import OmasivKit
import OmasivSync
import Testing

@testable import OmasivUI

@Suite("The people an account follows")
@MainActor
struct FollowingTests {
    private let fake = FakeReader()
    private let device: Device

    init() {
        var device = Device()
        device.reader = fake
        self.device = device
    }

    private func launch() async throws -> AppModel {
        let model = await device.launch()
        _ = try await model.keepService(
            .bluesky, identity: "did:plc:me", label: "@me.example",
            secret: GitCredential(provider: "bluesky", username: "meta", token: "creds"))
        _ = try await model.keepService(
            .fediverse, identity: "sid@social.example", label: "@Sid@social.example", address: "https://social.example",
            secret: GitCredential(provider: "fediverse", username: "Sid", token: "tok"))
        _ = try await model.keepService(
            .devto, identity: "sid", label: "sid", secret: GitCredential(provider: "devto", username: "", token: "k"))
        return model
    }

    private func session(_ model: AppModel) async throws -> GitCredential? {
        let account = try #require(model.services.first { $0.service == "bluesky" })
        return try await device.store.load(key: GitCredential.key(session: account.id))
    }

    @Test func eachAccountIsOfferedUntilItIsAdded() async throws {
        let model = try await launch()
        #expect(Set(model.followingToAdd.map(\.feed.url)) == ["at://did:plc:me", "https://social.example/@sid"])
        let bluesky = try #require(model.followingToAdd.first { $0.feed.kind == "bluesky-following" }).feed
        await fake.set { $0.arriving = [post("1", "new")] }
        let id = try await model.reader.follow(bluesky)
        #expect(await fake.asked == ["add at://did:plc:me", "following new meta creds"])
        #expect(model.followingToAdd.map(\.feed.kind) == ["fediverse-following"])
        await model.reader.show(.feed(id))
        #expect(model.reader.posts?.map(\.id) == ["1"] && model.reader.title == "@me.example")
    }

    @Test func itsPostsAreOnlyInItsOwnList() async throws {
        let model = try await launch()
        await fake.set {
            $0.sources = [
                feed("a", "A"), feed("b", "B", error: "refused", kind: "bluesky-following", url: "at://did:plc:me"),
            ]
            $0.kept = [post("1", "b", read: true)]
        }
        let reader = model.reader
        await reader.show(.everything)
        #expect(reader.following.map(\.id) == ["b"] && reader.feeds(in: "").map(\.id) == ["a"])
        #expect(reader.failing.isEmpty && reader.unread(.everything) == 0)
        await reader.show(.feed("b"))
        #expect(reader.posts?.map(\.id) == ["1"], "there is no unread list, so a read post stays")
    }

    @Test func aRefreshAsksWithEachFeedsOwnAccount() async throws {
        let model = try await launch()
        await fake.set {
            $0.sources = [
                feed("a"), feed("b", kind: "bluesky-following", url: "at://did:plc:me"),
                feed("f", kind: "fediverse-following", url: "https://social.example/@sid"),
                feed("p", paused: true, kind: "fediverse-following", url: "https://social.example/@sid"),
            ]
        }
        await model.reader.show(.everything)
        await model.reader.refresh()
        #expect(
            await fake.asked.sorted() == [
                "following b meta creds", "following f https://social.example tok", "refresh ",
            ])
        await fake.set { $0.renewed = ("meta2", "creds2") }
        await model.reader.show(.feed("b"))
        await model.reader.refresh()
        #expect(await fake.asked.count == 4, "the other feeds are not asked")
        let kept = try await session(model)
        #expect(kept?.username == "meta2" && kept?.token == "creds2", "a session renews only once")
    }

    /// The user signs in again while the service still answers for the old session.
    @Test func aNewSignInIsNotReplacedByTheOldOne() async throws {
        let model = try await launch()
        await fake.set {
            $0.sources = [feed("b", kind: "bluesky-following", url: "at://did:plc:me")]
            $0.renewed = ("meta2", "creds2")
        }
        await model.reader.show(.feed("b"))
        await fake.gate.arm()
        let refresh = Task { await model.reader.refresh() }
        await fake.gate.untilHeld()
        _ = try await model.keepService(
            .bluesky, identity: "did:plc:me", label: "@me.example",
            secret: GitCredential(provider: "bluesky", username: "new", token: "new"))
        await fake.gate.open()
        await refresh.value
        #expect(try await session(model)?.token == "new")
    }

    @Test func aFeedWithoutItsAccountAsksForASignIn() async throws {
        let model = try await launch()
        let other = feed("x", kind: "fediverse-following", url: "https://other.example/@sid")
        let mine = feed("b", kind: "bluesky-following", url: "at://did:plc:me")
        await fake.set { ($0.sources, $0.signIn) = ([other, mine], true) }
        await model.reader.show(.everything)
        await model.reader.refresh()
        #expect(model.reader.needsSignIn == ["x", "b"])
        #expect(await fake.asked.filter { $0.hasPrefix("following") } == ["following b meta creds"])
        let account = try #require(model.services.first { $0.service == "bluesky" })
        #expect(model.signInForm(for: mine) == .editService(account.id))
        #expect(model.signInForm(for: other) == .addService(.fediverse))
        await fake.set { $0.signIn = false }
        await model.reader.refresh()
        #expect(model.reader.needsSignIn == ["x"])
    }

    @Test func removingItDoesNotSayUnfollow() {
        let list = feed("b", "@me.example", kind: "bluesky-following", url: "at://did:plc:me")
        #expect(ManageFeedsView.question([list]) == "Remove the Bluesky list of @me.example?")
        #expect(PostRow(post("1", boostedBy: "Bo"), feed: "Ann").boostedBy == "Bo")
    }
}
