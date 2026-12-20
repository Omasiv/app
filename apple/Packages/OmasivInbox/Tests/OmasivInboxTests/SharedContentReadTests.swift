import Foundation
import Testing

@testable import OmasivInbox

/// The items are made the way that the apps were seen to make them.
@Suite("Reading what another app shares")
struct SharedContentReadTests {
    private func item(_ attachments: [NSItemProvider], title: String? = nil) -> NSExtensionItem {
        let item = NSExtensionItem()
        item.attachments = attachments
        item.attributedTitle = title.map { NSAttributedString(string: $0) }
        return item
    }
    private func given(_ value: any NSSecureCoding, _ type: String) -> NSItemProvider {
        NSItemProvider(item: value, typeIdentifier: type)
    }
    private let page = "https://example.com/a"

    @Test func textComesAsAStringOrAsData() async {
        let words = "Ünï words"
        let providers = [
            given(words as NSString, "public.plain-text"), given(Data(words.utf8) as NSData, "public.plain-text"),
            given(NSAttributedString(string: words), "public.plain-text"), NSItemProvider(object: words as NSString),
        ]
        for provider in providers {
            let read = await SharedContent.read([item([provider])])
            #expect(read == SharedContent(text: words), "\(provider)")
        }
    }

    @Test func theScriptGivesThePageAndTheSelection() async throws {
        let script: NSDictionary = [
            NSExtensionJavaScriptPreprocessingResultsKey: ["url": page, "title": "T", "text": "words"]
        ]
        let url = try #require(URL(string: page))
        let read = await SharedContent.read([
            item([given(url as NSURL, "public.url")]), item([given(script, "com.apple.property-list")]),
        ])
        #expect(read == SharedContent(url: url, title: "T", text: "words") && read.start == .quote)
    }

    @Test func aPageWithoutAScriptIsALink() async throws {
        let url = try #require(URL(string: page))
        let read = await SharedContent.read([item([NSItemProvider(object: url as NSURL)], title: "T")])
        #expect(read == SharedContent(url: url, title: "T") && read.start == .link)
    }
}
