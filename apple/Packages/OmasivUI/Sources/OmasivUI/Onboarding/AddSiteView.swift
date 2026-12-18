import OmasivKit
import SwiftUI

/// Adds a site from a repository the signed-in account can reach, or from an address typed in. The live address is
/// optional (ADR 0098).
public struct AddSiteView: View {
    let model: AppModel
    /// The host that was just signed in. nil uses the first signed-in account.
    let host: String?
    var onAdded: (() -> Void)?
    /// Set when shown in a sheet, so the footer offers Cancel. Nil in onboarding, where there is nothing to cancel to.
    var onCancel: (() -> Void)?

    @State private var repos: RepoList?
    @State private var choice = ""
    @State private var address = ""
    @State private var name = ""
    @State private var branch = Site.defaultBranch
    @State private var folder = Site.defaultPrefix
    @State private var liveAddress = ""
    @State private var loadingRepos = false
    @State private var listProblem: String?
    @State private var progress: SyncProgress?
    @State private var problem: String?
    @State private var busy = false

    private static let typedAddress = "typed"

    public init(model: AppModel, host: String? = nil, onAdded: (() -> Void)? = nil, onCancel: (() -> Void)? = nil) {
        self.model = model
        self.host = host
        self.onAdded = onAdded
        self.onCancel = onCancel
    }

    private var listHost: String? { host ?? model.accounts.first?.host }

    private var chosenURL: String {
        choice == Self.typedAddress ? address.trimmingCharacters(in: .whitespacesAndNewlines) : choice
    }

    public var body: some View {
        VStack(spacing: 0) {
            Form {
                Section {
                    Picker("Repository", selection: $choice) {
                        Text("Choose a repository").tag("")
                        ForEach(repos?.repositories ?? [], id: \.cloneURL) { repo in
                            Text(repo.fullName).tag(repo.cloneURL)
                        }
                        Text("Enter an address").tag(Self.typedAddress)
                    }
                    .pickerStyle(.menu)
                    .disabled(loadingRepos)
                    .onChange(of: choice) { _, new in pick(new) }

                    if choice == Self.typedAddress {
                        LabeledContent("Address") {
                            TextField("Address", text: $address, prompt: Text("https://…").foregroundStyle(.secondary))
                                .labelsHidden()
                                .plainEntry(url: true)
                        }
                    }
                } header: {
                    Text("Repository")
                } footer: {
                    repositoryFooter
                }

                Section {
                    LabeledContent("Name") {
                        TextField("Name", text: $name, prompt: Text("Optional").foregroundStyle(.secondary))
                            .labelsHidden()
                    }
                    LabeledContent("Publish branch") {
                        TextField("Branch", text: $branch, prompt: Text("main").foregroundStyle(.secondary))
                            .labelsHidden()
                    }
                    LabeledContent("Drafts folder") {
                        TextField("Folder", text: $folder, prompt: Text("omasiv").foregroundStyle(.secondary))
                            .labelsHidden()
                    }
                    LabeledContent("Live address") {
                        TextField("Live address", text: $liveAddress, prompt: Text("Optional").foregroundStyle(.secondary))
                            .labelsHidden()
                            .plainEntry(url: true)
                    }
                } header: {
                    Text("Site")
                } footer: {
                    Text("The live address is where the site is published. Leave it empty if you don't have one yet.")
                }

                if let progress {
                    Section {
                        Text(progress.total > 0 ? "\(progress.phase): \(progress.done) of \(progress.total)" : progress.phase)
                            .foregroundStyle(.secondary)
                    }
                }
                if let problem {
                    Section { Text(problem).foregroundStyle(.red) }
                }
            }
            .formStyle(.grouped)
            // Hides the form's own background, so the sheet's colour shows above and below the groups too.
            .scrollContentBackground(.hidden)
            .frame(maxWidth: 560)
            .padding(.top, 8)

            actions
        }
        .frame(maxWidth: .infinity)
        .task { await loadRepos() }
    }

    /// On a phone the add button is full width at the bottom, within reach of the thumb. On a Mac it sits at the
    /// trailing edge of the sheet, as the other sheets do.
    @ViewBuilder
    private var actions: some View {
        #if os(iOS)
        VStack(spacing: 10) {
            Button { Task { await add() } } label: {
                Text(busy ? "Adding…" : "Add site").frame(maxWidth: .infinity)
            }
            .keyboardShortcut(.defaultAction)
            .buttonStyle(.borderedProminent)
            .disabled(chosenURL.isEmpty || busy)
            if let onCancel {
                Button("Cancel", action: onCancel)
                    .keyboardShortcut(.cancelAction)
                    .buttonStyle(.borderless)
            }
        }
        .controlSize(.large)
        .padding(.horizontal, 24)
        .padding(.vertical, 16)
        #else
        HStack {
            Spacer()
            if let onCancel {
                Button("Cancel", action: onCancel)
                    .keyboardShortcut(.cancelAction)
                    .controlSize(.large)
            }
            Button(busy ? "Adding…" : "Add site") { Task { await add() } }
                .keyboardShortcut(.defaultAction)
                .buttonStyle(.borderedProminent)
                .controlSize(.large)
                .disabled(chosenURL.isEmpty || busy)
        }
        .frame(maxWidth: 560)
        .padding(.horizontal, 20)
        .padding(.top, 16)
        .padding(.bottom, 20)
        #endif
    }

    @ViewBuilder
    private var repositoryFooter: some View {
        if loadingRepos {
            Text("Loading your repositories…")
        } else if let listProblem {
            Text(listProblem).foregroundStyle(.red)
        } else if let repos {
            if repos.repositories.isEmpty, let url = URL(string: repos.installURL), !repos.installURL.isEmpty {
                VStack(alignment: .leading, spacing: 4) {
                    Text("No repositories yet. Install the app on the repositories you want to use.")
                    Link("Install the app on GitHub", destination: url)
                }
            } else if repos.truncated {
                Text("Showing the first \(repos.repositories.count) repositories. Enter an address for any other.")
            }
        }
    }

    /// Fills the name and address from the chosen repository. The name is the repository's name, which the user may change.
    private func pick(_ value: String) {
        guard value != Self.typedAddress, let repo = repos?.repositories.first(where: { $0.cloneURL == value }) else { return }
        address = repo.cloneURL
        name = String(repo.fullName.split(separator: "/").last ?? Substring(repo.fullName))
        if !repo.defaultBranch.isEmpty { branch = repo.defaultBranch }
    }

    private func loadRepos() async {
        guard let listHost else {
            choice = Self.typedAddress
            return
        }
        loadingRepos = true
        defer { loadingRepos = false }
        do {
            repos = try await model.repositories(on: listHost)
        } catch let e as OmasivError where e.code == "unsupported" {
            choice = Self.typedAddress
        } catch {
            listProblem = AppModel.describe(error)
            choice = Self.typedAddress
        }
    }

    private func add() async {
        busy = true
        problem = nil
        defer { busy = false }
        do {
            _ = try await model.addSite(url: chosenURL, name: name, branch: branch, prefix: folder, liveURL: liveAddress) { p in
                Task { @MainActor in progress = p }
            }
            onAdded?()
        } catch {
            problem = AppModel.describe(error)
        }
    }
}

#if DEBUG
#Preview("Add site") {
    NavigationStack {
        AddSiteView(model: PreviewSupport.model())
            .navigationTitle("Add site")
    }
}
#endif
