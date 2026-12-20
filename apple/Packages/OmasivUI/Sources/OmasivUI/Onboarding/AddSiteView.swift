import OmasivKit
import OmasivSync
import SwiftUI

/// Adds a site from a repository the signed-in account can reach, or from an address typed in. The live address is
/// optional (ADR 0098).
public struct AddSiteView: View {
    let model: AppModel
    var onAdded: (() -> Void)?
    /// Shown as a form sheet, whose bar has Cancel and the main action (ADR 0130). Onboarding has nothing to cancel to.
    let isSheet: Bool

    /// The account the repositories are listed for, once the user or the caller has chosen one.
    @State private var account: UUID?
    /// The account `repos` was read for.
    @State private var listedAccount: UUID?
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
    /// The sheet was closed while its site was being added. It must not close one that was opened since.
    @State private var isClosed = false
    /// Which field has the keyboard, so Done can dismiss it.
    @FocusState private var focus: Field?

    enum Field: Hashable {
        case address, name, branch, folder, liveAddress
    }

    private static let typedAddress = "typed"

    /// The layout the registry gives this screen (ADR 0105). A split puts the repositories on one side and the site fields
    /// and the action on the other; a single column keeps the repository menu.
    let shape: LayoutShape

    /// - Parameter account: the account that was just signed in. Nil uses the one most sites use.
    public init(
        model: AppModel, account: UUID? = nil, onAdded: (() -> Void)? = nil, isSheet: Bool = false,
        shape: LayoutShape = .single
    ) {
        self.model = model
        _account = State(initialValue: account)
        self.onAdded = onAdded
        self.isSheet = isSheet
        self.shape = shape
    }

    private var listAccount: SyncedAccount? {
        model.accounts.first { $0.id == account } ?? GitAccounts.defaultAccount(model.accounts, sites: model.sites)
    }

    private var chosenURL: String {
        choice == Self.typedAddress ? address.trimmingCharacters(in: .whitespacesAndNewlines) : choice
    }

    /// Typing an address is chosen for the user when there is no list, so it is not input by itself.
    private var hasInput: Bool {
        busy || !(choice.isEmpty || choice == Self.typedAddress)
            || ![address, name, liveAddress].allSatisfy(\.isEmpty)
    }

    public var body: some View {
        if isSheet {
            screen
                .background(Palette.page.ignoresSafeArea())
                // A clone cannot be stopped and may take minutes, so the sheet can be closed while it goes on.
                .formSheet(
                    title: "Add site", state: FormSheetState(hasInput: hasInput),
                    closeTitle: busy ? "Close" : "Cancel",
                    action: FormSheetAction(title: "Add", isEnabled: !chosenURL.isEmpty, isRunning: busy) {
                        Task { await add() }
                    }
                )
                .onDisappear { isClosed = true }
        } else {
            screen
        }
    }

    private var screen: some View {
        VStack(spacing: 0) {
            switch shape {
            case .split:
                split
            case .single, .centred:
                narrow
            }
        }
        .frame(maxWidth: .infinity)
        .task(id: listAccount?.id) { await loadRepos() }
    }

    /// One column: a menu for the repository, then the site fields, then the action.
    private var narrow: some View {
        VStack(spacing: 0) {
            styled(
                Form {
                    if model.accounts.count > 1 {
                        Section { accountPicker }
                    }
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
                                TextField(
                                    "Address", text: $address, prompt: Text("https://…").foregroundStyle(.secondary)
                                )
                                .focused($focus, equals: .address)
                                .labelsHidden()
                                .plainEntry(url: true)
                            }
                        }
                    } header: {
                        Text("Repository")
                    } footer: {
                        repositoryFooter
                    }
                    // Beside the repository, so that a failure is in view on a phone.
                    progressAndProblem
                    siteSection
                }
            )
            .frame(maxWidth: 560)
            .padding(.top, 8)

            if !isSheet { actions }
        }
    }

    /// The repository card and the site fields, laid out as the registry's split: the card takes the primary width.
    private var split: some View {
        AdaptiveScreen(shape: shape) {
            repositoryCard
                .padding(.leading, 32)
                .padding(.vertical, 16)
        } secondary: {
            VStack(spacing: 16) {
                styled(
                    Form {
                        siteSection
                        progressAndProblem
                    })
                actions
            }
            .padding(.trailing, 32)
            .padding(.vertical, 16)
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
    }

    /// The repositories in a contained card that scrolls within itself, with its heading above and its footer below.
    private var repositoryCard: some View {
        VStack(alignment: .leading, spacing: 8) {
            if model.accounts.count > 1 {
                LabeledContent("Account") { accountPicker.labelsHidden() }
                    .padding(.horizontal, 16)
            }
            Text("Repository")
                .font(.footnote)
                .foregroundStyle(.secondary)
                .padding(.horizontal, 16)
            ScrollView {
                VStack(spacing: 0) {
                    repositoryRows
                }
                .padding(.vertical, 4)
            }
            .background(RoundedRectangle(cornerRadius: 12, style: .continuous).fill(cardFill))
            .frame(maxHeight: .infinity)
            repositoryFooter
                .font(.footnote)
                .foregroundStyle(.secondary)
                .padding(.horizontal, 16)
        }
    }

    /// Whose repositories to list. Shown only when there is a choice (ADR 0125).
    private var accountPicker: some View {
        Picker("Account", selection: Binding(get: { listAccount?.id }, set: { account = $0 })) {
            ForEach(model.accounts) { account in
                Text(account.label).tag(Optional(account.id))
            }
        }
        .pickerStyle(.menu)
        .disabled(busy)
    }

    private var cardFill: Color {
        #if os(iOS)
            Palette.sunk
        #else
            Color.secondary.opacity(0.12)
        #endif
    }

    /// The repositories as selectable rows, the chosen one checked, then the option to type an address.
    @ViewBuilder
    private var repositoryRows: some View {
        ForEach(repos?.repositories ?? [], id: \.cloneURL) { repo in
            Button {
                choose(repo.cloneURL)
            } label: {
                HStack {
                    Text(repo.fullName)
                    Spacer()
                    if choice == repo.cloneURL {
                        Image(systemName: "checkmark")
                            .foregroundStyle(.tint)
                    }
                }
                .padding(.horizontal, 16)
                .padding(.vertical, 12)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .disabled(loadingRepos)
        }
        Button {
            choose(Self.typedAddress)
        } label: {
            HStack {
                Text("Enter an address")
                Spacer()
                if choice == Self.typedAddress {
                    Image(systemName: "checkmark")
                        .foregroundStyle(.tint)
                }
            }
            .padding(.horizontal, 16)
            .padding(.vertical, 12)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        if choice == Self.typedAddress {
            TextField("Address", text: $address, prompt: Text("https://…").foregroundStyle(.secondary))
                .focused($focus, equals: .address)
                .plainEntry(url: true)
        }
    }

    private var siteSection: some View {
        Section {
            LabeledContent("Name") {
                TextField("Name", text: $name, prompt: Text("Optional").foregroundStyle(.secondary))
                    .focused($focus, equals: .name)
                    .labelsHidden()
            }
            LabeledContent("Publish branch") {
                TextField("Branch", text: $branch, prompt: Text("main").foregroundStyle(.secondary))
                    .focused($focus, equals: .branch)
                    .labelsHidden()
            }
            LabeledContent("Drafts folder") {
                TextField("Folder", text: $folder, prompt: Text("omasiv").foregroundStyle(.secondary))
                    .focused($focus, equals: .folder)
                    .labelsHidden()
            }
            LabeledContent("Live address") {
                TextField("Live address", text: $liveAddress, prompt: Text("Optional").foregroundStyle(.secondary))
                    .focused($focus, equals: .liveAddress)
                    .labelsHidden()
                    .plainEntry(url: true)
            }
        } header: {
            Text("Site")
        } footer: {
            Text("The live address is where the site is published. Leave it empty if you don't have one yet.")
        }
    }

    @ViewBuilder
    private var progressAndProblem: some View {
        if let progress {
            Section {
                Text(progress.total > 0 ? "\(progress.phase): \(progress.done) of \(progress.total)" : progress.phase)
                    .foregroundStyle(.secondary)
            }
        }
        if let problem {
            Section { Text(problem).foregroundStyle(Palette.red) }
        }
    }

    /// The form's shared chrome: grouped, dismissed by scrolling, Done above the keyboard, and the sheet's colour behind it.
    private func styled<F: View>(_ form: F) -> some View {
        form
            .formStyle(.grouped)
            .scrollDismissesKeyboard(.interactively)
            .scrollContentBackground(.hidden)
    }

    /// Chooses a repository, or the typed address, from the list.
    private func choose(_ value: String) {
        choice = value
        pick(value)
    }

    /// On a phone the add button is full width at the bottom, within reach of the thumb. On a Mac it sits at the
    /// trailing edge of the sheet, as the other sheets do.
    @ViewBuilder
    private var actions: some View {
        #if os(iOS)
            VStack(spacing: 10) {
                Button {
                    Task { await add() }
                } label: {
                    FilledPillLabel(title: busy ? "Adding…" : "Add site", isFullWidth: true)
                }
                .keyboardShortcut(.defaultAction)
                .prominentPillStyle()
                .disabled(chosenURL.isEmpty || busy)
            }
            .controlSize(.large)
            .padding(.horizontal, 24)
            .padding(.vertical, 16)
        #else
            HStack {
                Spacer()
                Button {
                    Task { await add() }
                } label: {
                    FilledPillLabel(title: busy ? "Adding…" : "Add site")
                }
                .keyboardShortcut(.defaultAction)
                .prominentPillStyle()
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
            Text(listProblem).foregroundStyle(Palette.red)
        } else if let repos {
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

    /// Fills the name and address from the chosen repository. The name is the repository's name, which the user may change.
    private func pick(_ value: String) {
        guard value != Self.typedAddress, let repo = repos?.repositories.first(where: { $0.cloneURL == value }) else {
            return
        }
        address = repo.cloneURL
        name = String(repo.fullName.split(separator: "/").last ?? Substring(repo.fullName))
        if !repo.defaultBranch.isEmpty { branch = repo.defaultBranch }
    }

    /// Reads the account's repositories. Another account starts the choice again, and an answer that arrives after the
    /// account was changed is dropped.
    private func loadRepos() async {
        guard let listAccount else {
            choice = Self.typedAddress
            return
        }
        guard listedAccount != listAccount.id else { return }
        if listedAccount != nil {
            (choice, address, name, branch) = ("", "", "", Site.defaultBranch)
        }
        listedAccount = listAccount.id
        repos = nil
        listProblem = nil
        loadingRepos = true
        do {
            let found = try await model.repositories(for: listAccount)
            guard !Task.isCancelled else { return abandonList(of: listAccount) }
            repos = found
        } catch {
            guard !Task.isCancelled else { return abandonList(of: listAccount) }
            if (error as? OmasivError)?.code != "unsupported" { listProblem = AppModel.describe(error) }
            choice = Self.typedAddress
        }
        loadingRepos = false
    }

    /// Forgets a read that was cancelled, so that the page reads the list again if it comes back.
    private func abandonList(of account: SyncedAccount) {
        if listedAccount == account.id { listedAccount = nil }
    }

    private func add() async {
        busy = true
        problem = nil
        defer { busy = false }
        do {
            _ = try await model.addSite(
                url: chosenURL, name: name, branch: branch, prefix: folder, liveURL: liveAddress,
                account: listAccount?.id
            ) { p in
                Task { @MainActor in progress = p }
            }
            if !isClosed { onAdded?() }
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
