import Foundation
import OmasivKit
import OmasivSync
import Testing

@testable import OmasivUI

private let now = Date(timeIntervalSince1970: 1_797_681_600)  // 19 December 2026

private func account(_ service: Service, _ identity: String, label: String? = nil) -> SyncedServiceAccount {
    SyncedServiceAccount(
        id: SyncedServiceAccount.id(service: service.rawValue, identity: identity), service: service.rawValue,
        identity: identity, label: label ?? identity, updatedAt: now)
}

private func names(
    bluesky: [String] = [], fediverse: String = "", micropub: String = "", devto: String = ""
) -> SiteServices {
    SiteServices(bluesky: bluesky, fediverse: fediverse, micropub: micropub, devto: devto)
}

@Suite("The services' rows")
struct ServiceAccountsTests {
    private func row(
        _ service: Service, uses: [String]? = [], isHere: Bool = true, isShared: Bool = false, ends: Date? = nil
    ) -> ServiceAccounts.Row {
        let one = account(service, "x")
        return ServiceAccounts(
            service: service, accounts: [one, account(service == .devto ? .micropub : .devto, "y")],
            uses: uses.map { [one.id: $0] }, present: isHere ? [one.id] : [], shared: isShared ? [one.id] : [],
            sessionEnds: ends.map { [one.id: $0] } ?? [:], now: now, locale: Locale(identifier: "en_GB")
        ).rows[0]
    }

    @Test func aPageListsOnlyItsService() {
        let accounts = [account(.devto, "a"), account(.micropub, "b")]
        let rows = ServiceAccounts(
            service: .devto, accounts: accounts, uses: [:], present: [], shared: [], sessionEnds: [:], now: now
        ).rows
        #expect(rows.map(\.account.identity) == ["a"])
    }

    @Test func aRowNamesItsSites() {
        #expect(row(.devto, uses: ["Field Notes", "Darkroom"]).uses == "Used by Field Notes, Darkroom")
        #expect(row(.devto).uses == "Not used by any site yet")
        #expect(row(.devto, uses: nil).uses == nil, "nothing is said until the sites have been read")
        #expect(row(.storage).uses == nil)
    }

    @Test func removingSaysWhatHappens() {
        let missing = " Sites that aren't on this device are not listed."
        #expect(
            row(.devto, uses: ["Field Notes"]).removeMessage
                == "Field Notes uses this account. It can't post with it until you choose another." + missing)
        #expect(
            row(.devto, uses: ["Field Notes", "Darkroom"], isShared: true).removeMessage
                == "Field Notes and Darkroom use this account. They can't post with it until you choose another. Your other devices lose it too."
                + missing)
        #expect(row(.devto).removeMessage == "No site uses this account." + missing)
        #expect(
            row(.devto, uses: nil).removeMessage
                == "A site that uses this account can't post with it until you choose another." + missing)
        #expect(row(.storage).removeMessage == "The files in the storage stay as they are.")
    }

    @Test func aMissingSecretSaysSo() {
        #expect(row(.devto).badge == nil)
        #expect(row(.devto, isHere: false).badge == "Not on this device")
        #expect(row(.bluesky, isHere: false).badge == "Not signed in on this device")
    }

    @Test func theRowSaysWhenBlueskyWasSignedIn() {
        let fresh = row(.bluesky, ends: now.addingTimeInterval(Service.blueskySessionLength))
        #expect(fresh.note == "Signed in 19 December" && fresh.badge == nil)
        #expect(row(.bluesky, ends: now).badge == "Sign in again")
        #expect(row(.bluesky, ends: now.addingTimeInterval(60)).badge == nil)
    }

    @Test func signedInServicesAreSignedOutOf() {
        #expect(row(.bluesky).removeTitle == "Sign out" && row(.fediverse).removeTitle == "Sign out")
        #expect(row(.storage).removeTitle == "Remove" && row(.devto).removeTitle == "Remove")
    }

    @Test func theActionSaysWhatItChanges() {
        #expect(row(.fediverse).editTitle == "Sign in again")
        #expect(row(.fediverse, isHere: false).editTitle == "Sign in")
        #expect(row(.storage).editTitle == "Edit")
        #expect(row(.micropub).editTitle == "Replace token")
        #expect(row(.devto).editTitle == "Replace key")
    }

    @Test func sitesAreMatchedToTheAccountsTheyName() {
        let accounts = [
            account(.bluesky, "did:plc:a"), account(.fediverse, "sid@social.example"),
            account(.micropub, "https://b.example/mp"), account(.devto, "sid"), account(.devto, "other"),
        ]
        let uses = ServiceAccounts.uses(
            of: accounts,
            in: [
                ("One", names(bluesky: ["did:plc:a"], fediverse: "Sid@Social.example", devto: "Sid")),
                ("Two", names(bluesky: ["did:plc:b", "did:plc:a"], micropub: "https://b.example/mp")),
            ])
        #expect(accounts.map { uses[$0.id] ?? [] } == [["One", "Two"], ["One"], ["Two"], ["One"], []])
    }
}

@Suite("Storage providers")
struct StorageProviderTests {
    @Test func aProviderFillsTheEndpointAndRegion() {
        #expect(StorageProvider.r2.endpoint == "https://<account>.r2.cloudflarestorage.com")
        #expect(StorageProvider.r2.region == "auto")
        #expect(StorageProvider.s3.endpoint == "https://s3.us-east-1.amazonaws.com")
        #expect(StorageProvider.s3.region == "us-east-1")
        #expect(StorageProvider.b2.endpoint == "https://s3.us-west-004.backblazeb2.com")
        #expect(StorageProvider.b2.region == "us-west-004")
        #expect(StorageProvider.wasabi.endpoint == "https://s3.us-east-1.wasabisys.com")
        #expect(StorageProvider.wasabi.region == "us-east-1")
        #expect(StorageProvider.other.endpoint.isEmpty && StorageProvider.other.region.isEmpty)
    }

    @Test func anEndpointNamesItsProvider() {
        for provider in StorageProvider.allCases where provider != .other {
            #expect(
                StorageProvider(endpoint: provider.endpoint.replacingOccurrences(of: "<account>", with: "abc"))
                    == provider)
        }
        #expect(StorageProvider(endpoint: "https://minio.example") == .other)
        #expect(StorageProvider(endpoint: "https://amazonaws.com.example") == .other)
    }
}
