import Foundation
import ImageIO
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
    private(set) var uploads: [[ReplyUpload]] = []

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
        _ network: String, account: String, secret: String, id: String, text: String, key: String, unanswered: String,
        pictures: [ReplyUpload]
    ) async -> PostOutcome<ConversationSent> {
        asked.append("reply \(network) \(id) \(key) \(text) [\(unanswered)]")
        uploads.append(pictures)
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

    private func launch(signedIn: Bool = true, on device: Device = Device()) async throws -> AppModel {
        var device = device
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
        #expect(draft.text == "@ana@x.test " && !draft.hasContent && draft.limit == 300 && !draft.audience.isEmpty)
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
                dest: dest, mode: "auto", text: "", count: 0, limit: 0, link: "", images: 0, linkCard: false, whole: false, draft: false,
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

    // MARK: Pictures and drafts (ADR 0278)

    @Test func aRepliesPicturesAreUnderItsWords() {
        let linked = "Look\n\n[![A cat](https://a.example/t.jpg)](https://a.example/cat.gif)\n\n![](https://a.example/b.jpg)"
        let (words, pictures) = SavedCopy.reply(linked)
        #expect(String(words.characters) == "Look")
        #expect(pictures.map(\.url.absoluteString) == ["https://a.example/t.jpg", "https://a.example/b.jpg"])
        #expect(pictures.first?.name == "A cat" && pictures.first?.link?.absoluteString == "https://a.example/cat.gif")
        #expect(SavedCopy.reply("**No** pictures").pictures.isEmpty)
        #expect(SavedCopy.reply("![](https://a.example/b.jpg)").words.characters.isEmpty)
    }

    @Test func aPictureIsAReply() async throws {
        let device = Device()
        let model = try await launch(on: device)
        await fake.set {
            $0.threads["bluesky"] = thread(top)
            $0.sent = ConversationSent(post: said("new", mine: true), earlier: false, unanswered: false, account: "", secret: "")
        }
        let c = ConversationModel(app: model, places: [bluesky])
        let draft = c.draft(to: top, in: bluesky)
        await model.replyDrafts.attach(Data("words".utf8), to: draft)
        #expect(draft.pictures.isEmpty && draft.problem != nil)
        for _ in 0..<5 { await model.replyDrafts.attach(picture(side: 40), to: draft) }
        #expect(draft.pictures.count == ReplyDraft.mostPictures && draft.hasContent && draft.problem == nil)
        model.replyDrafts.detach(draft.pictures[3], from: draft)
        draft.pictures[0].about = " A cat "
        #expect(await c.send(draft))
        #expect(await fake.uploads.first?.map(\.about) == ["A cat", "", ""])
        #expect(try files(device).isEmpty, "nothing of a sent reply stays")
        #expect(!c.hasDraft(to: top, in: bluesky))
    }

    @Test func anUnfinishedReplyIsThereAfterAQuit() async throws {
        let device = Device()
        let model = try await launch(on: device)
        let c = ConversationModel(app: model, places: [bluesky])
        let draft = c.draft(to: top, in: bluesky)
        #expect(!c.hasDraft(to: top, in: bluesky), "opening the sheet is not a draft")
        draft.text = "Tha"
        await model.replyDrafts.attach(picture(side: 40), to: draft)
        await fake.set {
            $0.error = OmasivError(code: "network", message: "No answer.")
            $0.sent = ConversationSent(post: said(""), earlier: false, unanswered: true, account: "", secret: "")
        }
        #expect(await c.send(draft) == false)

        let again = ReplyDrafts(folder: folder(device))
        let kept = try #require(again.find(bluesky, "top"))
        #expect(kept.text == "Tha" && kept.key == draft.key && kept.unanswered == "Tha" && kept.to == top)
        #expect(kept.pictures == draft.pictures && kept.unansweredPictures == draft.pictures)
        #expect(await again.uploads(kept.pictures)?.count == 1)
        var other = bluesky
        other = ConversationPlace(dest: .bluesky, id: other.id, url: "", identity: "did:plc:work")
        #expect(again.find(other, "top") == nil, "another account has its own")

        c.discardDraft(to: top, in: bluesky)
        #expect(try files(device).isEmpty && !c.hasDraft(to: top, in: bluesky))
        model.replyDrafts.save(draft)
        #expect(try files(device).isEmpty, "the closing sheet does not bring it back")
    }

    @Test func anAccountsDraftsGoWithIt() async throws {
        let device = Device()
        let model = try await launch(on: device)
        let c = ConversationModel(app: model, places: [bluesky])
        let draft = c.draft(to: top, in: bluesky)
        draft.text = "Hello"
        model.replyDrafts.save(draft)
        #expect(try files(device).count == 1)
        try await model.removeService(try #require(model.account(of: bluesky)))
        #expect(try files(device).isEmpty)
    }

    @Test func aPictureIsMadeSmallAndSaysNothingOfWhere() throws {
        let large = picture(side: 3000, noise: true, latitude: 60.17)
        #expect(large.count > 1_000_000)
        let ready = try #require(ReplyPictures.prepared(large, for: .bluesky))
        #expect(ready.count <= 1_000_000)
        let source = try #require(CGImageSourceCreateWithData(ready as CFData, nil))
        let values = try #require(CGImageSourceCopyPropertiesAtIndex(source, 0, nil) as? [CFString: Any])
        #expect(values[kCGImagePropertyGPSDictionary] == nil)
        #expect((values[kCGImagePropertyPixelWidth] as? Int ?? 0) <= 2048)
        #expect(ReplyPictures.prepared(Data("words".utf8), for: .bluesky) == nil)
    }

    private func folder(_ device: Device) -> URL { device.dir.appending(path: "shell/reply-drafts") }
    private func files(_ device: Device) throws -> [String] {
        (try? FileManager.default.contentsOfDirectory(atPath: folder(device).path)) ?? []
    }

    /// A JPEG. Noise can't be made small by the format alone.
    private func picture(side: Int, noise: Bool = false, latitude: Double? = nil) -> Data {
        var bytes = [UInt8](repeating: 200, count: side * side * 4)
        if noise {
            var x: UInt32 = 7
            for i in bytes.indices {
                x = x &* 1_664_525 &+ 1_013_904_223
                bytes[i] = UInt8(truncatingIfNeeded: x >> 24)
            }
        }
        let image = bytes.withUnsafeMutableBytes { raw in
            CGContext(
                data: raw.baseAddress, width: side, height: side, bitsPerComponent: 8, bytesPerRow: side * 4,
                space: CGColorSpaceCreateDeviceRGB(), bitmapInfo: CGImageAlphaInfo.noneSkipLast.rawValue)!.makeImage()!
        }
        let out = NSMutableData()
        let target = CGImageDestinationCreateWithData(out, "public.jpeg" as CFString, 1, nil)!
        let place = latitude.map { [kCGImagePropertyGPSDictionary: [kCGImagePropertyGPSLatitude: $0]] as CFDictionary }
        CGImageDestinationAddImage(target, image, place)
        CGImageDestinationFinalize(target)
        return out as Data
    }

    // MARK: Posts of a list (ADR 0279)

    @Test func aListedPictureOpensAtItsFullSizeOrItsLink() async {
        let keeper = FakeReader()
        await keeper.set {
            $0.kept = [
                post("1", content: "Hi\n\n![A cat](https://a.example/full.jpg)"),
                post("2", content: "[![Video](https://a.example/t.jpg)](https://a.example/watch)"), post("3"),
            ]
        }
        let reader = ReaderModel(keeper: keeper)
        let photo = await reader.picture(of: PostID(post("1")))
        #expect(photo?.url.absoluteString == "https://a.example/full.jpg" && photo?.link == nil)
        #expect(await reader.picture(of: PostID(post("2")))?.link?.absoluteString == "https://a.example/watch")
        #expect(await reader.picture(of: PostID(post("3"))) == nil)
    }

    @Test func aListedPostIsLikedAndAnsweredInItsRow() async throws {
        let model = try await launch()
        let mine = feed("b", kind: "bluesky-following", url: "at://did:plc:me")
        let ref = "at://did:plc:ana/app.bsky.feed.post/1"
        let item = post("1", "b", summary: "Hi", ref: ref, social: said(likes: 38, replies: 4))
        #expect(model.listedPost(post("1", "b", ref: ref), in: mine) == nil, "a post from before has no counts")
        let c = try #require(model.listedPost(item, in: mine))
        #expect(model.listedPost(item, in: mine) === c, "the row and the open post share it")
        let place = try #require(c.places.first)
        let shown = try #require(c.parts[0].thread?.post)
        #expect(c.likeCount(shown, .bluesky) == 38 && c.replyCount(shown, .bluesky) == 4 && c.parts[0].canLike(shown))
        #expect(await fake.asked.isEmpty, "a row asks the network nothing")

        await c.toggleLike(shown, in: place)
        #expect(c.isLiked(shown, .bluesky) && c.likeCount(shown, .bluesky) == 39)
        model.updateListedPosts([])
        #expect(model.listedPost(item, in: mine) === c, "a search leaves the post out for a while")
        c.update(item)
        #expect(c.isLiked(shown, .bluesky), "the same list read again does not take the like back")
        c.update(post("1", "b", summary: "Hi", ref: ref, social: said(like: "like-1", likes: 40, replies: 4)))
        let newer = try #require(c.parts[0].thread?.post)
        #expect(c.isLiked(newer, .bluesky) && c.likeCount(newer, .bluesky) == 40)

        await fake.set {
            $0.sent = ConversationSent(
                post: said("new", mine: true), earlier: false, unanswered: false, account: "", secret: "")
        }
        let draft = c.draft(to: newer, in: place)
        draft.text = "Yes"
        #expect(c.hasDraft(to: newer, in: place))
        #expect(await c.send(draft))
        #expect(c.replyCount(newer, .bluesky) == 5 && !c.hasDraft(to: newer, in: place))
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
