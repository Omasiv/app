import Foundation
import OmasivCore

/// A host the app signs in to with its device flow (ADR 0082, ADR 0096).
public enum SignInHost: String, CaseIterable, Identifiable, Sendable {
    public var id: String { rawValue }

    case github
    case gitlab

    public var label: String {
        switch self {
        case .github: "GitHub"
        case .gitlab: "GitLab"
        }
    }

    /// The git host the token is kept under.
    public var host: String {
        switch self {
        case .github: "github.com"
        case .gitlab: "gitlab.com"
        }
    }
}

/// A started sign-in: the code the user types on the host's page, and what the polls need.
public struct DeviceSignIn: Equatable, Sendable {
    public let host: SignInHost
    public let deviceCode: String
    public let userCode: String
    public let verificationURI: String
    public let interval: Int64
    public let expiresIn: Int64
}

/// One answer to a poll. credential is set only when the status is signedIn.
public struct SignInPoll: Equatable, Sendable {
    public let status: String
    public let interval: Int64
    public let credential: GitCredential?
}

/// The device flow for GitHub and GitLab. The client IDs are public (no secret), and the shell passes them on every call.
public struct SignInClient: Sendable {
    public let gitHubClientID: String
    public let gitLabClientID: String

    public init(gitHubClientID: String, gitLabClientID: String) {
        self.gitHubClientID = gitHubClientID
        self.gitLabClientID = gitLabClientID
    }

    public func clientID(for host: SignInHost) -> String {
        switch host {
        case .github: gitHubClientID
        case .gitlab: gitLabClientID
        }
    }

    public func start(_ host: SignInHost) async throws -> DeviceSignIn {
        let id = clientID(for: host)
        return try await Task.detached {
            switch host {
            case .github:
                let d = try CoreReply.value(GitHubDevice.self, from: BridgeGitHubStartSignIn(id))
                return DeviceSignIn(
                    host: host, deviceCode: d.deviceCode, userCode: d.userCode,
                    verificationURI: d.verificationURI, interval: d.interval, expiresIn: d.expiresIn)
            case .gitlab:
                let d = try CoreReply.value(GitLabDevice.self, from: BridgeGitLabStartSignIn(id))
                return DeviceSignIn(
                    host: host, deviceCode: d.deviceCode, userCode: d.userCode,
                    verificationURI: d.verificationURI, interval: d.interval, expiresIn: d.expiresIn)
            }
        }.value
    }

    /// Asks once. The caller keeps the pace: wait `interval` seconds, or the new interval after slowDown.
    public func poll(_ sign: DeviceSignIn, now: Date = Date()) async throws -> SignInPoll {
        let id = clientID(for: sign.host)
        return try await Task.detached {
            switch sign.host {
            case .github:
                let p = try CoreReply.value(GitHubPoll.self, from: BridgeGitHubPollSignIn(id, sign.deviceCode))
                guard p.status == "signedIn" else {
                    return SignInPoll(status: p.status, interval: p.interval, credential: nil)
                }
                return SignInPoll(
                    status: p.status, interval: p.interval,
                    credential: GitCredential(
                        provider: "github", username: p.login, token: p.access, refresh: p.refresh,
                        expiresAt: Self.expiry(p.expiresIn, from: now)))
            case .gitlab:
                let p = try CoreReply.value(GitLabPoll.self, from: BridgeGitLabPollSignIn(id, sign.deviceCode))
                guard p.status == "signedIn" else { return SignInPoll(status: p.status, interval: 0, credential: nil) }
                return SignInPoll(
                    status: p.status, interval: 0,
                    credential: GitCredential(
                        provider: "gitlab", username: p.username, token: p.access, refresh: p.refresh,
                        expiresAt: Self.expiry(p.expiresIn, from: now)))
            }
        }.value
    }

    /// Trades the refresh token of a signed-in credential for a new pair. The caller saves the result before using it.
    public func refresh(_ credential: GitCredential, now: Date = Date()) async throws -> GitCredential {
        guard let host = SignInHost(rawValue: credential.provider) else {
            throw OmasivError(code: "auth", message: "this sign-in cannot be refreshed: sign in again")
        }
        let id = clientID(for: host)
        let refresh = credential.refresh
        let renewed: (access: String, refresh: String, expiresIn: Int64) = try await Task.detached {
            switch host {
            case .github:
                let p = try CoreReply.value(GitHubPoll.self, from: BridgeGitHubRefreshSignIn(id, refresh))
                return (p.access, p.refresh, p.expiresIn)
            case .gitlab:
                let p = try CoreReply.value(GitLabPoll.self, from: BridgeGitLabRefreshSignIn(id, refresh))
                return (p.access, p.refresh, p.expiresIn)
            }
        }.value
        var next = credential
        next.token = renewed.access
        next.refresh = renewed.refresh
        next.expiresAt = Self.expiry(renewed.expiresIn, from: now)
        return next
    }

    static func expiry(_ seconds: Int64, from now: Date) -> Date? {
        seconds > 0 ? now.addingTimeInterval(TimeInterval(seconds)) : nil
    }
}
