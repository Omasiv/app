import OmasivKit
import Testing

@testable import OmasivUI

struct DeployHistoryTests {
    private func build(status: String, stage: String = "deploy", message: String = "", trigger: String = "push")
        -> DeployBuild
    {
        DeployBuild(
            id: "b", created: "2026-12-17T10:00:00Z", trigger: trigger, branch: "main", commitHash: "abcdef123",
            message: message, stage: stage, status: status, url: "")
    }

    @Test func buildsAreNamedAsPressroomNamedThem() {
        #expect(DeployHistory.state(of: build(status: "success")) == .live)
        #expect(DeployHistory.state(of: build(status: "success", stage: "build")) == .building)
        #expect(DeployHistory.state(of: build(status: "failure")) == .failed)
        #expect(DeployHistory.state(of: build(status: "active")) == .building)
        #expect(DeployHistory.state(of: build(status: "canceled")) == .stopped)
    }

    @Test func aBuildWithoutAMessageSaysWhatStartedIt() {
        #expect(DeployHistory.title(of: build(status: "success", message: "Fix links")) == "Fix links")
        #expect(DeployHistory.title(of: build(status: "success", trigger: "hook")) == "No commit message (hook)")
        #expect(DeployHistory.title(of: build(status: "success", trigger: "unknown")) == "No commit message")
        #expect(DeployHistory.detail(of: build(status: "success")) == "deploy · push · main · abcdef1")
    }

    @Test func theFirstErrorIsFoundPastColourCodes() {
        let lines = ["npm run build", "\u{1B}[33mwarning\u{1B}[0m deprecated", "\u{1B}[31mError: missing page\u{1B}[0m", "failed"]
        #expect(DeployHistory.tone(of: lines[1]) == .warning)
        #expect(DeployHistory.firstError(lines) == 2)
        #expect(DeployHistory.clean(lines[2]) == "Error: missing page")
        #expect(DeployHistory.firstError(["all good", "done"]) == nil)
    }

    @Test func theLogIsBesideTheListWhereThereIsRoom() {
        #expect(DeployHistory.isLogBeside(.mac, width: 500))
        #expect(DeployHistory.isLogBeside(.iPad, width: 860) && !DeployHistory.isLogBeside(.iPad, width: 540))
        for target in [LayoutTarget.iPhone, .duoCover, .duoBook, .duoFull] {
            #expect(!DeployHistory.isLogBeside(target, width: 900))
        }
    }
}
