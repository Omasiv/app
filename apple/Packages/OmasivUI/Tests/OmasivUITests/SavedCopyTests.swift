import CoreGraphics
import Foundation
import ImageIO
import Testing
import UniformTypeIdentifiers

@testable import OmasivUI

private let page = URL(string: "https://example.com/a/b")

private func segments(_ markdown: String) -> [CopySegment] { SavedCopy.segments(markdown, page: page) }

private func texts(_ markdown: String) -> [CopyText] {
    segments(markdown).compactMap { if case .text(let text) = $0 { text } else { nil } }
}

private func pictures(_ markdown: String) -> [CopyPicture] {
    segments(markdown).compactMap { if case .picture(let picture) = $0 { picture } else { nil } }
}

@Suite("A saved copy as native text")
struct SavedCopyTests {
    private func links(_ markdown: String) -> [String] {
        texts(markdown).flatMap { $0.pieces.compactMap { $0.link?.absoluteString } }
    }

    @Test func paragraphsAreOneText() throws {
        let found = texts("# One *two*\n\nSoft\nbreak\n\n```go\na\n\nb\n```\n\n---\n\n> said")
        let text = try #require(found.first)
        #expect(found.count == 1)
        #expect(text.string == "One two\nSoft break\na\u{2028}\u{2028}b\n\u{00A0}\nsaid")
        #expect(text.paragraphs.map(\.kind) == [.heading(1), .body, .code, .rule, .body])
        #expect(text.paragraphs.map(\.isQuote) == [false, false, false, false, true])
        let place = (text.string as NSString).range(of: "two")
        #expect(text.pieces == [CopyText.Piece(range: place, style: .emphasized)])
    }

    @Test func listsKeepTheirMarkersAndDepth() throws {
        let text = try #require(texts("- one\n\n  more\n- two\n  1. in\n  2. side").first)
        #expect(text.string == "•\tone\nmore\n•\ttwo\n1.\tin\n2.\tside")
        #expect(text.paragraphs.map(\.listDepth) == [1, 1, 1, 2, 2])
        let whole = NSRange(location: 0, length: text.string.utf16.count)
        #expect(text.passage(whole) == "one\nmore\ntwo\nin\nside", "a marker is not what the page says")
    }

    @Test func aTableKeepsItsColumns() throws {
        let found = segments("Before\n\n| A | *B* c |\n|---|---|\n| 1 | 2 |\n|  | 4 |\n\nAfter")
        #expect(found.count == 3)
        guard case .table(let table) = found[1] else {
            Issue.record("no table")
            return
        }
        #expect(table.hasHeader)
        #expect(table.rows.map { $0.map(words) } == [["A", "B c"], ["1", "2"], ["", "4"]])
    }

    private func words(_ cell: CopyCell) -> String {
        cell.parts.map { if case .text(let text) = $0 { String(text.characters) } else { "[picture]" } }.joined()
    }

    @Test func aPictureStaysInItsCell() throws {
        let found = SavedCopy.segments(
            "| A | B |\n|---|---|\n| ![A cat](/c.png) | see ![](https://x.dev/d.png) it |", page: nil,
            siteFile: { URL(string: "omasiv-site:" + $0) })
        #expect(found.count == 1)
        guard case .table(let table) = found.first else {
            Issue.record("no table")
            return
        }
        #expect(table.rows.map { $0.map(words) } == [["A", "B"], ["[picture]", "see [picture] it"]])
        guard case .picture(let cat) = table.rows[1][0].parts.first else {
            Issue.record("no picture")
            return
        }
        #expect(cat.name == "A cat" && cat.address == "/c.png")
    }

    @Test func picturesStandBetweenTheText() {
        let found = segments("Look ![A cat](c.png) there\n\n![](https://x.dev/d.png)")
        #expect(
            found.compactMap { if case .text(let text) = $0 { text.string } else { nil } } == ["Look", "there"])
        #expect(
            pictures("Look ![A cat](c.png) there\n\n![](https://x.dev/d.png)") == [
                CopyPicture(url: URL(string: "https://example.com/a/c.png")!, name: "A cat", link: nil),
                CopyPicture(url: URL(string: "https://x.dev/d.png")!, name: "", link: nil),
            ])
    }

    /// The system's parser loses these by itself.
    @Test func aPictureInALinkKeepsBoth() {
        #expect(
            pictures("[![Me.](https://x.dev/a_,200_.jpg)](/me) [![](b.png \"t\")](javascript:1)") == [
                CopyPicture(
                    url: URL(string: "https://x.dev/a_,200_.jpg")!, name: "Me.",
                    link: URL(string: "https://example.com/me")),
                CopyPicture(url: URL(string: "https://example.com/a/b.png")!, name: "", link: nil, caption: "t"),
            ])
        #expect(texts("```\n[![x](a.png)](b)\n```").map(\.string) == ["[![x](a.png)](b)"])
    }

    @Test func onlySafeLinksOpen() {
        #expect(links("[x](/y)") == ["https://example.com/y"])
        #expect(links("[x](mailto:a@example.com)") == ["mailto:a@example.com"])
        #expect(links("[x](omasiv://do) [y](file:///etc/hosts) [z](javascript:1) [h](omasiv-highlight:0)").isEmpty)
        #expect(pictures("![x](file:///etc/hosts) ![y](data:image/png;base64,AA)").isEmpty)
        #expect(SavedCopy.note("[x](omasiv-highlight:0)").runs.allSatisfy { $0.link == nil })
    }

    @Test func aNoteKeepsItsLines() {
        #expect(String(SavedCopy.note("a **b**\n\n- c").characters) == "a b\n\n- c")
    }

    @Test func aQuoteNamesItsSource() {
        #expect(
            SavedCopy.quote(" a\n\nb ", title: "T", url: "https://x.dev")
                == "> a\n>\n> b\n>\n> — [T](https://x.dev)\n")
        #expect(
            SavedCopy.quote("# a\n---", title: "T [1]", url: "https://x.dev/a_(b)")
                == "> \\# a\n>\n> \\---\n>\n> — [T \\[1\\]](<https://x.dev/a_(b)>)\n")
        #expect(SavedCopy.link("", url: "https://x.dev") == "[https://x.dev](https://x.dev)")
    }

    @Test func aLongCopyIsCutBetweenParagraphs() {
        let paragraph = String(repeating: "word ", count: 1_000).trimmingCharacters(in: .whitespaces)
        let found = texts(Array(repeating: paragraph, count: 10).joined(separator: "\n\n"))
        #expect(found.count == 2)
        #expect(found.flatMap(\.paragraphs).count == 10)
    }

    @Test func anEmptyCopyHasNothing() {
        #expect(segments("").isEmpty && segments("\n\n").isEmpty)
    }
}

@Suite("Highlights in a saved copy")
struct CopyMarkTests {
    private func marked(_ highlights: [String], _ markdown: String) -> [[String]] {
        let found = segments(markdown)
        let marks = CopyMarks.find(highlights, in: found)
        return found.enumerated().map { index, segment in
            guard case .text(let text) = segment else { return [] }
            return (marks[index] ?? []).map { (text.string as NSString).substring(with: $0.range) }
        }
    }

    @Test func aPassageIsFoundWhateverItsLineBreaks() {
        #expect(marked(["two\n\nthree"], "one two\n\nthree four") == [["two\nthree"]])
        #expect(marked(["b c"], "- a b\n- c d") == [["b\n•\tc"]], "markers do not count")
        #expect(marked(["é 👩‍👩‍👧 x"], "a é 👩‍👩‍👧 x") == [["é 👩‍👩‍👧 x"]])
    }

    @Test func onePassageCanCrossAPicture() {
        #expect(marked(["one two"], "one\n\n![](p.png)\n\ntwo") == [["one"], [], ["two"]])
    }

    @Test func onesThatAreGoneHaveNoPlace() {
        #expect(marked(["gone", "", "one"], "one") == [["one"]])
        #expect(CopyMarks.find(["one"], in: segments("one")) == [0: [CopyMark(range: NSRange(0..<3), highlight: 0)]])
    }

    @Test func whatIsSelectedIsFoundAgain() throws {
        let source = "# Title\n\n- one *two*\n- three\n\n```\na\nb\n```"
        let text = try #require(texts(source).first)
        let range = (text.string as NSString).range(
            of: "two*\n•\tthree\na\u{2028}b".replacingOccurrences(of: "*", with: ""))
        let passage = text.passage(range)
        #expect(passage == "two\nthree\na\nb")
        #expect(CopyMarks.find([passage], in: [.text(text)])[0]?.map(\.range) == [range])
        #expect(text.passage(NSRange(location: 900, length: 5)).isEmpty)
    }

    @MainActor
    @Test func aHighlightOpensAndALinkInItStaysALink() throws {
        let text = try #require(texts("see [this](https://x.dev) now").first)
        let mark = CopyMark(range: NSRange(0..<12), highlight: 3)
        let drawn = CopyStyle.attributed(text, marks: [mark])
        let addresses = [0, 5, 9].map { drawn.attribute(.link, at: $0, effectiveRange: nil) as? URL }
        #expect(addresses.map { $0.flatMap(CopyStyle.highlight(of:)) } == [3, nil, 3])
        #expect(addresses[1] == URL(string: "https://x.dev"))
    }

    @MainActor
    @Test func theTextFollowsTheReadingOptions() throws {
        let text = try #require(texts("# Big\n\nplain **bold** `code`").first)
        var style = ReadingStyle()
        style.resize(by: 4)
        style.typeface = .serif
        style.spacing = .relaxed
        func font(_ word: String, _ style: ReadingStyle) throws -> PlatformFont {
            let place = (text.string as NSString).range(of: word).location
            let drawn = CopyStyle.attributed(text, marks: [], reading: style)
            let paragraph = drawn.attribute(.paragraphStyle, at: place, effectiveRange: nil) as? NSParagraphStyle
            #expect(paragraph?.lineSpacing == style.spacing.points)
            return try #require(drawn.attribute(.font, at: place, effectiveRange: nil) as? PlatformFont)
        }
        for word in ["Big", "plain", "bold", "code"] {
            let (old, new) = try (font(word, ReadingStyle()), font(word, style))
            #expect(abs(new.pointSize - old.pointSize * 1.4) < 0.01)
            #expect((new.fontName == old.fontName) == (word == "code"), "code keeps its own font")
        }
    }

    @Test func aBackdropFillsTheColumn() {
        let lines = CGRect(x: 0, y: 12, width: 50, height: 32)
        let frame = CGRect(x: 12, y: 100, width: 50, height: 80)
        #expect(
            CopyFragment.backdrop(.code, lines: lines, frame: frame, width: 300)
                == CGRect(x: -12, y: 2, width: 300, height: 52))
        #expect(
            CopyFragment.backdrop(.quote, lines: lines, frame: frame, width: 300)
                == CGRect(x: -12, y: 12, width: 3, height: 32))
    }
}

#if os(macOS)
    import AppKit

    /// The real text view, with no window.
    @Suite("The text of a copy in its view")
    @MainActor
    struct CopyTextViewTests {
        private func view(_ markdown: String) throws -> CopyNSTextView {
            let text = try #require(texts(markdown).first)
            let view = CopyNSTextView(usingTextLayoutManager: true)
            view.textContainerInset = .zero
            view.textContainer?.lineFragmentPadding = 0
            view.textContainer?.widthTracksTextView = false
            view.textStorage?.setAttributedString(CopyStyle.attributed(text, marks: []))
            return view
        }

        @Test func itIsAsTallAsItsText() throws {
            let words = try view(String(repeating: "some words ", count: 100))
            let (narrow, wide) = (words.height(for: 200), words.height(for: 600))
            #expect(narrow > wide * 2 && wide > 0)
            #expect(words.height(for: 200) == narrow)
        }

        @Test func codeIsShadedAcrossTheColumn() throws {
            let code = try view("```\na\nb\n```")
            let layout = CopyLayout()
            code.textLayoutManager?.delegate = layout
            let size = CGSize(width: 200, height: code.height(for: 200))
            code.frame = CGRect(origin: .zero, size: size)
            let context = try #require(
                CGContext(
                    data: nil, width: 200, height: Int(size.height), bitsPerComponent: 8, bytesPerRow: 800,
                    space: CGColorSpaceCreateDeviceRGB(), bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue))
            var fragments: [NSTextLayoutFragment] = []
            let manager = try #require(code.textLayoutManager)
            manager.enumerateTextLayoutFragments(from: nil, options: .ensuresLayout) {
                fragments.append($0)
                return true
            }
            let fragment = try #require(fragments.first as? CopyFragment)
            #expect(fragments.count == 1, "a block of code is one paragraph")
            fragment.draw(at: fragment.layoutFragmentFrame.origin, in: context)
            let data = try #require(context.data).assumingMemoryBound(to: UInt8.self)
            let middle = Int(fragment.layoutFragmentFrame.minY + 24)
            let row = (Int(size.height) - 1 - middle) * 800
            #expect(data[row + 3] == 255 && data[row + 199 * 4 + 3] == 255)
        }
    }
#endif

@Suite("The pictures of a saved copy")
struct CopyPictureTests {
    private let folder = FileManager.default.temporaryDirectory.appending(path: UUID().uuidString)
    private let address = URL(string: "http://x.dev/a.png")!

    private actor Site {
        var asked: [URLRequest] = []
        func note(_ request: URLRequest) { asked.append(request) }
    }

    private func png(_ width: Int, _ height: Int) throws -> Data {
        let context = try #require(
            CGContext(
                data: nil, width: width, height: height, bitsPerComponent: 8, bytesPerRow: 0,
                space: CGColorSpaceCreateDeviceRGB(), bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue))
        let data = NSMutableData()
        let target = try #require(
            CGImageDestinationCreateWithData(data, UTType.png.identifier as CFString, 1, nil))
        CGImageDestinationAddImage(target, try #require(context.makeImage()), nil)
        #expect(CGImageDestinationFinalize(target))
        return data as Data
    }

    private func store(_ body: Data, status: Int = 200, site: Site = Site(), limit: Int = 1_000_000) -> CopyPictures {
        CopyPictures(folder: folder, limit: limit) { request in
            await site.note(request)
            let file = FileManager.default.temporaryDirectory.appending(path: UUID().uuidString)
            try body.write(to: file)
            let url = try #require(request.url)
            return (file, HTTPURLResponse(url: url, statusCode: status, httpVersion: nil, headerFields: nil)!)
        }
    }

    @Test func itIsAskedForOnceAndSaysNothingAboutTheReader() async throws {
        let site = Site()
        let body = try png(40, 20)
        #expect(await store(body, site: site).shape(address) == nil)
        let first = store(body, site: site)
        #expect(try await first.picture(address).image.width == 40)
        #expect(await first.shape(address) == CGSize(width: 40, height: 20))
        // Another launch of the app finds it in the cache.
        #expect(try await store(Data(), status: 500, site: site).picture(address).image.height == 20)
        let asked = await site.asked
        #expect(asked.count == 1)
        #expect(asked[0].url?.absoluteString == "https://x.dev/a.png")
        #expect(!asked[0].httpShouldHandleCookies)
        #expect(asked[0].allHTTPHeaderFields?.keys.sorted() == ["User-Agent"])
    }

    @Test func whatIsNoPictureIsNotKept() async throws {
        await #expect(throws: CopyPictures.Failure.self) {
            _ = try await store(Data("<html>".utf8)).picture(address)
        }
        let body = try png(4, 4)
        await #expect(throws: CopyPictures.Failure.self) { _ = try await store(body, status: 404).picture(address) }
        #expect((try? FileManager.default.contentsOfDirectory(atPath: folder.path)) ?? [] == [])
    }

    @Test func aHugePictureIsReadSmaller() async throws {
        #expect(try await store(png(5000, 100)).picture(address).image.width == CopyPictures.largestSide)
    }

    @Test func theCacheStaysUnderItsLimit() async throws {
        let body = try png(8, 8)
        let pictures = store(body, limit: body.count)
        for name in ["a", "b", "c"] { _ = try await pictures.picture(URL(string: "https://x.dev/\(name)")!) }
        #expect(try FileManager.default.contentsOfDirectory(atPath: folder.path).count == 1)
    }

    @Test func thePreviewHasTheRightEnding() async throws {
        let pictures = try store(png(8, 8))
        let found = try await pictures.picture(address)
        #expect(try await pictures.preview(found, name: "../A cat!").lastPathComponent == "A cat.png")
        #expect(try await pictures.preview(found, name: "").lastPathComponent == "Picture.png")
    }
}
