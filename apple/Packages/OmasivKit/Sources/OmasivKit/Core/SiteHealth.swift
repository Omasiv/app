import Foundation

/// A site's counts from its overview, as the list shows them (ADR 0102). Drafts are shown but never make a site need
/// attention.
public struct SiteStatus: Equatable, Sendable {
    public enum Attention: Int, Sendable {
        /// A conflict blocks publishing.
        case red = 0
        /// Health issues: a check found something to fix.
        case amber = 1
        case none = 2
    }

    public let drafts: Int
    public let conflicts: Int
    public let issues: Int

    public init(drafts: Int, conflicts: Int, issues: Int) {
        self.drafts = drafts
        self.conflicts = conflicts
        self.issues = issues
    }

    public init(overview: SiteOverview) {
        self.init(
            drafts: Int(overview.draftCount), conflicts: Int(overview.conflictCount), issues: overview.issues.count)
    }

    public var attention: Attention {
        if conflicts > 0 { return .red }
        if issues > 0 { return .amber }
        return .none
    }
}

/// What the list knows about one site: its counts, or why they could not be read (for example, a site that is not set
/// up on this device yet).
public enum SiteHealth: Equatable, Sendable {
    case measured(SiteStatus)
    case unavailable(String)
}
