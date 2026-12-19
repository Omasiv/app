import Foundation
import Testing

@testable import OmasivSync

@Suite("Site id migration")
struct SiteIdMigrationTests {
    private let now = Date(timeIntervalSince1970: 5_000)
    private let url = "https://github.com/alice/blog.git"
    private var derived: UUID { SiteIdentity.id(url: url, branch: "main", prefix: "omasiv") }

    private func site(_ id: UUID, removed: Bool = false) -> SyncedSite {
        SyncedSite(id: id, name: "blog", url: url, updatedAt: Date(timeIntervalSince1970: 1_000), removed: removed)
    }

    @Test func aRandomIdMovesToTheDerivedOne() {
        let old = UUID()
        let (migrated, moves) = DeviceState(sites: [site(old)]).migratingSiteIDs(now: now)
        #expect(moves.count == 1)
        #expect(moves.first?.from == old && moves.first?.to == derived)
        #expect(migrated.activeSites.map(\.id) == [derived])
        #expect(migrated.sites.first { $0.id == old }?.removed == true)
    }

    @Test func aSiteAlreadyUsingItsDerivedIdIsLeftAlone() {
        let state = DeviceState(sites: [site(derived)])
        let (migrated, moves) = state.migratingSiteIDs(now: now)
        #expect(moves.isEmpty)
        #expect(migrated == state)
    }

    @Test func anExistingDerivedRecordIsNotDuplicated() {
        let old = UUID()
        let (migrated, moves) = DeviceState(sites: [site(old), site(derived)]).migratingSiteIDs(now: now)
        #expect(moves.count == 1)
        #expect(migrated.activeSites.map(\.id) == [derived])
    }

    @Test func aRemovedSiteIsNotMoved() {
        let old = UUID()
        let (migrated, moves) = DeviceState(sites: [site(old, removed: true)]).migratingSiteIDs(now: now)
        #expect(moves.isEmpty)
        #expect(migrated.activeSites.isEmpty)
    }
}
