import Foundation
import Testing

@testable import OmasivKit

@Suite("Services")
struct ServicesTests {
    @Test func aCallbackIsReadFromTheAppsAddressOnly() throws {
        let url = try #require(URL(string: "com.omasiv:/oauth/callback?code=c%2B1&state=s&iss=https%3A%2F%2Fpds.example"))
        let got = try #require(SignInCallback(url))
        #expect(got.code == "c+1" && got.state == "s" && got.issuer == "https://pds.example" && got.error == "")
        let declined = try #require(URL(string: "com.omasiv:/oauth/callback?error=access_denied&state=s"))
        #expect(SignInCallback(declined)?.error == "access_denied")
        for other in ["https://omasiv.com/oauth/callback?code=c", "com.omasiv://evil/oauth/callback?code=c", "com.omasiv:/x?code=c"] {
            #expect(SignInCallback(try #require(URL(string: other))) == nil)
        }
    }

    @Test func refusalsNameTheService() {
        func text(_ service: Service, _ code: String) -> String {
            service.explained(OmasivError(code: code, message: "raw"), bucket: "photos").message
        }
        #expect(text(.devto, "signedOut") == "dev.to refused the key.")
        #expect(text(.micropub, "auth") == "Micropub refused the token.")
        #expect(text(.storage, "auth") == "The storage refused the keys for photos.")
        #expect(text(.storage, "notFound") == "The storage has no bucket named photos.")
        #expect(text(.devto, "network") == "Could not read from dev.to: raw")
        #expect(text(.fediverse, "redirectRefused") == "raw")
    }

    @Test func onlyBlueskyKeepsItsSecretOnTheDevice() {
        let id = UUID()
        for service in Service.allCases {
            #expect(GitCredential.isDeviceOnly(key: service.secretKey(id)) == (service == .bluesky))
        }
    }
}
