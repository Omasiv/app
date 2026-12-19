import OmasivKit
import OmasivSync
import SwiftUI

/// The git accounts: who is signed in, which sites use each one, and the name on its commits (ADR 0125). The Mac and the
/// iPad have the actions as buttons on each row. The iPhone and every Duo posture open a page for each account.
struct GitAccountsView: View {
    let model: AppModel
    @Environment(\.layoutTarget) private var layoutTarget
    @State private var status = GitAccountStatus()
    /// The page a button opens. Rows on the phone are links of their own.
    @State private var route: SettingsRoute?

    private var rows: [GitAccounts.Row] { status.rows(model) }
    private var hasRowActions: Bool { layoutTarget == .mac || layoutTarget == .iPad }

    var body: some View {
        page
            .navigationTitle("Git accounts")
            .navigationDestination(item: $route) { SettingsRouteView(model: model, route: $0) }
            .signOutConfirmation(model: model, status: status) {}
            .task(id: model.accounts) { await status.read(model) }
            .onDisappear { model.dismissAccountNote() }
    }

    @ViewBuilder
    private var page: some View {
        #if os(macOS)
            Form { sections }
                .settingsForm()
        #else
            List { sections }
                .settingsList()
                .navigationBarTitleDisplayMode(.inline)
                .toolbar {
                    if !hasRowActions {
                        ToolbarItem(placement: .primaryAction) {
                            Menu {
                                ForEach(SignInHost.allCases) { host in
                                    Button("Add \(host.label) account") { route = .signIn(host, again: nil) }
                                }
                                Button("Add host with a token") { route = .token(replacing: nil) }
                            } label: {
                                Label("Add an account", systemImage: "plus")
                            }
                        }
                    }
                }
        #endif
    }

    @ViewBuilder
    private var sections: some View {
        AccountMessages(model: model, problem: status.problem)
        Section {
            if rows.isEmpty {
                Text("No accounts yet.")
                    .foregroundStyle(Palette.muted)
                    .listRowBackground(Palette.sunk)
            }
            ForEach(rows) { row in
                Group {
                    if hasRowActions {
                        RowWithActions {
                            AccountSummary(row: row)
                        } actions: {
                            SignInActions(row: row, open: { route = $0 }, signOut: { status.leaving = row })
                        }
                    } else {
                        NavigationLink(value: SettingsRoute.account(row.id)) { AccountSummary(row: row) }
                    }
                }
                .listRowBackground(Palette.sunk)
            }
        } header: {
            Text("Git host accounts")
        } footer: {
            Text("GitHub and GitLab sign-ins, used to clone, push and read deploy status.")
        }
        if hasRowActions {
            Section {
                WrappingButtons {
                    ForEach(SignInHost.allCases) { host in
                        Button("Add \(host.label) account") { route = .signIn(host, again: nil) }
                    }
                    Button("Add host with a token") { route = .token(replacing: nil) }
                }
                .buttonStyle(.bordered)
                .listRowBackground(Palette.sunk)
            }
            if !rows.isEmpty { identities }
        }
    }

    private var identities: some View {
        Section {
            ForEach(rows) { row in
                RowWithActions {
                    IdentitySummary(row: row)
                } actions: {
                    Button("Edit") { route = .identity(row.id) }
                        .accessibilityLabel("Edit \(row.account.label)")
                }
                .listRowBackground(Palette.sunk)
            }
        } header: {
            Text("Git identities")
        } footer: {
            Text("The name and email on commits the app makes.")
        }
    }
}

/// The phone's page for one account: its state, its actions and its identity.
struct GitAccountPage: View {
    let model: AppModel
    let id: UUID
    @Environment(\.dismiss) private var dismiss
    @State private var status = GitAccountStatus()
    @State private var route: SettingsRoute?

    private var row: GitAccounts.Row? { status.rows(model).first { $0.id == id } }

    var body: some View {
        page
            .navigationDestination(item: $route) { SettingsRouteView(model: model, route: $0) }
            .signOutConfirmation(model: model, status: status) { dismiss() }
            .task(id: model.accounts) { await status.read(model, only: id) }
            .onDisappear { model.dismissAccountNote() }
    }

    @ViewBuilder
    private var page: some View {
        if let row {
            Form {
                AccountMessages(model: model, problem: status.problem)
                Section {
                    AccountSummary(row: row)
                        .listRowBackground(Palette.sunk)
                }
                Section {
                    SignInActions(row: row, open: { route = $0 }, signOut: { status.leaving = row })
                        .listRowBackground(Palette.sunk)
                }
                IdentityFields(model: model, account: row.account, uses: row.identityUses) {}
            }
            .settingsForm()
            .navigationTitle(row.account.label)
            #if os(iOS)
                .navigationBarTitleDisplayMode(.inline)
            #endif
        } else {
            // The account was signed out on another device while its page was open.
            ContentUnavailableView("This account is signed out", systemImage: "person.crop.circle.badge.xmark")
                .background(Palette.page.ignoresSafeArea())
        }
    }
}

/// The page that edits one identity on the Mac and the iPad.
struct IdentityPage: View {
    let model: AppModel
    let id: UUID
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        Form {
            if let account = model.accounts.first(where: { $0.id == id }) {
                IdentityFields(model: model, account: account, uses: nil) { dismiss() }
            } else {
                Text("This account is signed out.")
                    .foregroundStyle(Palette.muted)
                    .listRowBackground(Palette.sunk)
            }
        }
        .settingsForm()
        .navigationTitle("Edit identity")
    }
}

/// What this device and the hosts say about the accounts, and the sign-out the user has been asked to confirm.
@MainActor
@Observable
final class GitAccountStatus {
    /// The accounts with a sign-in here. Nil until that has been read, so that no account first shows as signed out.
    private var present: Set<UUID>?
    /// The accounts whose sign-out reaches the other devices. Nil until that has been read, and then every account warns.
    private var shared: Set<UUID>?
    private var checks: [UUID: AccountCheck] = [:]
    var leaving: GitAccounts.Row?
    var problem: String?

    func rows(_ model: AppModel) -> [GitAccounts.Row] {
        let every = Set(model.accounts.map(\.id))
        return GitAccounts(
            accounts: model.accounts, sites: model.sites, present: present ?? every,
            checks: checks, shared: model.iCloudSync ? every : shared ?? every
        ).rows
    }

    /// Reads which accounts have a sign-in, then asks their hosts about them at the same time. Rows show at once and the
    /// answers fill in.
    func read(_ model: AppModel, only id: UUID? = nil) async {
        let accounts = model.accounts.filter { id == nil || $0.id == id }
        var found: Set<UUID> = []
        var foundShared: Set<UUID> = []
        for account in accounts {
            if await model.hasSignIn(account) { found.insert(account.id) }
            if await model.isSignInShared(account) { foundShared.insert(account.id) }
        }
        guard !Task.isCancelled else { return }
        present = found
        shared = foundShared
        let client = model.client
        await withTaskGroup(of: (UUID, AccountCheck).self) { group in
            for account in accounts where found.contains(account.id) {
                group.addTask { (account.id, await client.check(account.id, provider: account.provider)) }
            }
            for await (id, check) in group where !Task.isCancelled { checks[id] = check }
        }
    }

    func signOut(_ row: GitAccounts.Row, model: AppModel) async -> Bool {
        problem = nil
        do {
            try await model.signOut(row.account)
            return true
        } catch {
            problem = AppModel.describe(error)
            return false
        }
    }
}

// MARK: - Parts

/// A failed sign-out, and the note about signing in as someone else.
private struct AccountMessages: View {
    let model: AppModel
    let problem: String?

    var body: some View {
        if let problem {
            Section {
                Text(problem)
                    .foregroundStyle(Palette.red)
                    .listRowBackground(Palette.sunk)
            }
        }
        if let note = model.accountNote {
            Section {
                StatusNote(text: note, onDismiss: { model.dismissAccountNote() })
                    .listRowInsets(EdgeInsets())
                    .listRowBackground(Palette.sunk)
            }
        }
    }
}

/// Who, how the sign-in stands, and where it is used.
private struct AccountSummary: View {
    let row: GitAccounts.Row

    var body: some View {
        HStack(alignment: .top, spacing: 12) {
            AccountPicture(row: row)
            VStack(alignment: .leading, spacing: 2) {
                NameAndBadge(
                    name: row.account.username, badge: row.state.title,
                    color: row.state.needsAttention ? Palette.red : Palette.muted)
                Text("\(row.account.host) · \(row.uses)")
                    .font(.subheadline)
                    .foregroundStyle(Palette.muted)
            }
        }
        .accessibilityElement(children: .combine)
    }
}

/// The identity's label, whether it is the default, the sites it covers, and the author it gives commits.
private struct IdentitySummary: View {
    let row: GitAccounts.Row

    var body: some View {
        HStack(alignment: .top, spacing: 12) {
            AccountPicture(row: row)
            VStack(alignment: .leading, spacing: 2) {
                NameAndBadge(name: row.account.label, badge: row.isDefault ? "Default" : nil, color: Palette.accent)
                Text(row.identityUses)
                    .font(.subheadline)
                    .foregroundStyle(Palette.muted)
                if let commitsAs = row.commitsAs {
                    Text(commitsAs)
                        .font(.subheadline)
                        .foregroundStyle(Palette.muted)
                }
            }
        }
        .accessibilityElement(children: .combine)
    }
}

/// A name with a short word after it, or under it when they do not fit on one line.
private struct NameAndBadge: View {
    let name: String
    let badge: String?
    let color: Color

    var body: some View {
        ViewThatFits(in: .horizontal) {
            HStack(alignment: .firstTextBaseline, spacing: 8) { parts }
            VStack(alignment: .leading, spacing: 2) { parts }
        }
    }

    @ViewBuilder
    private var parts: some View {
        Text(name)
            .fontWeight(.semibold)
            .foregroundStyle(Palette.text)
        if let badge {
            Text(badge)
                .font(.caption.weight(.semibold))
                .foregroundStyle(color)
        }
    }
}

/// The host's picture of the user, or two letters. It adds nothing to the name beside it, so VoiceOver skips it.
private struct AccountPicture: View {
    let row: GitAccounts.Row
    private static let size: CGFloat = 32

    var body: some View {
        AsyncImage(url: row.avatar) { image in
            image.resizable().scaledToFill()
        } placeholder: {
            Text(GitAccounts.initials(row.account.username))
                .font(.system(size: 12, weight: .bold))
                .foregroundStyle(Palette.text)
                .frame(width: Self.size, height: Self.size)
                .background(Palette.line)
        }
        .frame(width: Self.size, height: Self.size)
        .clipShape(Circle())
        .accessibilityHidden(true)
    }
}

/// Renew or replace the sign-in, and sign out. They are buttons side by side on a row, and rows on the phone's page.
private struct SignInActions: View {
    let row: GitAccounts.Row
    let open: (SettingsRoute) -> Void
    let signOut: () -> Void

    var body: some View {
        if let host = SignInHost(rawValue: row.account.provider) {
            Button("Sign in again") { open(.signIn(host, again: row.id)) }
                .accessibilityLabel("Sign in again, \(row.account.label)")
        } else {
            Button("Replace token") { open(.token(replacing: row.id)) }
                .accessibilityLabel("Replace token, \(row.account.label)")
        }
        Button(role: .destructive, action: signOut) {
            Text(row.signOutTitle).foregroundStyle(Palette.red)
        }
        .accessibilityLabel("\(row.signOutTitle), \(row.account.label)")
    }
}

extension GitAccounts.Row {
    /// A pasted token is removed; a sign-in is signed out of.
    fileprivate var signOutTitle: String { SignInHost(rawValue: account.provider) == nil ? "Remove" : "Sign out" }
    fileprivate var signOutQuestion: String {
        SignInHost(rawValue: account.provider) == nil ? "Remove \(account.label)?" : "Sign out of \(account.label)?"
    }
}

/// A row's text with its buttons at the end, or under the text when the row is too narrow for both.
private struct RowWithActions<Content: View, Actions: View>: View {
    @ViewBuilder let content: Content
    @ViewBuilder let actions: Actions

    var body: some View {
        ViewThatFits(in: .horizontal) {
            HStack(spacing: 8) {
                content.frame(maxWidth: .infinity, alignment: .leading)
                actions.fixedSize()
            }
            VStack(alignment: .leading, spacing: 10) {
                content.frame(maxWidth: .infinity, alignment: .leading)
                WrappingButtons { actions }
            }
        }
        .buttonStyle(.bordered)
    }
}

/// Buttons in a line, or one under the other when the line is too short for them.
private struct WrappingButtons<Content: View>: View {
    @ViewBuilder let content: Content

    var body: some View {
        ViewThatFits(in: .horizontal) {
            HStack(spacing: 8) { content.fixedSize() }
            VStack(alignment: .leading, spacing: 8) { content }
        }
    }
}

/// The fields for an account's label and the author of its commits.
private struct IdentityFields: View {
    let model: AppModel
    let account: SyncedAccount
    /// The sites the identity covers, where the page does not say it elsewhere.
    let uses: String?
    let onSaved: () -> Void

    @State private var label: String
    @State private var authorName: String
    @State private var authorEmail: String
    @State private var problem: String?
    @State private var busy = false

    init(model: AppModel, account: SyncedAccount, uses: String?, onSaved: @escaping () -> Void) {
        self.model = model
        self.account = account
        self.uses = uses
        self.onSaved = onSaved
        _label = State(initialValue: account.label)
        _authorName = State(initialValue: account.authorName)
        _authorEmail = State(initialValue: account.authorEmail)
    }

    private var isChanged: Bool {
        (label, authorName, authorEmail) != (account.label, account.authorName, account.authorEmail)
    }

    var body: some View {
        Section {
            Group {
                LabeledContent("Label") {
                    TextField("Label", text: $label, prompt: Text("Required").foregroundStyle(.secondary))
                        .labelsHidden()
                }
                LabeledContent("Commit author name") {
                    TextField(
                        "Commit author name", text: $authorName,
                        prompt: Text("Host default").foregroundStyle(.secondary)
                    )
                    .labelsHidden()
                }
                LabeledContent("Commit author email") {
                    TextField(
                        "Commit author email", text: $authorEmail,
                        prompt: Text("Host default").foregroundStyle(.secondary)
                    )
                    .labelsHidden()
                    .plainEntry()
                    #if os(iOS)
                        .keyboardType(.emailAddress)
                    #endif
                }
                if let uses { LabeledContent("Used for", value: uses) }
                if let problem { Text(problem).foregroundStyle(Palette.red) }
                Button(busy ? "Saving…" : "Save") { Task { await save() } }
                    .disabled(busy || !isChanged || label.trimmingCharacters(in: .whitespaces).isEmpty)
            }
            .listRowBackground(Palette.sunk)
        } header: {
            Text("Git identity")
        } footer: {
            Text("The name and email on commits the app makes.")
        }
    }

    private func save() async {
        busy = true
        problem = nil
        defer { busy = false }
        do {
            try await model.updateIdentity(account, label: label, authorName: authorName, authorEmail: authorEmail)
            onSaved()
        } catch {
            problem = AppModel.describe(error)
        }
    }
}

extension View {
    /// Asks before signing out, and says what happens to the sites (ADR 0125).
    @MainActor
    fileprivate func signOutConfirmation(
        model: AppModel, status: GitAccountStatus, onSignedOut: @escaping () -> Void
    ) -> some View {
        confirmationDialog(
            status.leaving?.signOutQuestion ?? "",
            isPresented: Binding(get: { status.leaving != nil }, set: { if !$0 { status.leaving = nil } }),
            titleVisibility: .visible, presenting: status.leaving
        ) { row in
            Button(row.signOutTitle, role: .destructive) {
                Task { if await status.signOut(row, model: model) { onSignedOut() } }
            }
            Button("Cancel", role: .cancel) {}
        } message: { row in
            Text(row.signOutMessage)
        }
    }
}
