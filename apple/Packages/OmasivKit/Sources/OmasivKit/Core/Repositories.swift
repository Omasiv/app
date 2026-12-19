import Foundation
import OmasivCore

/// Lists the repositories a sign-in can reach, for the add-site form (ADR 0098). Only github.com and gitlab.com are
/// listed; other hosts take an address typed in.
public enum RepositoryList {
    public static func load(host: String, token: String, githubAppSlug: String) async throws -> RepoList {
        try await Task.detached {
            switch host.lowercased() {
            case "github.com":
                return try CoreReply.value(RepoList.self, from: BridgeGitHubRepositories(token, githubAppSlug))
            case "gitlab.com":
                return try CoreReply.value(RepoList.self, from: BridgeGitLabRepositories(token))
            default:
                throw OmasivError(
                    code: "unsupported", message: "Repositories can't be listed for \(host). Enter the address instead."
                )
            }
        }.value
    }
}
