import OmasivKit
import OmasivSync
import SwiftUI

/// A site's settings on this device: the account it signs in with, and the project it deploys to (ADR 0125, 0126).
struct SiteSettingsView: View {
    let model: AppModel
    let site: Site

    @State private var account: UUID?
    @State private var host: DeployHost?
    @State private var token: UUID?
    /// The project picked in this form. Nil leaves the choice to `DeployProjectChoice`.
    @State private var project: String?
    /// What the host listed for `token`. Nil until it answers.
    @State private var projects: [DeployProject]?
    @State private var listProblem: String?
    /// Counts "Try again", so that the list is read again for the same token.
    @State private var attempt = 0
    @State private var connecting: DeployHost?
    @State private var problem: String?
    @State private var busy = false

    private var accounts: SiteAccountChoice { SiteAccountChoice(site: site, accounts: model.accounts) }
    private var savedHost: DeployHost? { site.deployHost.flatMap(DeployHost.init(rawValue:)) }

    /// The tokens for the chosen host.
    private var tokens: [SyncedDeployToken] { model.deployTokens.filter { $0.host == host?.rawValue } }
    private var chosenToken: SyncedDeployToken? { tokens.first { $0.id == token } }

    /// The site's saved project counts only while its own host is chosen.
    private func choice(on host: DeployHost) -> DeployProjectChoice {
        DeployProjectChoice(
            host: host, saved: host == savedHost ? site.deployProject ?? "" : "",
            savedName: site.deployProjectName ?? "", projects: projects, isSavedToken: token == site.deployTokenID)
    }

    var body: some View {
        Form {
            if accounts.isShown { accountSection.listRowBackground(Palette.sunk) }
            deploySection.listRowBackground(Palette.sunk)
            Section("Publishing") {
                LabeledContent("Publish branch", value: site.branch)
                LabeledContent("Drafts folder", value: site.prefix)
            }
            .listRowBackground(Palette.sunk)

            if let problem {
                Section { Text(problem).foregroundStyle(Palette.red) }.listRowBackground(Palette.sunk)
            }
        }
        // The site's pages share the settings' look, on the page's colour (ADR 0190).
        .settingsForm()
        .pageTitle("Settings")
        .toolbar {
            ToolbarItem(placement: .primaryAction) {
                Button {
                    Task { await save() }
                } label: {
                    Text(busy ? "Saving…" : "Save").padding(.horizontal, 8)
                }
                .prominentActionStyle()
                .help("Save the site's settings")
                    .keyboardShortcut(.defaultAction)
                    .disabled(busy)
            }
        }
        .task(id: site.id) {
            account = site.accountID
            host = savedHost
            token = site.deployTokenID
            project = nil
            problem = nil
        }
        .task(id: ListRequest(token: chosenToken?.id, attempt: attempt)) { await listProjects() }
        .sheet(item: $connecting) { host in
            DeployTokenForm(model: model, host: host) { saved in
                token = saved.id
                connecting = nil
            }
        }
    }

    /// What the project list was read for.
    private struct ListRequest: Equatable {
        let token: UUID?
        let attempt: Int
    }

    private var deploySection: some View {
        Section {
            Picker("Host", selection: hostBinding) {
                Text("None").tag(DeployHost?.none)
                ForEach(DeployHost.allCases) { host in
                    Text(host.title).tag(Optional(host))
                }
            }
            .pickerStyle(.menu)
            if let host {
                if tokens.isEmpty {
                    Button("Connect \(host.title)") { connecting = host }
                        .rowActionStyle()
                } else {
                    if tokens.count > 1 || chosenToken == nil { tokenPicker }
                    if chosenToken != nil { projectRows(on: host) }
                }
            }
        } header: {
            Text("Deploy")
        } footer: {
            Text("Shows whether the last deploy on the publish branch succeeded. Tokens are in Settings, Deploy hosts.")
        }
    }

    /// Another host starts with its only token, and the site's own host with the site's token.
    private var hostBinding: Binding<DeployHost?> {
        Binding(
            get: { host },
            set: { new in
                host = new
                project = nil
                let onHost = model.deployTokens.filter { $0.host == new?.rawValue }
                token = new == savedHost ? site.deployTokenID : onHost.count == 1 ? onHost[0].id : nil
            })
    }

    private var tokenPicker: some View {
        Picker(
            "Token",
            selection: Binding(
                get: { token },
                set: {
                    token = $0
                    project = nil
                })
        ) {
            if chosenToken == nil { Text("Choose a token").tag(token) }
            ForEach(tokens) { option in
                Text(option.label).tag(Optional(option.id))
            }
        }
        .pickerStyle(.menu)
    }

    @ViewBuilder
    private func projectRows(on host: DeployHost) -> some View {
        let choice = choice(on: host)
        let selected = project ?? choice.selected
        if choice.options.isEmpty {
            LabeledContent("Project") {
                if projects != nil {
                    Text("This token reads no projects").foregroundStyle(Palette.muted)
                } else if listProblem == nil {
                    ProgressView().controlSize(.small)
                }
            }
        } else {
            Picker("Project", selection: Binding(get: { selected }, set: { project = $0 })) {
                if selected == nil { Text("Choose a project").tag(String?.none) }
                ForEach(choice.options) { option in
                    Text(option.title).tag(Optional(option.id))
                }
            }
            .pickerStyle(.menu)
        }
        if let listProblem {
            Text(listProblem).foregroundStyle(Palette.red)
            Button("Try again") { attempt += 1 }
                .rowActionStyle()
        }
    }

    /// The account the site signs in with, when there is a choice or its own is signed out (ADR 0125).
    private var accountSection: some View {
        Section {
            Picker("Account", selection: $account) {
                if account == nil || !accounts.options.contains(where: { $0.id == account }) {
                    Text("Choose an account").tag(account)
                }
                ForEach(accounts.options) { option in
                    Text(option.label).tag(Optional(option.id))
                }
            }
            .pickerStyle(.menu)
        } header: {
            Text("Account")
        } footer: {
            Text(
                accounts.signedOut
                    ? "This site's account is signed out. Choose another, or sign in to it again in Git accounts."
                    : "The account used to clone, fetch and publish this site.")
        }
    }

    /// Reads the chosen token's projects. Choosing another token cancels this, and its late answer is dropped.
    private func listProjects() async {
        projects = nil
        listProblem = nil
        guard let chosenToken else { return }
        do {
            let found = try await model.deployProjects(for: chosenToken)
            guard !Task.isCancelled else { return }
            projects = found
        } catch {
            guard !Task.isCancelled else { return }
            listProblem = AppModel.describe(error)
        }
    }

    private func save() async {
        busy = true
        problem = nil
        defer { busy = false }
        do {
            if let account, account != site.accountID { try await model.setAccount(account, for: site) }
            try await saveDeploy()
        } catch {
            problem = AppModel.describe(error)
        }
    }

    /// Saves the deploy when it changed, so that another setting can be saved while the site's token is missing.
    private func saveDeploy() async throws {
        guard let host else {
            if site.deployHost != nil {
                try await model.setDeploy(for: site, host: nil, token: nil, project: "", projectName: "")
            }
            return
        }
        let choice = choice(on: host)
        if !choice.isSaved(on: site, host: host, token: token, picked: project) {
            let selected = project ?? choice.selected ?? ""
            try await model.setDeploy(
                for: site, host: host, token: token, project: selected, projectName: choice.name(of: selected))
        }
        project = nil
    }
}
