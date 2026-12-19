import Foundation
import Testing

@testable import OmasivSync

@Suite("Site identity")
struct SiteIdentityTests {
    private let base = SiteIdentity.id(url: "https://github.com/webxsid/webxsid.git", branch: "main", prefix: "omasiv")

    @Test func theSameRepositoryGivesTheSameId() {
        #expect(
            SiteIdentity.id(url: "https://github.com/webxsid/webxsid.git", branch: "main", prefix: "omasiv") == base)
    }

    @Test func theAddressFormDoesNotChangeTheId() {
        #expect(SiteIdentity.id(url: "https://github.com/webxsid/webxsid", branch: "main", prefix: "omasiv") == base)
        #expect(SiteIdentity.id(url: "https://github.com/webxsid/webxsid/", branch: "main", prefix: "omasiv") == base)
        #expect(
            SiteIdentity.id(url: "HTTPS://GitHub.com/webxsid/webxsid.git", branch: "main", prefix: "omasiv") == base)
    }

    @Test func aDifferentBranchOrFolderIsADifferentSite() {
        #expect(SiteIdentity.id(url: "https://github.com/webxsid/webxsid.git", branch: "dev", prefix: "omasiv") != base)
        #expect(
            SiteIdentity.id(url: "https://github.com/webxsid/webxsid.git", branch: "main", prefix: "drafts") != base)
    }

    @Test func theIdIsAVersion5UUID() {
        let text = Array(base.uuidString)
        #expect(text[14] == "5")
    }
}
