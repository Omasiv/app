import OmasivKit
import OmasivSync
import SwiftUI

/// What the Standard.site sheet edits (ADR 0206): the publication's name and description, the site's address, and how
/// each collection publishes.
struct StandardSiteForm: Equatable {
    /// One collection's choice, editable.
    struct Collection: Equatable {
        var name: String
        /// all or explicit.
        var publish: String
        var url: String
    }

    var name = ""
    var description = ""
    var url = ""
    var collections: [Collection] = []

    /// The form as the site has it: its settings when on, else the suggestion, with the name and description read
    /// from the publication record.
    init(_ status: StandardSiteStatus) {
        let s = status.on ? status.settings : status.suggestion
        name = status.name
        description = status.description
        url = s.url
        collections = s.collections.map { Collection(name: $0.name, publish: $0.publish, url: $0.url) }
    }

    init() {}

    var input: SiteClient.StandardSiteInput {
        SiteClient.StandardSiteInput(
            name: name.trimmingCharacters(in: .whitespaces), description: description,
            url: url.trimmingCharacters(in: .whitespaces),
            collections: collections.map {
                StandardSiteCollection(
                    name: $0.name, publish: $0.publish, url: $0.url.trimmingCharacters(in: .whitespaces))
            })
    }

    /// Why it can't be saved yet; nil when it can.
    var missing: String? {
        let name = name.trimmingCharacters(in: .whitespaces)
        if name.isEmpty { return "Give the publication a name." }
        if name.count > 300 { return "The name can be at most 300 characters." }
        if description.count > 3000 { return "The description can be at most 3000 characters." }
        let url = url.trimmingCharacters(in: .whitespaces)
        if !url.hasPrefix("https://") { return "Enter the site's address, starting with https://." }
        if let c = collections.first(where: { !$0.url.hasPrefix("/") }) {
            return "Enter the page address for \(c.name), starting with /."
        }
        return nil
    }
}

/// The Open web page's Standard.site section (ADR 0206): whether the site publishes there, opening its sheet, and
/// once on, whether the deployed site serves the publication's file.
struct StandardSiteSection: View {
    let model: AppModel
    let site: Site

    @State private var status: StandardSiteStatus?
    @State private var problem: String?
    @State private var editing = false
    @State private var live: StandardSiteLive?
    @State private var checking = false

    private var account: SyncedServiceAccount? {
        model.services.first { $0.service == Service.bluesky.rawValue && !$0.removed }
    }

    var body: some View {
        Section {
            if let status {
                row(status)
                if status.on { liveRow }
            } else if problem == nil {
                HStack(spacing: 10) {
                    ProgressView().controlSize(.small)
                    Text("Reading Standard.site…").foregroundStyle(.secondary)
                }
            }
            if let problem { Text(problem).foregroundStyle(Palette.red) }
        } header: {
            Text("Standard.site")
        } footer: {
            Text(
                "Publishes the site to atproto, from the Bluesky account in Settings, where readers that follow Standard.site find it. Posts are recorded as they are published; a post's Posted view shows its record."
            )
        }
        .listRowBackground(Palette.sunk)
        .task(id: site) { await load() }
        .sheet(isPresented: $editing) {
            if let status {
                StandardSiteSheet(model: model, site: site, status: status, account: account) {
                    editing = false
                    Task { await load() }
                }
            }
        }
    }

    private func row(_ s: StandardSiteStatus) -> some View {
        let word = !s.problem.isEmpty ? "Fix needed" : s.on ? "On" : "Off"
        return Button {
            editing = true
        } label: {
            HStack(spacing: 12) {
                SiteBadge(name: "Standard.site", size: 28)
                VStack(alignment: .leading, spacing: 2) {
                    Text("Standard.site").foregroundStyle(Palette.text)
                    Text(subtitle(s)).font(.subheadline).foregroundStyle(Palette.muted).lineLimit(2)
                }
                Spacer()
                Text(word)
                    .font(.subheadline.weight(.medium))
                    .foregroundStyle(word == "On" ? .green : word == "Off" ? Palette.muted : Color.orange)
                Image(systemName: "chevron.right").font(.caption).foregroundStyle(Palette.muted)
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
    }

    private func subtitle(_ s: StandardSiteStatus) -> String {
        if !s.problem.isEmpty { return s.problem }
        if !s.on { return "A publication for the site, and its posts as documents." }
        if !s.sameAccount { return "Published from another account; sign in to it to change it." }
        return [s.name, s.settings.url].filter { !$0.isEmpty }.joined(separator: " · ")
    }

    private var liveRow: some View {
        HStack(spacing: 8) {
            if let live {
                Image(systemName: live.ok ? "checkmark.circle.fill" : "exclamationmark.triangle.fill")
                    .foregroundStyle(live.ok ? Color.green : Color.orange)
                Text(live.ok ? "The site serves its publication file." : live.detail)
                    .font(.footnote).foregroundStyle(Palette.muted).lineLimit(3)
            } else {
                Text("Check that the deployed site serves its publication file.")
                    .font(.footnote).foregroundStyle(Palette.muted)
            }
            Spacer()
            Button(checking ? "Checking…" : "Check") { Task { await check() } }
                .rowActionStyle()
                .controlSize(.small)
                .disabled(checking)
        }
    }

    private func load() async {
        do {
            status = try await model.accountQueue.using(account?.id) {
                let secret: GitCredential? = if let account { await model.serviceSecret(account) } else { nil }
                let got = try await model.client.standardSiteStatus(
                    site, session: (secret?.username ?? "", secret?.token ?? ""))
                // Reading the publication can renew the session, which works only once.
                if let account, let secret {
                    await model.keepSession(account, used: secret, metadata: got.metadata, credentials: got.credentials)
                }
                return got
            }
            problem = nil
        } catch {
            problem = AppModel.describe(error)
        }
    }

    private func check() async {
        checking = true
        defer { checking = false }
        do {
            live = try await model.client.checkStandardSiteLive(site)
        } catch {
            live = StandardSiteLive(url: "", ok: false, detail: AppModel.describe(error))
        }
    }
}

/// Standard.site's settings (ADR 0206). Done turns it on, or saves the changes, at once.
private struct StandardSiteSheet: View {
    let model: AppModel
    let site: Site
    let status: StandardSiteStatus
    let account: SyncedServiceAccount?
    let onDone: () -> Void

    @State private var form: StandardSiteForm
    private let original: StandardSiteForm
    @State private var busy = false
    @State private var problem: String?
    @State private var confirmingOff = false

    init(
        model: AppModel, site: Site, status: StandardSiteStatus, account: SyncedServiceAccount?,
        onDone: @escaping () -> Void
    ) {
        self.model = model
        self.site = site
        self.status = status
        self.account = account
        self.onDone = onDone
        let form = StandardSiteForm(status)
        _form = State(initialValue: form)
        original = form
    }

    private var author: (name: String, email: String) { SitePostView.author(of: site, in: model) }
    /// Changing or turning it off needs the account the publication belongs to.
    private var canChange: Bool { account != nil && (!status.on || status.sameAccount) }

    var body: some View {
        Form {
            Section {
                if let account {
                    LabeledContent("Account", value: account.label)
                } else {
                    Text("Sign in to Bluesky under Settings › Services first: Standard.site publishes from that account.")
                        .foregroundStyle(.orange)
                }
                if status.on, !status.sameAccount, account != nil {
                    Text("This publication belongs to another account. Sign in to it under Settings to change it.")
                        .foregroundStyle(.orange)
                }
            }
            .listRowBackground(Palette.sunk)
            Section {
                TextField("Name", text: $form.name, prompt: Text("Required"))
                TextField("Description", text: $form.description, axis: .vertical).lineLimit(1...4)
                CodeField("Site address", text: $form.url, prompt: "https://example.com").plainEntry(url: true)
            } header: {
                Text("Publication")
            }
            .listRowBackground(Palette.sunk)
            Section {
                ForEach($form.collections, id: \.name) { $c in
                    Picker(c.name, selection: $c.publish) {
                        Text("Every published post").tag("all")
                        Text("Only posts I choose").tag("explicit")
                    }
                    CodeField("Page address", text: $c.url, prompt: "/\(c.name)/{slug}/")
                }
            } header: {
                Text("Collections")
            } footer: {
                Text("Each post is a document at its page address on the site.")
            }
            .listRowBackground(Palette.sunk)
            if status.on {
                Section {
                    Button("Turn Off Standard.site", role: .destructive) { confirmingOff = true }
                        .disabled(busy || !canChange)
                }
                .listRowBackground(Palette.sunk)
            }
            if let note = problem ?? (form != original ? form.missing : nil) {
                Section { Text(note).foregroundStyle(problem != nil ? Palette.red : .orange) }
                    .listRowBackground(Palette.sunk)
            }
        }
        .settingsForm()
        #if os(macOS)
            .frame(height: 560)
        #endif
        .formSheet(
            title: "Standard.site",
            state: FormSheetState(hasInput: form != original),
            onClose: onDone,
            action: FormSheetAction(
                title: status.on ? "Save" : "Turn On",
                isEnabled: canChange && form.missing == nil && (status.on ? form != original : true),
                isRunning: busy
            ) { Task { await save() } })
        .alert("Stop publishing to Standard.site?", isPresented: $confirmingOff) {
            Button("Turn Off", role: .destructive) { Task { await turnOff() } }
            Button("Keep It", role: .cancel) {}
        } message: {
            Text("The publication record is deleted; documents already published stay.")
        }
    }

    private func save() async {
        await run { session in
            try await model.client.saveStandardSite(site, session: session, input: form.input, author: author)
        }
    }

    private func turnOff() async {
        await run { session in
            try await model.client.disableStandardSite(site, session: session, author: author)
        }
    }

    /// Runs a call with the Bluesky sign-in, keeps the tokens it hands back, and closes the sheet when it worked.
    private func run(
        _ call: ((metadata: String, credentials: String)) async throws -> PostOutcome<StandardSiteSaved>
    ) async {
        guard let account else { return }
        busy = true
        problem = nil
        defer { busy = false }
        do {
            try await model.accountQueue.using(account.id) {
                guard let secret = await model.serviceSecret(account) else {
                    throw OmasivError(
                        code: "signedOut",
                        message: "This device has no sign-in for that account. Sign in again under Settings.")
                }
                let out = try await call((secret.username, secret.token))
                if let v = out.value {
                    await model.keepBlueskySession(account, metadata: v.metadata, credentials: v.credentials)
                }
                if let error = out.error { throw error }
            }
            onDone()
        } catch {
            problem = AppModel.describe(error)
        }
    }
}
