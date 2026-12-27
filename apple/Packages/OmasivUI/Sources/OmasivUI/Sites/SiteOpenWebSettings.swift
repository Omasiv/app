import OmasivKit
import OmasivSync
import SwiftUI

/// Settings > Open web (ADR 0197): the site's cross-post destinations, each opening its settings in a sheet.
struct SiteOpenWebSettings: View {
    let model: AppModel
    let site: Site

    @State private var statuses: [CrossPostDestination: CrossPostStatus] = [:]
    @State private var problem: String?
    @State private var loaded = false
    @State private var editing: CrossPostDestination?

    var body: some View {
        Form {
            Section {
                if loaded {
                    ForEach(CrossPostDestination.allCases) { d in row(d) }
                } else if problem == nil {
                    HStack(spacing: 10) {
                        ProgressView().controlSize(.small)
                        Text("Reading the destinations…").foregroundStyle(.secondary)
                    }
                }
            } header: {
                Text("Cross-post")
            } footer: {
                Text(
                    "Where the site's posts are announced, from the accounts in Settings. Publishing a post offers to send it; its Posted view shows where it went."
                )
            }
            .listRowBackground(Palette.sunk)
            if let problem {
                Section { Text(problem).foregroundStyle(Palette.red) }.listRowBackground(Palette.sunk)
            }
            StandardSiteSection(model: model, site: site)
        }
        .settingsForm()
        .pageTitle("Open web")
        .task(id: site) { await load() }
        .sheet(item: $editing) { d in
            CrossPostSheet(
                model: model, site: site, destination: d,
                status: statuses[d] ?? CrossPostStatus(on: false, problem: "", settings: .init(), suggestion: .init())
            ) {
                editing = nil
                Task { await load() }
            }
        }
    }

    private func accounts(_ d: CrossPostDestination) -> [SyncedServiceAccount] {
        model.services.filter { $0.service == d.service.rawValue && !$0.removed }
    }

    private func state(_ d: CrossPostDestination) -> CrossPostState {
        guard let s = statuses[d] else { return .off }
        let has = accounts(d).contains { CrossPostForm.names($0, s.settings.identity, for: d) }
        return CrossPostState(on: s.on, problem: s.problem, hasAccount: has)
    }

    private func row(_ d: CrossPostDestination) -> some View {
        let state = state(d)
        let status = statuses[d]
        return Button {
            editing = d
        } label: {
            HStack(spacing: 12) {
                SiteBadge(name: d.title, size: 28)
                VStack(alignment: .leading, spacing: 2) {
                    Text(d.title).foregroundStyle(Palette.text)
                    Text(
                        state == .fixNeeded
                            ? (status?.problem ?? "")
                            : status?.on == true
                                ? [account(d)?.label ?? status?.settings.identity ?? "", status?.settings.summary ?? ""]
                                    .filter { !$0.isEmpty }.joined(separator: " · ")
                                : d.blurb
                    )
                    .font(.subheadline)
                    .foregroundStyle(Palette.muted)
                    .lineLimit(2)
                }
                Spacer()
                Text(state.word)
                    .font(.subheadline.weight(.medium))
                    .foregroundStyle(
                        state == .on ? .green : state == .off ? Palette.muted : Color.orange)
                Image(systemName: "chevron.right").font(.caption).foregroundStyle(Palette.muted)
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
    }

    private func account(_ d: CrossPostDestination) -> SyncedServiceAccount? {
        guard let s = statuses[d] else { return nil }
        return accounts(d).first { CrossPostForm.names($0, s.settings.identity, for: d) }
    }

    private func load() async {
        do {
            statuses = try await model.crossPostStatuses(site)
            loaded = true
            problem = nil
        } catch {
            problem = AppModel.describe(error)
        }
    }
}

/// One destination's settings: the account, the site's address, and how each collection posts (ADR 0197).
private struct CrossPostSheet: View {
    let model: AppModel
    let site: Site
    let destination: CrossPostDestination
    let status: CrossPostStatus
    let onDone: () -> Void

    @State private var form = CrossPostForm()
    @State private var accountID: UUID?
    @State private var busy = false
    @State private var problem: String?
    @State private var confirmingOff = false
    @State private var isCatchingUp = false

    private var accounts: [SyncedServiceAccount] {
        model.services.filter { $0.service == destination.service.rawValue && !$0.removed }
    }
    private var account: SyncedServiceAccount? { accounts.first { $0.id == accountID } }
    private var author: (name: String, email: String) { SitePostView.author(of: site, in: model) }
    /// The saved settings are what is sent, from the account they name.
    private var canCatchUp: Bool {
        form == status.form && status.problem.isEmpty
            && accounts.contains { CrossPostForm.names($0, status.settings.identity, for: destination) }
    }

    var body: some View {
        Form {
                Section {
                    if accounts.isEmpty {
                        Text("No \(destination.title) account on this device. Sign in under Settings, then come back.")
                            .foregroundStyle(Palette.muted)
                    } else {
                        Picker("Account", selection: $accountID) {
                            if accountID == nil { Text("Choose an account").tag(UUID?.none) }
                            ForEach(accounts) { Text($0.label).tag(Optional($0.id)) }
                        }
                        .pickerStyle(.menu)
                    }
                    TextField("Site address", text: $form.url, prompt: Text("https://example.com"))
                        .plainEntry(url: true)
                } header: {
                    Text("Account")
                } footer: {
                    Text("Post links are made from the site's address and each collection's link pattern.")
                }
                .listRowBackground(Palette.sunk)

                ForEach($form.collections) { $c in
                    Section {
                        Picker("Posts", selection: $c.post) {
                            ForEach(CrossPostMode.allCases) { Text($0.title).tag($0) }
                        }
                        .pickerStyle(.menu)
                        if c.post != .off {
                            TextField("Link pattern", text: $c.url, prompt: Text("/blog/{slug}/"))
                                .plainEntry()
                            options($c)
                            if destination.hasTemplate {
                                PostTextEditor(
                                    model: model, site: site, destination: destination, collection: $c,
                                    siteURL: form.url, account: account?.label ?? "")
                            }
                        }
                    } header: {
                        Text(c.name)
                    }
                    .listRowBackground(Palette.sunk)
                }

                if status.on {
                    Section {
                        Button("Catch Up…") { isCatchingUp = true }
                            .rowActionStyle()
                            .disabled(!canCatchUp)
                    } footer: {
                        Text("Posts the published entries that are not on \(destination.title) yet, oldest first. You see them all before anything is sent.")
                    }
                    .listRowBackground(Palette.sunk)
                    Section {
                        Button("Turn Off \(destination.title)…", role: .destructive) { confirmingOff = true }
                            .rowActionStyle()
                    } footer: {
                        Text("Entries keep their links to posts already made.")
                    }
                    .listRowBackground(Palette.sunk)
                }
                if let problem {
                    Section { Text(problem).foregroundStyle(Palette.red) }.listRowBackground(Palette.sunk)
                }
            }
        .settingsForm()
        #if os(macOS)
            // The dialog sizes to its form; a long one scrolls inside this height.
            .frame(height: 600)
        #endif
        .formSheet(
            title: destination.title, state: FormSheetState(hasInput: form != status.form, isSaving: busy),
            onClose: onDone,
            action: FormSheetAction(title: "Save", isEnabled: account != nil, isRunning: busy) {
                Task { await save() }
            }
        )
        .sheet(isPresented: $isCatchingUp) { OutboxReviewSheet(model: model, site: site, dest: destination) }
        .alert("Turn off \(destination.title)?", isPresented: $confirmingOff) {
            Button("Turn Off", role: .destructive) { Task { await turnOff() } }
            Button("Cancel", role: .cancel) {}
        } message: {
            Text("The site stops posting to \(destination.title). This is a commit on the publish branch.")
        }
        .task {
            form = status.form
            if form.url.isEmpty { form.url = site.liveURL ?? "" }
            accountID =
                (accounts.first { CrossPostForm.names($0, status.settings.identity, for: destination) }
                    ?? (accounts.count == 1 ? accounts.first : nil))?.id
        }
    }

    @ViewBuilder
    private func options(_ c: Binding<CrossPostForm.Collection>) -> some View {
        switch destination {
        case .bluesky:
            Toggle("Link card", isOn: c.linkCard)
        case .fediverse:
            Picker("Visibility", selection: c.visibility) {
                Text("Public").tag("public")
                Text("Unlisted").tag("unlisted")
            }
            .pickerStyle(.menu)
        case .micropub:
            Toggle("Send the title", isOn: c.title)
            Toggle("Send the tags", isOn: c.tags)
        case .devto:
            Toggle("Publish at once", isOn: c.publish)
            Toggle("Send the tags", isOn: c.tags)
            Toggle("Send the image as the cover", isOn: c.cover)
        }
    }

    private func save() async {
        guard let account else { return }
        busy = true
        problem = nil
        defer { busy = false }
        let client = model.client
        do {
            switch destination {
            case .bluesky:
                guard let secret = await model.serviceSecret(account) else { throw signedOut }
                try await client.saveBluesky(
                    site, session: (secret.username, secret.token), url: form.url, key: form.key,
                    collections: form.bluesky, author: author)
            case .fediverse:
                guard let secret = await model.serviceSecret(account) else { throw signedOut }
                try await client.saveFediverse(
                    site, instance: account.address, accountToken: secret.token, acct: secret.username, url: form.url,
                    key: form.key, collections: form.fediverse, author: author)
            case .micropub:
                try await client.saveMicropub(
                    site, endpoint: account.address.isEmpty ? account.identity : account.address, url: form.url,
                    key: form.key, collections: form.micropub, author: author)
            case .devto:
                try await client.saveDevto(
                    site, account: account.identity, url: form.url, key: form.key, collections: form.devto,
                    author: author)
            }
            onDone()
        } catch {
            problem = AppModel.describe(error)
        }
    }

    private func turnOff() async {
        busy = true
        problem = nil
        defer { busy = false }
        let client = model.client
        do {
            switch destination {
            case .bluesky:
                let secret: GitCredential? = if let account { await model.serviceSecret(account) } else { nil }
                try await client.disableBluesky(
                    site, session: (secret?.username ?? "", secret?.token ?? ""), author: author)
            case .fediverse: try await client.disableFediverse(site, author: author)
            case .micropub: try await client.disableMicropub(site, author: author)
            case .devto: try await client.disableDevto(site, author: author)
            }
            onDone()
        } catch {
            problem = AppModel.describe(error)
        }
    }

    private var signedOut: OmasivError {
        OmasivError(code: "signedOut", message: "This device has no sign-in for that account. Sign in again under Settings.")
    }
}

/// A collection's post text: the template, the values it can use as chips to insert, and the post it makes from the
/// collection's newest published entry, with its length against the service's limit (ADR 0197).
private struct PostTextEditor: View {
    let model: AppModel
    let site: Site
    let destination: CrossPostDestination
    @Binding var collection: CrossPostForm.Collection
    let siteURL: String
    let account: String

    @State private var preview: PostTemplatePreview?
    @State private var problem: String?

    private static let values = ["title", "url", "summary", "body", "tags", "date"]

    private struct Request: Equatable {
        let template, url, pattern: String
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            Text("Post text")
            TextField("Post text", text: $collection.template, prompt: Text("{title} {url}"), axis: .vertical)
                .labelsHidden()
                .textFieldStyle(.plain)
                .lineLimit(3...8)
                .padding(10)
                .background(Palette.page, in: RoundedRectangle(cornerRadius: 8))
                .overlay(RoundedRectangle(cornerRadius: 8).strokeBorder(Palette.line))
            chips("Values", Self.values)
            if let fields = preview?.fields, !fields.isEmpty {
                chips("\(collection.name) fields", fields)
            }
            Text(hint).font(.caption).foregroundStyle(Palette.muted)
            previewCard
        }
        .padding(.vertical, 4)
        .task(id: Request(template: collection.template, url: siteURL, pattern: collection.url)) {
            // Once typing pauses.
            try? await Task.sleep(for: .milliseconds(350))
            guard !Task.isCancelled else { return }
            do {
                preview = try await model.client.postTemplatePreview(
                    site, kind: destination.rawValue, collection: collection.name, template: collection.template,
                    siteURL: siteURL, urlPattern: collection.url)
                problem = nil
            } catch {
                problem = AppModel.describe(error)
            }
        }
    }

    private var hint: String {
        let links =
            switch destination {
            case .fediverse: "Each link counts as 23 characters."
            case .micropub: "Your server sets no length limit."
            default: "A link counts in full."
            }
        return "{body} is the entry's text without markup, cut to fit. " + links
    }

    private func chips(_ label: String, _ names: [String]) -> some View {
        ScrollView(.horizontal, showsIndicators: false) {
            HStack(spacing: 6) {
                Text(label).font(.caption).foregroundStyle(Palette.muted)
                ForEach(names, id: \.self) { name in
                    // A style of its own on every target: plain buttons that share a form row all run on one tap.
                    Button("{\(name)}") { insert("{\(name)}") }
                        .pillStyle()
                        .controlSize(.small)
                        .help("Insert {\(name)}")
                }
            }
        }
    }

    /// Adds the value at the end, with a space before it when the text does not end in one.
    private func insert(_ token: String) {
        let text = collection.template
        collection.template = text.isEmpty || text.hasSuffix(" ") || text.hasSuffix("\n") ? text + token : text + " " + token
    }

    @ViewBuilder
    private var previewCard: some View {
        VStack(alignment: .leading, spacing: 6) {
            Text(
                preview.map { $0.hasEntry ? "Preview, using “\($0.entry)”" : "Example preview: no published entry in \(collection.name) yet" }
                    ?? "Preview…"
            )
            .font(.caption)
            .foregroundStyle(Palette.muted)
            VStack(alignment: .leading, spacing: 8) {
                if let problem {
                    Text(problem).foregroundStyle(Palette.red)
                } else if let preview {
                    HStack(spacing: 8) {
                        SiteBadge(name: account.isEmpty ? destination.title : account.replacing(/^@/, with: ""), size: 22)
                        Text(account.isEmpty ? destination.title : account).fontWeight(.semibold)
                        Text("now").foregroundStyle(Palette.muted)
                        if destination == .fediverse, collection.visibility == "unlisted" {
                            Text("Unlisted").font(.caption).foregroundStyle(Palette.muted)
                        }
                    }
                    .font(.subheadline)
                    Text(preview.text).textSelection(.enabled).frame(maxWidth: .infinity, alignment: .leading)
                    if destination == .bluesky, collection.linkCard {
                        VStack(alignment: .leading, spacing: 2) {
                            Text(preview.hasEntry ? preview.entry : "Your entry's title").fontWeight(.semibold)
                            Text(URL(string: siteURL)?.host ?? siteURL).font(.caption).foregroundStyle(Palette.muted)
                        }
                        .padding(10)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .overlay(RoundedRectangle(cornerRadius: 8).strokeBorder(Palette.line))
                    }
                }
            }
            .padding(12)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(Palette.page, in: RoundedRectangle(cornerRadius: 10))
            if let preview {
                Text(count(preview))
                    .font(.caption.monospacedDigit())
                    .foregroundStyle(level(preview))
            }
        }
    }

    private func count(_ p: PostTemplatePreview) -> String {
        p.limit == 0 ? "\(p.count) characters, no limit" : "\(p.count) of \(p.limit) characters"
    }

    private func level(_ p: PostTemplatePreview) -> Color {
        guard p.limit > 0 else { return Palette.muted }
        if p.count > p.limit { return Palette.red }
        return Double(p.count) > Double(p.limit) * 0.9 ? .orange : Palette.muted
    }
}
