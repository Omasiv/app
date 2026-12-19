import Foundation

/// The hosts a site can deploy to (ADR 0103). The raw value is the provider ID the core uses and the site stores.
public enum DeployHost: String, CaseIterable, Identifiable, Sendable {
    case netlify
    case vercel
    case cloudflarePages = "cloudflare-pages"

    public var id: String { rawValue }

    /// The name a person sees.
    public var title: String {
        switch self {
        case .netlify: "Netlify"
        case .vercel: "Vercel"
        case .cloudflarePages: "Cloudflare"
        }
    }

    /// Where the host's token was kept while a host could have only one (ADR 0126). Builds without token records still
    /// read it.
    public var legacyCredentialKey: String { "deploy:\(rawValue)" }

    /// The page where the user makes a token.
    public var tokenPage: URL {
        switch self {
        case .netlify: URL(string: "https://app.netlify.com/user/applications#personal-access-tokens")!
        case .vercel: URL(string: "https://vercel.com/account/settings/tokens")!
        case .cloudflarePages: URL(string: "https://dash.cloudflare.com/profile/api-tokens")!
        }
    }

    /// True for a Cloudflare project saved as a plain name, which the core cannot use: it needs the kind and the account.
    public func needsProjectAgain(_ project: String) -> Bool {
        self == .cloudflarePages && !project.hasPrefix("pages/") && !project.hasPrefix("worker/")
    }

    /// A failed call in words that name the host.
    func explained(_ error: OmasivError) -> OmasivError {
        switch error.code {
        case "auth":
            OmasivError(code: error.code, message: "\(title) refused the token. Check it and its permissions.")
        case "network":
            OmasivError(code: error.code, message: "Could not read from \(title): \(error.message)")
        default: error
        }
    }
}

/// What the list knows about a site's last deploy: its status, or why it could not be read (for example, no token).
public enum DeployHealth: Equatable, Sendable {
    case status(DeployStatus)
    case unavailable(String)

    /// True when the last build on the publish branch failed.
    public var failed: Bool {
        if case .status(let s) = self { return s.known && s.status == "failure" }
        return false
    }
}

extension DeployStatus {
    /// The state in words a person reads, for the deploy screen and the list.
    public var statusTitle: String {
        switch status {
        case "failure": "Failed"
        case "success": "Succeeded"
        case "active": "In progress"
        case "canceled": "Canceled"
        default: status
        }
    }
}

/// Asks deploy hosts about a token. The app uses `SiteClient`, and tests use a fake.
public protocol DeployHostReader: Sendable {
    func deployAccounts(_ host: DeployHost, token: String, accountID: String) async throws -> [DeployAccount]
    func deployProjects(_ host: DeployHost, token: String, accountID: String) async throws -> [DeployProject]
}

extension SiteClient: DeployHostReader {}
