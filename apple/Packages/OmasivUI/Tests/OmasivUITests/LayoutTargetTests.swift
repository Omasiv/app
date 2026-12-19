import Testing

@testable import OmasivUI

@Suite("Layout target")
struct LayoutTargetTests {
    @Test func phoneWithoutHingeIsIPhone() {
        #expect(LayoutTarget.resolve(platform: .phone, posture: .none) == .iPhone)
    }

    @Test func phonePosturesResolveToDuoTargets() {
        #expect(LayoutTarget.resolve(platform: .phone, posture: .cover) == .duoCover)
        #expect(LayoutTarget.resolve(platform: .phone, posture: .book) == .duoBook)
        #expect(LayoutTarget.resolve(platform: .phone, posture: .fullOpen) == .duoFull)
    }

    @Test func padIgnoresPosture() {
        #expect(LayoutTarget.resolve(platform: .pad, posture: .none) == .iPad)
        #expect(LayoutTarget.resolve(platform: .pad, posture: .fullOpen) == .iPad)
    }

    @Test func macIsMacWhateverThePosture() {
        #expect(LayoutTarget.resolve(platform: .mac, posture: .book) == .mac)
    }

    @Test func familiesShareLayouts() {
        #expect(LayoutTarget.iPhone.family == .phone)
        #expect(LayoutTarget.duoCover.family == .phone)
        #expect(LayoutTarget.duoBook.family == .book)
        #expect(LayoutTarget.duoFull.family == .tablet)
        #expect(LayoutTarget.iPad.family == .tablet)
        #expect(LayoutTarget.mac.family == .mac)
    }
}

@Suite("Platform for a window")
struct PlatformForWindowTests {
    @Test func aCompactIPadWindowIsLaidOutAsAPhone() {
        #expect(LayoutPlatform.forWindow(.pad, compactWidth: true) == .phone)
    }

    @Test func aRegularIPadWindowStaysAnIPad() {
        #expect(LayoutPlatform.forWindow(.pad, compactWidth: false) == .pad)
    }

    @Test func thePhoneAndTheMacAreUnchanged() {
        #expect(LayoutPlatform.forWindow(.phone, compactWidth: true) == .phone)
        #expect(LayoutPlatform.forWindow(.phone, compactWidth: false) == .phone)
        #expect(LayoutPlatform.forWindow(.mac, compactWidth: true) == .mac)
    }
}
