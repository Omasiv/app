import Foundation
import Testing

@testable import OmasivKit

@Suite("App distribution")
struct AppDistributionTests {
    @Test func isSandboxedMatchesTheSystemVariable() {
        let set = ProcessInfo.processInfo.environment["APP_SANDBOX_CONTAINER_ID"] != nil
        #expect(AppDistribution.isSandboxed == set)
    }
}
