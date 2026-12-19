import Foundation
import OmasivKit
import OmasivSync

/// The deploy tokens as the settings show them: one section per host, and what each token is used for (ADR 0126).
struct DeployTokens: Equatable {
    struct Section: Identifiable, Equatable {
        let host: DeployHost
        let rows: [Row]

        var id: DeployHost { host }
    }

    struct Row: Identifiable, Equatable {
        let token: SyncedDeployToken
        let uses: String
        /// The names of the accounts the token reads. "" until the host has been asked.
        let accounts: String
        /// The token came from another device, and this one does not have it.
        let needsToken: Bool
        /// What the confirmation says before removing the token.
        let removeMessage: String

        var id: UUID { token.id }
    }

    let sections: [Section]

    /// - Parameters:
    ///   - present: the tokens this device has.
    ///   - shared: the tokens whose removal reaches the user's other devices.
    init(tokens: [SyncedDeployToken], sites: [Site], present: Set<UUID>, shared: Set<UUID>) {
        sections = DeployHost.allCases.map { host in
            Section(
                host: host,
                rows: tokens.filter { $0.host == host.rawValue }.map { token in
                    let mine = sites.filter { $0.deployTokenID == token.id }.map(\.name)
                    return Row(
                        token: token,
                        uses: mine.isEmpty ? "Not used by any site yet" : "Used by \(mine.joined(separator: ", "))",
                        accounts: token.accounts.map(\.name).joined(separator: ", "),
                        needsToken: !present.contains(token.id),
                        removeMessage: Self.removeMessage(sites: mine, shared: shared.contains(token.id)))
                })
        }
    }

    private static func removeMessage(sites: [String], shared: Bool) -> String {
        let after = shared ? " Your other devices lose it too." : ""
        switch sites.count {
        case 0: return "No site uses this token.\(after)"
        case 1:
            return
                "\(sites[0]) uses this token. It stops showing its deploy status until you choose another.\(after)"
        default:
            return
                "\(SiteNames.joined(sites)) use this token. They stop showing their deploy status until you choose another.\(after)"
        }
    }
}

/// The projects a site can deploy to, and which one is selected (ADR 0126).
struct DeployProjectChoice: Equatable {
    struct Option: Identifiable, Equatable {
        let id: String
        let title: String
    }

    let options: [Option]
    /// Nil when the user has to choose.
    let selected: String?
    private let names: [String: String]

    /// - Parameters:
    ///   - saved: the project the site has now, or "".
    ///   - projects: what the host listed. Nil until it has answered, or when it could not.
    ///   - isSavedToken: false when the list is for another token than the site's. Its project then counts only if this
    ///     token reads it too.
    init(
        host: DeployHost, saved: String, savedName: String, projects: [DeployProject]?, isSavedToken: Bool = true
    ) {
        let listed = projects ?? []
        let showsAccount = Set(listed.map(\.account)).count > 1
        var options = listed.map { project in
            let account = showsAccount && !project.account.isEmpty ? "\(project.account) / " : ""
            return Option(
                id: project.id, title: "\(account)\(project.name)\(project.kind == "worker" ? " (Worker)" : "")")
        }
        var names = Dictionary(listed.map { ($0.id, $0.name) }, uniquingKeysWith: { first, _ in first })
        if saved.isEmpty {
            selected = nil
        } else if host.needsProjectAgain(saved) {
            // Saved as a plain name, from when the project was typed.
            let matches = listed.filter { $0.name == saved }
            selected = matches.count == 1 ? matches[0].id : nil
        } else {
            selected = isSavedToken || names[saved] != nil ? saved : nil
            if isSavedToken, names[saved] == nil {
                options.insert(Option(id: saved, title: savedName.isEmpty ? saved : savedName), at: 0)
                names[saved] = savedName
            }
        }
        self.options = options
        self.names = names
    }

    /// Whether the form shows what the site already has. A site whose old project still has to be chosen again counts as
    /// unchanged until the user picks one.
    func isSaved(on site: Site, host: DeployHost, token: UUID?, picked: String?) -> Bool {
        guard host.rawValue == site.deployHost, token == site.deployTokenID else { return false }
        guard let project = picked ?? selected else { return true }
        let name = name(of: project)
        return project == site.deployProject && (name.isEmpty || name == site.deployProjectName)
    }

    /// The name to save with a project.
    func name(of id: String) -> String { names[id] ?? "" }
}

/// Site names in a sentence.
enum SiteNames {
    /// "A", "A and B", "A, B and C", "A, B and 2 more".
    static func joined(_ sites: [String]) -> String {
        guard sites.count > 1 else { return sites.first ?? "" }
        return sites.count <= 3
            ? "\(sites.dropLast().joined(separator: ", ")) and \(sites[sites.count - 1])"
            : "\(sites[0]), \(sites[1]) and \(sites.count - 2) more"
    }
}
