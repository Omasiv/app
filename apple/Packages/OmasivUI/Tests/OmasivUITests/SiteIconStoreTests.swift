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
