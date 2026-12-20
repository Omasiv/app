import OmasivKit
import OmasivSync
import SwiftUI

/// The repositories the user can pick from, and the one they picked or typed. "Add site" and the Library and Reader
/// repositories share it.
@MainActor
@Observable
final class RepositoryChooser {
    static let typedAddress = "typed"

    private let model: AppModel
    /// The account the repositories are listed for, once the user or the caller has chosen one.
    var account: UUID?
    /// The account `repos` was read for.
    private var listedAccount: UUID?
    private(set) var repos: RepoList?
    private(set) var isLoading = false
    private(set) var problem: String?
    /// The address of the picked repository, `typedAddress`, or "" before a choice.
    var choice = ""
    /// The text of the address field.
    var address = ""

    init(model: AppModel, account: UUID? = nil) {
        self.model = model
        self.account = account
    }

    var accounts: [SyncedAccount] { model.accounts }

    var listAccount: SyncedAccount? {
        model.accounts.first { $0.id == account } ?? GitAccounts.defaultAccount(model.accounts, sites: model.sites)
    }

    var chosenURL: String { choice == Self.typedAddress ? address.trimmed : choice }

    /// Typing an address is chosen for the user when there is no list, so it is not input by itself.
    var hasInput: Bool { !(choice.isEmpty || choice == Self.typedAddress) || !address.isEmpty }

    /// Reads the account's repositories. Another account starts the choice again, and an answer that arrives after the
    /// account was changed is dropped.
    func load(onRestart: () -> Void = {}) async {
        guard let listAccount else {
            choice = Self.typedAddress
            return
        }
        guard listedAccount != listAccount.id else { return }
        if listedAccount != nil {
            (choice, address) = ("", "")
            onRestart()
        }
        listedAccount = listAccount.id
        repos = nil
        problem = nil
        isLoading = true
        do {
            let found = try await model.repositories(for: listAccount)
            guard !Task.isCancelled else { return abandon(listAccount) }
            repos = found
        } catch {
            guard !Task.isCancelled else { return abandon(listAccount) }
            if (error as? OmasivError)?.code != "unsupported" { problem = AppModel.describe(error) }
            choice = Self.typedAddress
        }
        isLoading = false
    }

    /// Forgets a read that was cancelled, so that the page reads the list again if it comes back.
    private func abandon(_ account: SyncedAccount) {
        if listedAccount == account.id { listedAccount = nil }
    }
}

/// The sections of a form that pick a repository: the account when there are several, then a menu or a typed address.
struct RepositorySections: View {
    @Bindable var chooser: RepositoryChooser
    var onPick: (String) -> Void = { _ in }

    var body: some View {
        if chooser.accounts.count > 1 {
            Section { RepositoryAccountPicker(chooser: chooser) }
        }
        Section {
            Picker("Repository", selection: $chooser.choice) {
                Text("Choose a repository").tag("")
                ForEach(chooser.repos?.repositories ?? [], id: \.cloneURL) { repo in
                    Text(repo.fullName).tag(repo.cloneURL)
                }
                Text("Enter an address").tag(RepositoryChooser.typedAddress)
            }
            .pickerStyle(.menu)
            .disabled(chooser.isLoading)
            .onChange(of: chooser.choice) { _, new in onPick(new) }

            if chooser.choice == RepositoryChooser.typedAddress {
                LabeledContent("Address") {
                    TextField(
                        "Address", text: $chooser.address, prompt: Text("https://…").foregroundStyle(.secondary)
                    )
                    .labelsHidden()
                    .plainEntry(url: true)
                }
            }
        } header: {
            Text("Repository")
        } footer: {
            RepositoryListNote(chooser: chooser)
        }
    }
}

/// Whose repositories to list. Shown only when there is a choice (ADR 0125).
struct RepositoryAccountPicker: View {
    let chooser: RepositoryChooser

    var body: some View {
        Picker("Account", selection: Binding(get: { chooser.listAccount?.id }, set: { chooser.account = $0 })) {
            ForEach(chooser.accounts) { account in
                Text(account.label).tag(Optional(account.id))
            }
        }
        .pickerStyle(.menu)
    }
}

/// How the list stands: being read, failed, empty or cut short.
struct RepositoryListNote: View {
    let chooser: RepositoryChooser

    var body: some View {
        if chooser.isLoading {
            Text("Loading your repositories…")
        } else if let problem = chooser.problem {
            Text(problem).foregroundStyle(Palette.red)
        } else if let repos = chooser.repos {
            if repos.repositories.isEmpty, let url = URL(string: repos.installURL), !repos.installURL.isEmpty {
                VStack(alignment: .leading, spacing: 4) {
                    Text("No repositories yet. Install the app on the repositories you want to use.")
                    Link(destination: url) { Text("Install the app on GitHub").foregroundStyle(Palette.accent) }
                }
            } else if repos.truncated {
                Text("Showing the first \(repos.repositories.count) repositories. Enter an address for any other.")
            }
        }
    }
}
