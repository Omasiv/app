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
        case .cloudflarePages: "Cloudflare Pages"
        }
    }

    /// Where the host's token is kept. It is kept apart from the git tokens, which use the git host as the key.
    public var credentialKey: String { "deploy:\(rawValue)" }

    /// What the project field asks for on this host.
    public var projectHint: String {
        switch self {
        case .netlify: "Site ID"
        case .vercel: "Project ID"
        case .cloudflarePages: "Project name"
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
