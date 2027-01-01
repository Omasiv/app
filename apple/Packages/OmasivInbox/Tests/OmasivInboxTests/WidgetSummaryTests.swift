import Foundation
import Testing

@testable import OmasivInbox

@Suite("What the widgets read")
struct WidgetSummaryTests {
    private let store = WidgetStore(
        folder: FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true))

    @Test func aSummaryComesBackAsItWas() throws {
        #expect(store.read() == nil)
        let post = WidgetSummary.Post(
            id: "1", feed: "a", title: "T", source: "A", published: Date(timeIntervalSince1970: 5), picture: "x.jpg")
        let summary = WidgetSummary(
            writing: [.init(id: "note/1", title: "N", detail: "Note", changed: nil)],
            lists: [.init(id: "everything", title: "Everything", unread: 3, posts: [post])])
        try store.write(summary)
        #expect(store.read() == summary)
    }

    @Test func picturesThatNoPostHasAreRemoved() throws {
        store.removePictures(except: [])
        try store.write(Data([1]), picture: "a")
        try store.write(Data([2]), picture: "b")
        store.removePictures(except: ["b"])
        #expect(!store.has(picture: "a") && store.has(picture: "b"))
    }

    @Test func aLinkLeadsBackToItsPlace() {
        let odd = "https://a.example/?p=1&q=a+b#é/%20"
        let links: [WidgetLink] = [
            .scratchpad, .newNote, .item("post/1/a%2Fb/x y.md"), .list("folder/A & B"), .post(id: odd, feed: odd, list: "everything"),
        ]
        for link in links { #expect(WidgetLink(link.url(scheme: "com.x"), scheme: "com.x") == link) }
    }

    @Test func otherLinksAreRefused() throws {
        for text in ["com.y://scratchpad", "com.x://delete", "com.x://item", "com.x://item?id=", "com.x://reader", "https://scratchpad"] {
            #expect(WidgetLink(try #require(URL(string: text)), scheme: "com.x") == nil)
        }
    }
}
