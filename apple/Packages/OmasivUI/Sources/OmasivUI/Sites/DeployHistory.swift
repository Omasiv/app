import Foundation
import OmasivKit
import SwiftUI

/// What the Deploys page says about a build and its log (ADR 0191), kept apart from the view so it can be tested.
enum DeployHistory {
    /// A build's state, in Pressroom's words.
    enum State: Equatable {
        case live, failed, building, stopped

        var word: String {
            switch self {
            case .live: "Live"
            case .failed: "Failed"
            case .building: "Building"
            case .stopped: "Stopped"
            }
        }

        var symbol: String {
            switch self {
            case .live: "checkmark"
            case .failed: "xmark"
            case .building: "circle.dotted"
            case .stopped: "minus"
            }
        }
    }

    /// The core's status ("active", "success", "failure", "canceled") as a state. A success short of the deploy step is
    /// still building.
    static func state(of build: DeployBuild) -> State {
        switch build.status {
        case "success": build.stage.isEmpty || build.stage == "deploy" ? .live : .building
        case "failure": .failed
        case "canceled": .stopped
        default: .building
        }
    }

    /// The commit message, or what started the build when there is none.
    static func title(of build: DeployBuild) -> String {
        if !build.message.isEmpty { return build.message }
        let trigger = build.trigger.isEmpty || build.trigger == "unknown" ? "" : " (\(build.trigger))"
        return "No commit message" + trigger
    }

    /// Stage, trigger, branch and short commit, the ones the host gave.
    static func detail(of build: DeployBuild) -> String {
        [
            build.stage, build.trigger == "unknown" ? "" : build.trigger, build.branch,
            String(build.commitHash.prefix(7)),
        ]
        .filter { !$0.isEmpty }
        .joined(separator: " · ")
    }

    /// Whether a build's log opens beside the list, not in a sheet: always on the Mac, and on an iPad page wide enough for
    /// both (ADR 0218).
    static func isLogBeside(_ target: LayoutTarget, width: CGFloat) -> Bool {
        target == .mac || (target == .iPad && width >= 720)
    }

    static func created(_ build: DeployBuild) -> Date? {
        try? Date(build.created, strategy: .iso8601)
    }

    /// A log line's tone. Pressroom's cues: errors first, then warnings.
    enum Tone: Equatable { case plain, warning, error }

    nonisolated(unsafe) private static let error =
        /(?i)\b(error|err!|failed|failure|fatal|exception|cannot find|not found|unhandled)\b|✘|✗|^\s*(error|ERR_|ELIFECYCLE)/
    nonisolated(unsafe) private static let warning = /(?i)\b(warn(ing)?|deprecated)\b/
    nonisolated(unsafe) private static let escape = /\x{1B}\[[0-9;?]*[A-Za-z]/

    /// The line without terminal colour codes.
    static func clean(_ line: String) -> String {
        line.replacing(escape, with: "").replacingOccurrences(of: "\r", with: "")
    }

    static func tone(of line: String) -> Tone {
        let text = clean(line)
        if text.contains(error) { return .error }
        if text.contains(warning) { return .warning }
        return .plain
    }

    /// The first line a reader should look at: the first error.
    static func firstError(_ lines: [String]) -> Int? {
        lines.firstIndex { tone(of: $0) == .error }
    }
}

extension View {
    /// Keeps the sites' last deploys known while the page is on screen: when it opens, when the sites are loaded, and when
    /// one gets a deploy host or another project (ADR 0238).
    func readsDeploys(of sites: [Site], in model: AppModel) -> some View {
        let unknown = sites.filter { $0.deployHost != nil && model.deploy[$0.id] == nil }.map(\.id)
        return task(id: unknown) { await model.readDeploys(of: sites) }
    }
}
