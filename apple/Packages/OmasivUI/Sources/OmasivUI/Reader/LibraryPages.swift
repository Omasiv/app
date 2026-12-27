import Foundation
import OmasivInbox
import OmasivKit

/// Several posts of the Reader that go to the Library together (ADR 0258).
enum LibraryPages {
    /// The posts' pages, each once, without those the Library has.
    static func toSave(_ posts: [ReaderItem], saved: [SavedItemSummary]) -> [SharedContent] {
        var seen = Set(saved.map(\.url))
        return posts.compactMap { post in
            guard let url = SavedRow.webURL(post.url), seen.insert(url.absoluteString).inserted else { return nil }
            return SharedContent(url: url, title: post.title)
        }
    }

    /// How it went. One that could not be read, or that needs a network, is in the Library's list, where it says so.
    static func ending(_ count: Int, waiting: Int) -> String {
        switch (count - waiting, waiting) {
        case (let done, 0): done == 1 ? "Saved to your Library" : "Saved \(done) posts to your Library"
        case (0, _): waiting == 1 ? "It waits in your Library" : "\(waiting) posts wait in your Library"
        case (let done, _): "Saved \(done), and \(waiting) \(waiting == 1 ? "waits" : "wait") in your Library"
        }
    }
}
