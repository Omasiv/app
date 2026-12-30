import OmasivKit
import OmasivSync
import SwiftUI

/// A site's settings pages (ADR 0192), in the sidebar's order. Only the pages that are built are listed.
enum SiteSettingsPage: String, CaseIterable, Identifiable, Hashable {
    case general, collections, media, deploy, openWeb, feed, seo

    var id: String { rawValue }

    var title: String {
        switch self {
        case .general: "General"
        case .collections: "Collections"
        case .media: "Media"
        case .deploy: "Deploy"
        case .openWeb: "Open web"
        case .feed: "Feed"
        case .seo: "SEO"
        }
    }

    var symbol: String {
        switch self {
        case .general: "gearshape"
        case .collections: "square.stack.3d.up"
        case .media: "photo.on.rectangle"
        case .deploy: "icloud.and.arrow.up"
        case .openWeb: "globe"
        case .feed: "dot.radiowaves.up.forward"
        case .seo: "magnifyingglass"
        }
    }
}

/// Settings > General (ADR 0192): what the site is called and where it is served, where it lives, the account that
/// syncs it, and removing it from this device.
struct SiteGeneralSettings: View {
    let model: AppModel
    let site: Site
    /// Called once the site is removed, to leave its pages.
    var onRemoved: () -> Void = {}

    @State private var name = ""
    @State private var liveURL = ""
    @State private var account: UUID?
    @State private var problem: String?
    @State private var busy = false
    @State private var removing = false
    /// The drafts with saves not on the host, read when Remove is chosen. Nil while it is read, or when it could not be.
    @State private var unpushed: [String]?
    @State private var fetchingIcon = false
    /// The icons the live site offers, when there is a choice to make.
    @State private var iconChoices: IconChoices?
    /// How the last fetch went. It is in the icon's own row: on a phone the page's messages are off the screen from there.
    @State private var iconNote: String?

    private var accounts: SiteAccountChoice { SiteAccountChoice(site: site, accounts: model.accounts) }
    private var siteAccount: SyncedAccount? { model.accounts.first { $0.id == site.accountID } }

    private var isChanged: Bool {
        name.trimmingCharacters(in: .whitespacesAndNewlines) != site.name
            || liveURL.trimmingCharacters(in: .whitespacesAndNewlines) != (site.liveURL ?? "")
            || (account != nil && account != site.accountID)
    }

    var body: some View {
        Form {
            Section {
                TextField("Name", text: $name, prompt: Text("Site name"))
                TextField("Live site address", text: $liveURL, prompt: Text("https://example.com"))
                    .autocorrectionDisabled()
                    #if os(iOS)
                        .textInputAutocapitalization(.never)
                        .keyboardType(.URL)
                    #endif
                iconRow
            } header: {
                Text("Site")
            } footer: {
                Text(
                    "The name is what the app calls the site. The live address is where the deployed site is served."
                )
            }
            .listRowBackground(Palette.sunk)

            Section {
                LabeledContent("Repository") {
                    Text(site.url).textSelection(.enabled).monospaced()
                }
                LabeledContent("Publish branch") { Text(site.branch).monospaced() }
                LabeledContent("Drafts folder") { Text(site.prefix).monospaced() }
            } header: {
                Text("Repository")
            } footer: {
                Text("Where this site lives. Set when the site was added.")
            }
            .listRowBackground(Palette.sunk)

            PublicFolderSection(model: model, site: site).listRowBackground(Palette.sunk)

            accountSection.listRowBackground(Palette.sunk)

            if let problem {
                Section { Text(problem).foregroundStyle(Palette.red) }
                    .listRowBackground(Palette.sunk)
            }

            Section {
                Button("Remove This Site…", role: .destructive) {
                    Task { await askToRemove() }
                }
                    .rowActionStyle()
            } header: {
                Text("Remove this site")
            } footer: {
                Text(
                    "Removes this site's copy from this device and from your other devices that sync. The repository and everything published stay on the host; add the site again to get it back."
                )
            }
            .listRowBackground(Palette.sunk)
        }
        .settingsForm()
        .pageTitle("General")
        .leaveGuard(model, changed: isChanged)
        .toolbar {
            ToolbarItem(placement: .primaryAction) {
                Button {
                    Task { await save() }
                } label: {
                    BarActionLabel(title: "Save", symbol: "checkmark", running: busy ? "Saving…" : nil).onFill()
                }
                .prominentActionStyle()
                .help("Save the site's name, address and account")
                .keyboardShortcut(.defaultAction)
                .disabled(busy || !isChanged)
            }
        }
        .task(id: site.id) {
            name = site.name
            liveURL = site.liveURL ?? ""
            account = site.accountID
            problem = nil
            iconNote = nil
        }
        // The same words as removing from the sites list: unpublished commits and drafts go with the folder.
        .alert("Delete \(site.name)?", isPresented: $removing) {
            Button("Delete Everything", role: .destructive) {
                Task {
                    await model.removeSite(site)
                    if !model.sites.contains(where: { $0.id == site.id }) { onRemoved() }
                }
            }
            Button("Cancel", role: .cancel) {}
        } message: {
            Text(removalMessage)
        }
        .sheet(item: $iconChoices) { choices in
            IconChoiceSheet(choices: choices.items) { choice in
                keep(choice)
                iconChoices = nil
            } onCancel: {
                iconChoices = nil
            }
        }
    }

    /// The site's icon, and the button that fetches it from the live address (ADR 0193).
    private var iconRow: some View {
        RowWithActions {
            HStack(spacing: 10) {
                SiteBadge(name: site.name, size: 28, siteID: site.id)
                VStack(alignment: .leading, spacing: 2) {
                    Text("Icon")
                    // The ideal width keeps a longer message from moving the buttons under the row.
                    Text(iconNote ?? "Kept on this device")
                        .font(.subheadline)
                        .foregroundStyle(Palette.muted)
                        .frame(minWidth: 0, idealWidth: 120, maxWidth: .infinity, alignment: .leading)
                }
            }
        } actions: {
            if model.siteIcons.image(for: site.id) != nil {
                Button("Remove") {
                    model.siteIcons.remove(for: site.id)
                    iconNote = nil
                }
            }
            Button(fetchingIcon ? "Fetching…" : model.siteIcons.image(for: site.id) == nil ? "Fetch Icon" : "Refresh") {
                Task { await fetchIcon() }
            }
            .disabled(fetchingIcon || (site.liveURL ?? "").isEmpty)
            .help(
                (site.liveURL ?? "").isEmpty
                    ? "Save a live site address first" : "Fetch the icon of \(site.liveURL ?? "")")
        }
    }

    private var removalMessage: String {
        var message =
            "This deletes \(site.name)'s folder on this device and removes the site from your other devices that sync. This can't be undone."
        if let unpushed, !unpushed.isEmpty {
            let count = unpushed.count == 1 ? "1 draft has" : "\(unpushed.count) drafts have"
            message += "\n\n\(count) saves that haven't been pushed to the host and will be lost: "
                + unpushed.map(Self.draftTitle).joined(separator: ", ") + "."
        } else if unpushed == nil {
            message += "\n\nAny drafts not yet pushed to the host will be lost."
        }
        message += OutboxText.removal(model.outbox.jobs, of: site.id)
        return message
    }

    /// A draft's name is `<collection>/<slug>`: the slug reads as the post.
    nonisolated static func draftTitle(_ name: String) -> String {
        String(name.split(separator: "/").last ?? Substring(name))
    }

    /// Reads which drafts would be lost, then asks.
    private func askToRemove() async {
        unpushed = try? await model.client.unpushedDrafts(site)
        removing = true
    }

    /// Fetches the live site's icons. One that can be drawn and is small enough is kept at once; otherwise the person
    /// chooses.
    private func fetchIcon() async {
        guard let live = site.liveURL, !live.isEmpty else { return }
        fetchingIcon = true
        iconNote = nil
        defer { fetchingIcon = false }
        do {
            switch IconFetch(try await model.client.siteIcons(liveURL: live)) {
            case .none: iconNote = "The live site offers no icon the app can show"
            case .keep(let choice): keep(choice)
            case .choose(let choices): iconChoices = choices
            }
        } catch {
            iconNote = AppModel.describe(error)
        }
    }

    private func keep(_ choice: IconChoice) {
        do {
            try model.siteIcons.keep(choice.data, for: site.id)
            iconNote = "Updated from the live site"
        } catch {
            iconNote = AppModel.describe(error)
        }
    }

    /// The account the site syncs with: a choice when there is one or its own is signed out (ADR 0125), else its name.
    @ViewBuilder
    private var accountSection: some View {
        Section {
            if accounts.isShown {
                Picker("Account", selection: $account) {
                    if account == nil || !accounts.options.contains(where: { $0.id == account }) {
                        Text("Choose an account").tag(account)
                    }
                    ForEach(accounts.options) { option in
                        Text(option.label).tag(Optional(option.id))
                    }
                }
                .pickerStyle(.menu)
            } else if let siteAccount {
                LabeledContent("Account") {
                    Text(siteAccount.label.isEmpty ? siteAccount.username : siteAccount.label)
                }
            } else {
                Text("No sign-in: a public repository.").foregroundStyle(Palette.muted)
            }
        } header: {
            Text("Git account")
        } footer: {
            Text(
                accounts.signedOut
                    ? "This site's account is signed out. Choose another, or sign in to it again in Git accounts."
                    : "The account used to clone, fetch and publish this site.")
        }
    }

    private func save() async {
        busy = true
        problem = nil
        defer { busy = false }
        do {
            if let account, account != site.accountID { try await model.setAccount(account, for: site) }
            try await model.setDetails(name: name, liveURL: liveURL, for: site)
        } catch {
            problem = AppModel.describe(error)
        }
    }
}


/// An icon the live site offers that the system can draw.
struct IconChoice: Identifiable {
    let icon: SiteIcon
    let data: Data
    let image: CGImage
    var id: String { icon.url }

    init?(_ icon: SiteIcon) {
        guard let data = Data(base64Encoded: icon.data), let image = SiteIconStore.image(from: data) else { return nil }
        self.icon = icon
        self.data = data
        self.image = image
    }
}

struct IconChoices: Identifiable {
    let id = UUID()
    let items: [IconChoice]
}

/// What to do with the icons a live site offers: one that is small enough is kept at once, else the person chooses (ADR 0193).
enum IconFetch {
    case none
    case keep(IconChoice)
    case choose(IconChoices)

    init(_ offered: [SiteIcon]) {
        let found = offered.compactMap(IconChoice.init)
        if found.isEmpty {
            self = .none
        } else if found.count == 1, !found[0].icon.tooLarge {
            self = .keep(found[0])
        } else {
            self = .choose(IconChoices(items: found))
        }
    }
}

/// The icons to choose from, each with where it is and its size; one over 64 KB is marked.
private struct IconChoiceSheet: View {
    let choices: [IconChoice]
    let onChoose: (IconChoice) -> Void
    let onCancel: () -> Void

    var body: some View {
        Form {
            Section {
                ForEach(choices) { choice in
                    HStack(spacing: 12) {
                        Image(decorative: choice.image, scale: 1)
                            .resizable()
                            .interpolation(.high)
                            .aspectRatio(contentMode: .fit)
                            .frame(width: 40, height: 40)
                            .clipShape(RoundedRectangle(cornerRadius: 8))
                        VStack(alignment: .leading, spacing: 2) {
                            Text(choice.icon.url.replacing(/^https?:\/\//, with: ""))
                                .lineLimit(1)
                                .truncationMode(.middle)
                            Text(
                                "\(choice.image.width)×\(choice.image.height) · \(ByteCountFormatter.string(fromByteCount: Int64(choice.icon.size), countStyle: .file))"
                                    + (choice.icon.tooLarge ? " · Large" : "")
                            )
                            .font(.subheadline)
                            .foregroundStyle(choice.icon.tooLarge ? Color.orange : Palette.muted)
                        }
                        Spacer()
                        Button("Use") { onChoose(choice) }
                            .rowActionStyle()
                    }
                }
                .listRowBackground(Palette.sunk)
            } footer: {
                Text("A large icon is kept on this device as it is, and can make the sites list slower to open.")
            }
        }
        .settingsForm()
        #if os(macOS)
            .frame(height: 320)
        #endif
        .formSheet(title: "Choose an Icon", onClose: onCancel)
    }
}

/// The phone's site Settings tab: the pages as a list to push (ADR 0192).
struct SiteSettingsList: View {
    let model: AppModel
    let site: Site
    @Environment(\.isBesidePanel) private var isBesidePanel

    var body: some View {
        List {
            ForEach(SiteSettingsPage.allCases) { page in
                NavigationLink {
                    SiteSettingsPageView(model: model, site: site, page: page)
                } label: {
                    Label(page.title, systemImage: page.symbol)
                }
                .listRowBackground(Palette.sunk)
            }
        }
        .settingsForm()
        // Beside the sites list, the same side margin as the site's other tabs.
        .marginBesidePanel(LayoutInset.besidePanel(for: .single, isBesidePanel: isBesidePanel))
        .background(Palette.page.ignoresSafeArea())
        .pageTitle("Settings")
    }
}

/// One settings page of a site.
struct SiteSettingsPageView: View {
    let model: AppModel
    let site: Site
    let page: SiteSettingsPage
    var onRemoved: () -> Void = {}

    var body: some View {
        switch page {
        case .general: SiteGeneralSettings(model: model, site: site, onRemoved: onRemoved)
        case .collections: SiteCollectionsSettings(model: model, site: site)
        case .media: SiteMediaSettings(model: model, site: site)
        case .deploy: SiteSettingsView(model: model, site: site)
        case .openWeb: SiteOpenWebSettings(model: model, site: site)
        case .feed: SiteFeedSettings(model: model, site: site)
        case .seo: SiteSEOSettings(model: model, site: site)
        }
    }
}
