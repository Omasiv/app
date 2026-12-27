import Foundation
import OmasivKit
import OmasivSync
import Testing

@testable import OmasivUI

private func said(
    _ id: String, at: String = "2026-12-20T08:00:00Z", depth: Int64 = 1, name: String = "Ana", mention: String = "",
    warning: String = "", visibility: String = "", hidden: String = "", like: String = "", likes: Int64 = 0,
    replies: Int64 = 0, boosts: Int64 = 0, mine: Bool = false
) -> ConversationPost {
    ConversationPost(
        id: id, url: "https://x.example/\(id)", name: name, handle: "ana.example", mention: mention, at: at, text: id,
        warning: warning, visibility: visibility, hidden: hidden, like: like, likes: likes, replies: replies,
        boosts: boosts, mine: mine, closed: false, depth: depth)
}

private func thread(
    _ post: ConversationPost, _ replies: [ConversationPost] = [], signIn: Bool = false, allowLikes: Bool = false,
    secret: String = ""
) -> Conversation {
    Conversation(
        post: post, replies: replies, trimmed: false, limit: 300, signIn: signIn, allowLikes: allowLikes,
        account: secret.isEmpty ? "" : "meta", secret: secret)
}

private let top = said("top", depth: 0, replies: 2, boosts: 1, mine: true)

private actor FakeConversations: ConversationKeeper {
    var threads: [String: Conversation] = [:]
    var error: OmasivError?
    var sent: ConversationSent?
    /// Renews the session on each read, as Bluesky does.
    var renews = false
    /// Runs while a call is on its way.
    var during: (@Sendable () async -> Void)?
    private(set) var asked: [String] = []
    private(set) var secrets: [String] = []

    func set(_ change: @Sendable (isolated FakeConversations) -> Void) { change(self) }

    func conversation(_ network: String, account: String, secret: String, id: String) async -> PostOutcome<Conversation> {
        asked.append("read \(network) \(account) \(secret) \(id)")
        secrets.append(secret)
        await during?()
        // Long enough for another call to come in between, when nothing stops it.
        if renews { try? await Task.sleep(for: .milliseconds(20)) }
        let next = renews ? secret + "+" : ""
        guard let t = threads[network], error == nil else {
            return PostOutcome(
                value: thread(said(""), secret: next), error: error ?? OmasivError(code: "notFound", message: "gone"))
        }
        return PostOutcome(
            value: thread(t.post, t.replies, signIn: t.signIn, allowLikes: t.allowLikes, secret: next), error: nil)
    }

    func like(
        _ network: String, account: String, secret: String, id: String, like: String
    ) async -> PostOutcome<ConversationLiked> {
        asked.append("like \(network) \(id) \(like)")
        await during?()
        return PostOutcome(
            value: ConversationLiked(like: error == nil && like.isEmpty ? "like-1" : "", account: "", secret: ""), error: error)
    }

    func reply(
        _ network: String, account: String, secret: String, id: String, text: String, key: String, unanswered: String
    ) async -> PostOutcome<ConversationSent> {
        asked.append("reply \(network) \(id) \(key) \(text) [\(unanswered)]")
        return PostOutcome(value: sent, error: error)
    }

    nonisolated func replyKey() -> String { UUID().uuidString }
}

private let bluesky = ConversationPlace(dest: .bluesky, id: "at://did:plc:me/p/1", url: "", identity: "did:plc:me")
private let fediverse = ConversationPlace(dest: .fediverse, id: "41", url: "", identity: "sid@social.example")

@Suite("Conversations")
@MainActor
struct ConversationTests {
    private let fake = FakeConversations()

    private func launch(signedIn: Bool = true) async throws -> AppModel {
        var device = Device()
        device.conversations = fake
        let model = await device.launch()
        if signedIn {
            _ = try await model.keepService(
                .bluesky, identity: "did:plc:me", label: "@me.example",
                secret: GitCredential(provider: "bluesky", username: "meta", token: "creds"))
            _ = try await model.keepService(
                .fediverse, identity: "sid@social.example", label: "@sid", address: "https://social.example",
                secret: GitCredential(provider: "fediverse", username: "sid", token: "tok"))
        }
        return model
    }

    private func text(_ rows: [ConversationRow]) -> String {
        rows.map { String(repeating: "-", count: $0.depth) + $0.post.id }.joined(separator: " ")
    }

    @Test func bothNetworksAreOneListAndNoThreadIsMixed() async throws {
        let model = try await launch()
        await fake.set {
            $0.threads["bluesky"] = thread(
                top, [said("b1", at: "2026-12-20T08:00:00Z"), said("b2", at: "2026-12-20T12:00:00Z", depth: 2)])
            $0.threads["fediverse"] = thread(
                top, [said("f1", at: "2026-12-20T07:00:00Z"), said("f2", at: "2026-12-20T09:00:00Z")])
        }
        let c = ConversationModel(app: model, places: [bluesky, fediverse])
        #expect(c.line(.bluesky) == "Conversation")
        await c.open()
        #expect(text(c.shownRows) == "f1 b1 -b2 f2")
        #expect(c.line(.bluesky) == "2 replies · 0 likes" && c.counts(c.parts[1]) == "2 replies · 1 boost")
        c.filter = .one(.fediverse)
        #expect(text(c.shownRows) == "f1 f2" && c.shownParts.map(\.place) == [fediverse])
        #expect(
            await fake.asked.sorted() == [
                "read bluesky meta creds at://did:plc:me/p/1", "read fediverse https://social.example tok 41",
            ])
        await c.open()
        #expect(await fake.asked.count == 2, "it is read once until the user asks")
    }

    @Test func aPostWithoutRepliesSaysSoOnItsLine() async throws {
        let model = try await launch()
        await fake.set {
            $0.threads["bluesky"] = thread(said("top"))
            $0.threads["fediverse"] = thread(said("top", likes: 3))
        }
        let c = ConversationModel(app: model, places: [bluesky, fediverse])
        await c.open()
        #expect(c.parts.map(c.counts) == ["No replies yet", "No replies yet · 3 likes"])
    }

    @Test func aNetworkThatFailsLeavesTheOther() async throws {
        let model = try await launch()
        await fake.set { $0.threads["bluesky"] = thread(top, [said("b1")]) }
        let c = ConversationModel(app: model, places: [bluesky, fediverse])
        await c.open()
        #expect(text(c.shownRows) == "b1" && c.note(c.parts[0]) == nil)
        #expect(c.note(c.parts[1]) == .init(text: "This post is no longer on the Fediverse.", action: nil))
        await fake.set { $0.error = OmasivError(code: "network", message: "No answer.") }
        await c.read()
        #expect(text(c.shownRows) == "b1", "what was read stays")
        #expect(c.note(c.parts[0]) == .init(text: "Bluesky: No answer.", action: .again))
    }

    @Test func itSaysWhatASignInWouldGive() async throws {
        let model = try await launch(signedIn: false)
        await fake.set { $0.threads["bluesky"] = thread(top, signIn: true) }
        var moved = fediverse
        moved.elsewhere = "https://old.example"
        let c = ConversationModel(app: model, places: [bluesky, moved])
        await c.open()
        #expect(await fake.asked == ["read bluesky   at://did:plc:me/p/1"], "a post on another server is not asked for")
        #expect(c.note(c.parts[0])?.action == .signIn && !c.parts[0].canAnswer)
        #expect(c.note(c.parts[1])?.text == "This post is on old.example, and you are signed in to another server.")
        #expect(model.signInForm(for: bluesky) == .addService(.bluesky))
        await fake.set { $0.error = OmasivError(code: "signedOut", message: "") }
        let f = ConversationModel(app: model, places: [fediverse])
        await f.open()
        #expect(f.note(f.parts[0]) == .init(text: "Sign in to the Fediverse to see replies.", action: .signIn))
    }

    @Test func aLikeShowsAtOnceAndGoesBackWhenRefused() async throws {
        let model = try await launch()
        let reply = said("b1", likes: 2)
        await fake.set { $0.threads["bluesky"] = thread(top, [reply]) }
        let c = ConversationModel(app: model, places: [bluesky])
        await c.open()
        await fake.set { f in
            f.during = { await MainActor.run { #expect(c.isLiked(reply, .bluesky) && c.likeCount(reply, .bluesky) == 3) } }
        }
        await c.toggleLike(reply, in: bluesky)
        await fake.set { $0.during = nil }
        await c.read()
        #expect(c.isLiked(reply, .bluesky), "Bluesky can take some seconds to show it")
        await c.toggleLike(reply, in: bluesky)
        #expect(!c.isLiked(reply, .bluesky) && c.likeCount(reply, .bluesky) == 2)
        #expect(await fake.asked.filter { $0.hasPrefix("like") } == ["like bluesky b1 ", "like bluesky b1 like-1"])
        await fake.set { $0.error = OmasivError(code: "likesNotAllowed", message: "") }
        await c.toggleLike(reply, in: bluesky)
        #expect(!c.isLiked(reply, .bluesky) && c.parts[0].asksForLikes && c.problem != nil)
    }

    @Test func aSentReplyIsPutAfterWhatItAnswers() async throws {
        let model = try await launch()
        let parent = said("f1", mention: "@ana@x.test", visibility: "private")
        await fake.set {
            $0.threads["fediverse"] = thread(
                top, [parent, said("f2", at: "2026-12-20T09:00:00Z", depth: 2), said("f3", at: "2026-12-20T10:00:00Z")])
            $0.sent = ConversationSent(post: said("new", mine: true), earlier: false, unanswered: false, account: "", secret: "")
        }
        let c = ConversationModel(app: model, places: [fediverse])
        await c.open()
        let draft = c.draft(to: parent, in: fediverse)
        #expect(draft.text == "@ana@x.test " && !draft.hasText && draft.limit == 300 && !draft.audience.isEmpty)
        #expect(await c.send(draft) == false, "a name alone is not a reply")
        draft.text += "Yes"
        #expect(await c.send(draft))
        #expect(text(c.shownRows) == "f1 -f2 -new f3")
        await c.read()
        #expect(text(c.shownRows) == "f1 -f2 -new f3", "the network may not show it yet")
        #expect(c.draft(to: parent, in: fediverse) !== draft)
    }

    @Test func aTextStaysUntilItIsSent() async throws {
        let model = try await launch()
        await fake.set {
            $0.threads["bluesky"] = thread(top)
            $0.error = OmasivError(code: "network", message: "No answer.")
            $0.sent = ConversationSent(post: said(""), earlier: false, unanswered: true, account: "", secret: "")
        }
        let c = ConversationModel(app: model, places: [bluesky])
        let draft = c.draft(to: top, in: bluesky)
        draft.text = "Thanks"
        #expect(await c.send(draft) == false && draft.problem != nil)
        // The panel was closed and opened again.
        let again = ConversationModel(app: model, places: [bluesky])
        #expect(again.draft(to: top, in: bluesky) === draft && draft.text == "Thanks")
        let key = draft.key
        draft.text = "Thank you"
        await fake.set {
            $0.error = nil
            $0.sent = ConversationSent(post: said("old", mine: true), earlier: true, unanswered: false, account: "", secret: "")
        }
        #expect(await again.send(draft) == false, "the first text was out, and this one is not")
        #expect(draft.text == "Thank you" && draft.key != key)
        #expect(
            await fake.asked.filter { $0.hasPrefix("reply") } == [
                "reply bluesky top \(key) Thanks []", "reply bluesky top \(key) Thank you [Thanks]",
            ])
    }

    @Test func aRenewedSessionIsUsedByTheNextCall() async throws {
        let model = try await launch()
        await fake.set { $0.renews = true }
        let (a, b) = (
            ConversationModel(app: model, places: [bluesky]), ConversationModel(app: model, places: [bluesky])
        )
        async let first: Void = a.open()
        async let second: Void = b.open()
        _ = await (first, second)
        #expect(await fake.secrets == ["creds", "creds+"], "each waits for the other, also when a call fails")
        let account = try #require(model.account(of: bluesky))
        #expect(await model.serviceSecret(account)?.token == "creds++")
    }

    @Test func aSignInMadeMeanwhileIsNotReplaced() async throws {
        let model = try await launch()
        let account = try #require(model.account(of: bluesky))
        await fake.set { f in
            f.renews = true
            f.during = {
                try? await model.credentials.save(
                    GitCredential(provider: "bluesky", username: "meta", token: "new"),
                    key: Service.bluesky.secretKey(account.id))
            }
        }
        await ConversationModel(app: model, places: [bluesky]).open()
        #expect(await model.serviceSecret(account)?.token == "new")
    }

    @Test func aPostsPlacesNameItsAccounts() {
        func preview(_ dest: String, id: String, elsewhere: String = "") -> CrossPostPreview {
            CrossPostPreview(
                dest: dest, mode: "auto", text: "", count: 0, limit: 0, link: "", images: 0, whole: false, draft: false,
                posted: "https://x.example/", postId: id, postElsewhere: elsewhere, skipped: false, warnings: [])
        }
        let places = PostPanel.places(
            [
                preview("bluesky", id: "at://did:plc:me/app.bsky.feed.post/1"), preview("fediverse", id: "41"),
                preview("micropub", id: ""), preview("devto", id: "7"),
            ], fediverse: "sid@social.example")
        #expect(places.map(\.identity) == ["did:plc:me", "sid@social.example"])
        #expect(PostPanel.places([preview("bluesky", id: "")], fediverse: "").isEmpty)
    }

    @Test func aReaderPostIsAnsweredByItsFeedsAccount() async throws {
        let model = try await launch()
        let ref = "at://did:plc:ana/app.bsky.feed.post/1"
        let mine = feed("b", kind: "bluesky-following", url: "at://did:plc:me")
        let person = feed("p", kind: "bluesky", url: "https://bsky.app/profile/ana.example")
        #expect(model.place(of: post("1", "b", ref: ref), in: mine)?.identity == "did:plc:me")
        #expect(model.place(of: post("1", "p", ref: ref), in: person)?.identity == "did:plc:me", "the only account")
        _ = try await model.keepService(
            .bluesky, identity: "did:plc:work", label: "@work.example",
            secret: GitCredential(provider: "bluesky", username: "meta", token: "k"))
        model.setAnswersAs("did:plc:work")
        #expect(model.place(of: post("1", "p", ref: ref), in: person)?.identity == "did:plc:work")
        #expect(model.place(of: post("1", "b", ref: ref), in: mine)?.identity == "did:plc:me", "a feed's own account stays")
        let far = feed("f", kind: "fediverse-following", url: "https://social.example/@sid")
        #expect(model.place(of: post("1", "f", ref: "41"), in: far)?.identity == "sid@social.example")
        #expect(model.place(of: post("1", "f"), in: far) == nil && model.place(of: post("1", ref: "41"), in: feed("a")) == nil)
    }

    @Test func aReplySaysWhoWhereAndWhen() {
        let at = Date().addingTimeInterval(-2 * 60 * 60 - 60).formatted(.iso8601)
        func about(_ post: ConversationPost, network: Bool = true) -> (name: String, details: String) {
            ReplyAbout.text(
                ConversationRow(place: bluesky, post: post, depth: 0, text: ""), showsNetwork: network,
                locale: Locale(identifier: "en_US"))
        }
        let ana = about(said("1", at: at))
        #expect(ana.name == "Ana" && ana.details.hasPrefix("Bluesky · 2"))
        let me = about(said("1", at: at, mine: true), network: false)
        #expect(me.name == "You" && me.details.hasPrefix("2"))
        #expect(about(said("1", hidden: "unavailable")) == ("", "Bluesky"))
    }
}
