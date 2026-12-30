import CoreGraphics
import Foundation
import ImageIO
import Testing
import UniformTypeIdentifiers

import OmasivKit
@testable import OmasivUI

@MainActor
struct SiteIconStoreTests {
    private func folder() -> URL {
        FileManager.default.temporaryDirectory.appendingPathComponent("SiteIconStoreTests-\(UUID().uuidString)")
    }

    private func png(width: Int) throws -> Data {
        let context = try #require(
            CGContext(
                data: nil, width: width, height: width, bitsPerComponent: 8, bytesPerRow: 0,
                space: CGColorSpaceCreateDeviceRGB(), bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue))
        context.setFillColor(CGColor(red: 1, green: 0, blue: 0, alpha: 1))
        context.fill(CGRect(x: 0, y: 0, width: width, height: width))
        let image = try #require(context.makeImage())
        let data = NSMutableData()
        let target = try #require(CGImageDestinationCreateWithData(data, UTType.png.identifier as CFString, 1, nil))
        CGImageDestinationAddImage(target, image, nil)
        #expect(CGImageDestinationFinalize(target))
        return data as Data
    }

    @Test func aKeptIconIsReadAgainAndRemoved() throws {
        let dir = folder()
        defer { try? FileManager.default.removeItem(at: dir) }
        let site = UUID()
        let store = SiteIconStore(folder: dir)
        #expect(store.image(for: site) == nil)
        try store.keep(try png(width: 32), for: site)
        #expect(store.image(for: site)?.width == 32)
        #expect(SiteIconStore(folder: dir).image(for: site)?.width == 32)
        store.remove(for: site)
        #expect(store.image(for: site) == nil)
        #expect(SiteIconStore(folder: dir).image(for: site) == nil)
    }

    @Test func dataThatIsNotAPictureIsRefused() {
        let dir = folder()
        defer { try? FileManager.default.removeItem(at: dir) }
        let store = SiteIconStore(folder: dir)
        #expect(throws: (any Error).self) { try store.keep(Data("<svg/>".utf8), for: UUID()) }
    }

    /// What the General page does with what a live site offers: every way ends in something the user sees.
    @Test func aFetchKeepsOneSmallIconAndAsksAboutTheRest() throws {
        func icon(_ url: String, _ data: Data, tooLarge: Bool = false) -> SiteIcon {
            SiteIcon(
                url: url, type: "image/png", size: Int64(data.count), tooLarge: tooLarge, data: data.base64EncodedString())
        }
        let small = try png(width: 16)
        let large = try png(width: 64)
        let broken = Data("x".utf8)

        guard case .none = IconFetch([]) else { return #expect(Bool(false), "nothing offered") }
        guard case .none = IconFetch([icon("x", broken)]) else { return #expect(Bool(false), "nothing drawable") }
        guard case .keep(let kept) = IconFetch([icon("x", broken), icon("s", small)]) else {
            return #expect(Bool(false), "one small icon is kept")
        }
        #expect(kept.data == small)
        // One that is too large is asked about, also when it is the only one.
        guard case .choose(let one) = IconFetch([icon("l", large, tooLarge: true)]) else {
            return #expect(Bool(false), "a large icon is asked about")
        }
        #expect(one.items.map(\.id) == ["l"])
        guard case .choose(let both) = IconFetch([icon("l", large, tooLarge: true), icon("s", small)]) else {
            return #expect(Bool(false), "several are asked about")
        }
        #expect(both.items.map(\.id) == ["l", "s"])
    }

    @Test func theFirstSmallDrawableIconIsChosen() throws {
        func icon(_ data: Data, tooLarge: Bool = false) -> SiteIcon {
            SiteIcon(url: "u", type: "image/png", size: Int64(data.count), tooLarge: tooLarge, data: data.base64EncodedString())
        }
        let small = try png(width: 16)
        let large = try png(width: 64)
        let chosen = SiteIconStore.firstSmall([icon(large, tooLarge: true), icon(Data("x".utf8)), icon(small)])
        #expect(chosen == small)
        #expect(SiteIconStore.firstSmall([icon(large, tooLarge: true)]) == nil)
    }

    @Test func aDraftReadsAsItsPost() {
        #expect(SiteGeneralSettings.draftTitle("posts/hello-world") == "hello-world")
        #expect(SiteGeneralSettings.draftTitle("hello") == "hello")
    }
}
