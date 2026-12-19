import Foundation
import OmasivKit

/// The list's sections (ADR 0102): sites that need attention first, then the rest. Pinned sites come later, as a shell
/// feature.
public enum SiteGroups {
    public struct Group: Identifiable, Equatable, Sendable {
        public let id: String
        public let title: String
        public let sites: [Site]
    }

    /// Needs attention holds the sites with a conflict or a failed last deploy (red), or a health issue (amber), red first.
    /// Each section is sorted by name. A site whose counts are unavailable is in Other sites.
    public static func make(sites: [Site], health: [UUID: SiteHealth], deploy: [UUID: DeployHealth] = [:]) -> [Group] {
        func attention(_ site: Site) -> SiteStatus.Attention {
            if deploy[site.id]?.failed == true { return .red }
            if case .measured(let status) = health[site.id] { return status.attention }
            return .none
        }
        func byName(_ a: Site, _ b: Site) -> Bool {
            a.name.localizedCaseInsensitiveCompare(b.name) == .orderedAscending
        }
        let needs =
            sites
            .filter { attention($0) != .none }
            .sorted { a, b in
                let (x, y) = (attention(a).rawValue, attention(b).rawValue)
                return x != y ? x < y : byName(a, b)
            }
        let other = sites.filter { attention($0) == .none }.sorted(by: byName)
        return [
            Group(id: "attention", title: "Needs attention", sites: needs),
            Group(id: "other", title: "Other sites", sites: other),
        ].filter { !$0.sites.isEmpty }
    }
}
