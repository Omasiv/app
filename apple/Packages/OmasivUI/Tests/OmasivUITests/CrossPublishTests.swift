import Foundation
import OmasivKit
import Testing

@testable import OmasivUI

struct CrossPublishTests {
    private func preview(
        _ dest: String, mode: String = "auto", text: String = "Hello https://x.example/a/", count: Int64 = 26,
        limit: Int64 = 300, posted: String = "", whole: Bool = false, skipped: Bool = false,
        images: Int64 = 0, linkCard: Bool = false, warnings: [String] = []
    ) -> CrossPostPreview {
        CrossPostPreview(
            dest: dest, mode: mode, text: text, count: count, limit: limit, link: "https://x.example/a/", images: images, linkCard: linkCard,
            whole: whole, draft: false, posted: posted, postId: "", postElsewhere: "", skipped: skipped, warnings: warnings)
    }

    @Test func aSkippedDestinationStartsOffButCanBeTicked() {
        var plan = CrossPublishPlan(
            previews: [preview("bluesky", skipped: true), preview("fediverse")], hasAccount: { _ in true })
        #expect(plan.chosen.map(\.id) == ["fediverse"])
        plan.rows[0].on = true
        #expect(plan.chosen.map(\.id) == ["bluesky", "fediverse"])
    }

    @Test func aCardOffersUnlinkWhenPostedElseSkipOrAllow() {
        #expect(PostedCard.actions(preview("bluesky", posted: "https://bsky.app/x")) == [.unlink])
        #expect(PostedCard.actions(preview("bluesky")) == [.skip])
        #expect(PostedCard.actions(preview("bluesky", skipped: true)) == [.unskip])
        #expect(PostedCard.unlinkMessage("fediverse", name: "Mastodon").contains("stays on the fediverse"))
    }

    @Test func automaticRowsStartOnAndAskRowsStartOff() {
        let plan = CrossPublishPlan(
            previews: [preview("bluesky"), preview("fediverse", mode: "explicit"), preview("unknown")],
            hasAccount: { _ in true })
        #expect(plan.rows.map(\.id) == ["bluesky", "fediverse"])
        #expect(plan.chosen.map(\.id) == ["bluesky"])
        #expect(plan.canPublish)
    }

    @Test func aRowAlreadyPostedOrWithNoAccountCannotBeTurnedOn() {
        let plan = CrossPublishPlan(
            previews: [preview("bluesky", posted: "https://bsky.app/x"), preview("micropub")],
            hasAccount: { $0 != .micropub })
        #expect(plan.chosen.isEmpty)
        #expect(plan.rows.allSatisfy { !$0.canTurnOn })
    }

    @Test func textOverTheLimitOrEmptyHoldsPublishing() {
        var plan = CrossPublishPlan(previews: [preview("bluesky", count: 310)], hasAccount: { _ in true })
        #expect(plan.rows[0].overBy == 10)
        #expect(!plan.canPublish)
        plan.rows[0].on = false
        #expect(plan.canPublish)
        plan.rows[0].on = true
        plan.rows[0].edited = "  "
        plan.rows[0].count = 0
        #expect(plan.rows[0].blocker == "The text is empty.")
        // dev.to sends the whole article: no text to check.
        let devto = CrossPublishPlan(previews: [preview("devto", text: "", whole: true)], hasAccount: { _ in true })
        #expect(devto.canPublish)
    }

    @Test func aPictureGoesWithoutText() {
        let gone = "a.png isn't in the site and will be left out"
        func blocker(images: Int64, warnings: [String] = []) -> String? {
            let row = preview("bluesky", text: "", count: 0, images: images, warnings: warnings)
            return CrossPublishPlan(previews: [row], hasAccount: { _ in true }).rows[0].blocker
        }
        #expect(blocker(images: 1) == nil)
        #expect(blocker(images: 2, warnings: [gone]) == nil)
        // Nothing is left to send.
        #expect(blocker(images: 1, warnings: [gone]) == "The text is empty.")
        #expect(blocker(images: 0) == "The text is empty.")
    }

    @Test func aBlueskyPostTakesACardOrPictures() {
        func row(_ dest: String = "bluesky", text: String = "Hello", images: Int64, warnings: [String] = []) -> CrossPublishRow {
            CrossPublishRow(
                preview: preview(dest, text: text, images: images, linkCard: dest == "bluesky", warnings: warnings),
                hasAccount: true)!
        }
        var two = row(images: 2)
        #expect(two.attached == "Link card attached" && two.canChooseEmbed && two.sentText == "Hello")
        two.chosenEmbed = .pictures
        #expect(two.attached == "2 pictures attached, link added to the text")
        #expect(two.sentText == "Hello\n\nhttps://x.example/a/", "the link is counted")
        two.edited = "See https://x.example/a/"
        #expect(two.attached == "2 pictures attached" && two.sentText == "See https://x.example/a/")
        // Without text the pictures go by themselves, and a card can't.
        let alone = row(text: "", images: 1)
        #expect(alone.embed == .pictures && alone.sentText == "https://x.example/a/" && alone.blocker == nil)
        two.edited = ""
        two.chosenEmbed = .card
        #expect(two.blocker == "The text is empty.")
        // There is nothing to choose without a picture that can go, or on another service.
        let none = row(images: 1, warnings: ["a.png is left out"])
        #expect(none.attached == "Link card attached" && !none.canChooseEmbed)
        #expect(row("fediverse", images: 2).attached == "2 pictures attached" && !row("fediverse", images: 2).canChooseEmbed)
        #expect(row("fediverse", images: 0).attached == nil)
    }

    @Test func aBlueskyRecordIsShownAsItsPage() {
        #expect(
            CrossPostDestination.webAddress(ofBlueskyPost: "at://did:plc:abc/app.bsky.feed.post/3kx")
                == "https://bsky.app/profile/did:plc:abc/post/3kx")
        #expect(CrossPostDestination.webAddress(ofBlueskyPost: "nope") == "nope")
    }

    @Test func aPostInTheOutboxIsNotOfferedAgain() {
        let plan = CrossPublishPlan(
            previews: [preview("bluesky"), preview("micropub")], hasAccount: { _ in true }, isQueued: { $0 == .bluesky })
        #expect(plan.chosen.map(\.id) == ["micropub"])
        #expect(!plan.rows[0].canTurnOn)
    }
}

struct PostedCardTests {
    @Test func aPostsAddressIsShortened() {
        #expect(PostedCard.short("https://bsky.app/profile/did:plc:x/post/3kx") == "bsky.app/…/3kx")
        #expect(PostedCard.short("https://m.example/123") == "m.example/123")
        #expect(PostedCard.short("not a url") == "not a url")
    }
}
