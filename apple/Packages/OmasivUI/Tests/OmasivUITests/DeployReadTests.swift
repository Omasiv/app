import Foundation
import OmasivKit
import Testing

@testable import OmasivUI

@MainActor
@Suite("Reading the last deploys")
struct DeployReadTests {
    private actor Host {
        private(set) var asked: [String] = []
        private var answers: [DeployHealth]
        private var waiting: CheckedContinuation<Void, Never>?
        private let isSlow: Bool

        init(_ answers: [DeployHealth], isSlow: Bool = false) { (self.answers, self.isSlow) = (answers, isSlow) }

        func answer(_ site: Site) async -> DeployHealth {
            asked.append(site.name)
            let answer = answers.count > 1 ? answers.removeFirst() : answers[0]
            if isSlow, asked.count == 1 { await withCheckedContinuation { waiting = $0 } }
            return answer
        }

        var isWaiting: Bool { waiting != nil }
        func release() { waiting?.resume() }
    }

    private static func status(_ word: String) -> DeployHealth {
        .status(
            DeployStatus(
                host: "netlify", known: true, buildId: "1", stage: "", status: word, branch: "main", commitHash: "",
                commitMessage: "", createdAt: "", url: "", message: ""))
    }

    private static func word(_ health: DeployHealth?) -> String? {
        guard case .status(let status)? = health else { return nil }
        return status.status
    }

    private func reader(_ host: Host) -> SiteHealthReader {
        SiteHealthReader(client: PreviewSupport.model().client) { await host.answer($0) }
    }

    private let site = Site(name: "blog", url: "https://example.com/a/blog.git", deployHost: "netlify")

    @Test func aSiteWithAHostIsAskedOnceWhileItsAnswerIsFresh() async {
        let host = Host([Self.status("success")])
        let reader = reader(host)
        let plain = Site(name: "plain", url: "https://example.com/a/plain.git")
        await reader.readDeploys(of: [site, plain])
        await reader.readDeploys(of: [site, plain])
        #expect(await host.asked == ["blog"])
        #expect(Self.word(reader.deploy[site.id]) == "success")
        await reader.readDeploys(of: [site], olderThan: 0)
        #expect(await host.asked.count == 2)
    }

    @Test func aFailedReadIsTriedAgain() async {
        let host = Host([.unavailable("offline"), Self.status("success")])
        let reader = reader(host)
        await reader.readDeploys(of: [site])
        #expect(Self.word(reader.deploy[site.id]) == nil)
        await reader.readDeploys(of: [site])
        #expect(Self.word(reader.deploy[site.id]) == "success")
    }

    @Test func anAnswerOfTheHostBeforeIsDropped() async {
        let host = Host([Self.status("failure"), Self.status("success")], isSlow: true)
        let reader = reader(host)
        let first = Task { await reader.readDeploys(of: [site]) }
        while await !host.isWaiting { await Task.yield() }
        // The site gets another host while the first is asked.
        reader.forgetDeploy(site.id)
        await reader.readDeploys(of: [site])
        await host.release()
        await first.value
        #expect(Self.word(reader.deploy[site.id]) == "success")
    }
}
