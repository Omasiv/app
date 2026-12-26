import OmasivKit
import SwiftUI

#if os(macOS)
    import AppKit
#else
    import UIKit
#endif

/// The site files a settings page writes (feed, SEO): its draft is saved and published in one step (ADR 0195, 0196).
@MainActor
enum SiteFiles {
    /// Runs the save, then publishes the draft it wrote. A save that changed nothing publishes nothing.
    static func saveAndPublish(
        _ model: AppModel, _ site: Site, draft: String, message: String,
        save: ((name: String, email: String)) async throws -> String?
    ) async throws {
        let author = SitePostView.author(of: site, in: model)
        guard let tip = try await save(author) else { return }
        try await model.client.publish(site, draft: draft, message: message, expectTip: tip, author: author)
    }

    /// The page's draft, when one waits to be published.
    static func waiting(_ model: AppModel, _ site: Site, draft: String) async -> Draft? {
        try? await model.client.drafts(site).first { $0.name == draft }
    }

    static func copy(_ text: String) {
        #if os(macOS)
            NSPasteboard.general.clearContents()
            NSPasteboard.general.setString(text, forType: .string)
        #else
            UIPasteboard.general.string = text
        #endif
    }
}

/// How a site's feed is set (ADR 0196): a file the app writes, settings in the generator's config, or not at all.
enum FeedKind: Equatable {
    case written, config, unavailable

    init(generator: String) {
        switch generator {
        case "astro", "eleventy": self = .written
        case "hugo", "zola", "jekyll": self = .config
        default: self = .unavailable
        }
    }
}

/// A draft of this page that could not be published, with Publish and Discard, which asks first.
struct WaitingDraftRow: View {
    let what: String
    let busy: Bool
    let onPublish: () -> Void
    let onDiscard: () -> Void
    @State private var discarding = false

    var body: some View {
        RowWithActions {
            Text("A change to \(what) is waiting to be published.")
        } actions: {
            Button("Discard…", role: .destructive) { discarding = true }.disabled(busy)
            Button("Publish", action: onPublish).disabled(busy)
        }
        .alert("Discard the change to \(what)?", isPresented: $discarding) {
            Button("Discard", role: .destructive, action: onDiscard)
            Button("Cancel", role: .cancel) {}
        } message: {
            Text("It is deleted for every device. Nothing published changes.")
        }
    }
}

/// The Save button of a page whose save publishes.
struct PublishingSaveButton: ToolbarContent {
    let busy: Bool
    let disabled: Bool
    let help: String
    let action: () -> Void

    var body: some ToolbarContent {
        ToolbarItem(placement: .primaryAction) {
            Button(action: action) {
                BarActionLabel(title: "Save", symbol: "checkmark", running: busy ? "Publishing…" : nil)
            }
            .prominentActionStyle()
            .help(help)
            .keyboardShortcut(.defaultAction)
            .disabled(busy || disabled)
        }
    }
}

/// Settings > Feed (ADR 0196).
struct SiteFeedSettings: View {
    let model: AppModel
    let site: Site

    @State private var written: OmasivKit.SiteFeedStatus?
    @State private var config: ConfigFeedStatus?
    @State private var kind: FeedKind?
    @State private var settings = WrittenFeedForm()
    @State private var desired = ConfigFeedForm()
    /// The forms as they were read, to tell unsaved edits (ADR 0213).
    @State private var openedSettings = WrittenFeedForm()
    @State private var openedDesired = ConfigFeedForm()
    @State private var waiting: Draft?
    @State private var live: FeedLiveCheck?
    @State private var checking = false
    @State private var busy = false
    @State private var problem: String?

    /// The site wrote its own feed file: the app does not change it.
    private var siteOwnsFeed: Bool {
        guard let written else { return false }
        return !written.own.isEmpty || (written.feed.present && !written.feed.owned)
    }

    var body: some View {
        Form {
            switch kind {
            case .none:
                if problem == nil { loadingRow("Reading the feed…") }
            case .written?:
                writtenSections
            case .config?:
                configSections
            case .unavailable?:
                Section {
                    Text("The app can't set a feed for this kind of site.").foregroundStyle(Palette.muted)
                }
                .listRowBackground(Palette.sunk)
            }
            if let waiting {
                Section {
                    WaitingDraftRow(
                        what: "the feed", busy: busy, onPublish: { Task { await publish(waiting) } },
                        onDiscard: { Task { await discard() } })
                }
                .listRowBackground(Palette.sunk)
            }
            if let problem {
                Section { Text(problem).foregroundStyle(Palette.red) }.listRowBackground(Palette.sunk)
            }
            if kind != nil, kind != .unavailable { liveSection }
        }
        .settingsForm()
        .pageTitle("Feed")
        .leaveGuard(model, changed: settings != openedSettings || desired != openedDesired)
        .toolbar {
            if kind == .written || kind == .config {
                PublishingSaveButton(
                    busy: busy, disabled: siteOwnsFeed || waiting != nil || config?.editable == false,
                    help: "Save the feed and publish it") { Task { await save() } }
            }
        }
        .task(id: site) { await load() }
    }

    @ViewBuilder
    private var writtenSections: some View {
        if siteOwnsFeed, let written {
            // A feed the site made its own way: shown, never changed (ADR 0198).
            let file = written.own.isEmpty ? SiteClient.appFeedFile : written.own
            Section {
                Label {
                    Text("This site already has a feed, made by \(file). The app shows it but doesn't change it: edit its files to change it.")
                } icon: {
                    Image(systemName: "info.circle").foregroundStyle(Palette.accent)
                }
                LabeledContent("File") { Text(file).monospaced().textSelection(.enabled) }
                if !written.ownAddress.isEmpty {
                    LabeledContent("Address") { Text(written.ownAddress).monospaced() }
                }
                if written.own.isEmpty, !written.feed.firstLine.isEmpty {
                    LabeledContent("First line") { Text(written.feed.firstLine).monospaced().lineLimit(2) }
                }
            } header: {
                Text("The site's own feed")
            } footer: {
                Text("Other settings are in code the app can't read.")
            }
            .listRowBackground(Palette.sunk)
        } else {
            Section {
                TextField("Title", text: $settings.title, prompt: Text(site.name))
                TextField("Description", text: $settings.description, prompt: Text("What the site is about"))
                TextField("Site address", text: $settings.url, prompt: Text("https://example.com"))
                    .plainEntry(url: true)
                Picker("Collection", selection: $settings.collection) {
                    if settings.collection.isEmpty { Text("Choose a collection").tag("") }
                    ForEach(written?.collections ?? [], id: \.self) { Text($0).tag($0) }
                }
                .pickerStyle(.menu)
                Stepper(value: limitBinding, in: 1...100) {
                    LabeledContent("Items in the feed", value: "\(settings.limit)")
                }
                if written?.generator == "eleventy" {
                    Toggle("Sitemap", isOn: $settings.sitemap)
                    Toggle("robots.txt", isOn: $settings.robots)
                }
            } header: {
                Text("Feed")
            } footer: {
                Text("The newest entries of the collection, as RSS. Saving publishes the feed.")
            }
            .listRowBackground(Palette.sunk)
        }
    }

    private var limitBinding: Binding<Int> {
        Binding(get: { settings.limit }, set: { settings.limit = $0 })
    }

    @ViewBuilder
    private var configSections: some View {
        if let config {
            Section {
                Toggle("Publish a feed", isOn: $desired.feedOn)
                TextField("Title", text: $desired.title, prompt: Text(site.name))
                if config.descriptionEditable {
                    TextField("Description", text: $desired.description, prompt: Text("What the site is about"))
                }
                if config.limitEditable {
                    Stepper(value: configLimit, in: 1...100) {
                        LabeledContent("Items in the feed", value: desired.limit == 0 ? "As the generator sets" : "\(desired.limit)")
                    }
                } else if !config.limitNote.isEmpty {
                    LabeledContent("Items in the feed") { Text(config.limitNote).foregroundStyle(Palette.muted) }
                }
                if config.robotsEditable { Toggle("robots.txt", isOn: $desired.robotsOn) }
                if config.sitemapEditable { Toggle("Sitemap", isOn: $desired.sitemapOn) }
            } header: {
                Text("Feed")
            } footer: {
                VStack(alignment: .leading, spacing: 4) {
                    Text("Set in \(config.file). Saving publishes the change.")
                    if !config.editable { Text("This config is JSON, which the app reads but does not change.") }
                    if !config.note.isEmpty { Text(config.note) }
                    if !config.problem.isEmpty { Text(config.problem).foregroundStyle(Palette.red) }
                }
            }
            .disabled(!config.editable)
            .listRowBackground(Palette.sunk)
        }
    }

    private var configLimit: Binding<Int> {
        Binding(get: { max(1, desired.limit) }, set: { desired.limit = $0 })
    }

    private var liveSection: some View {
        Section {
            LabeledContent {
                Button(checking ? "Checking…" : "Check Live Feed") { Task { await checkLive() } }
                    .rowActionStyle()
                    .disabled(checking || (site.liveURL ?? "").isEmpty)
            } label: {
                if let live {
                    VStack(alignment: .leading, spacing: 2) {
                        Text(Self.liveWord(live.state)).fontWeight(.medium)
                        Text(
                            [live.title, live.items > 0 ? "\(live.items) items" : "", live.url, live.message]
                                .filter { !$0.isEmpty }.joined(separator: " · ")
                        )
                        .font(.subheadline)
                        .foregroundStyle(Palette.muted)
                    }
                } else {
                    Text((site.liveURL ?? "").isEmpty ? "Set the live site address in General first." : "Not checked yet")
                        .foregroundStyle(Palette.muted)
                }
            }
        } header: {
            Text("Live feed")
        } footer: {
            Text("Reads the feed the deployed site serves.")
        }
        .listRowBackground(Palette.sunk)
    }

    static func liveWord(_ state: String) -> String {
        switch state {
        case "ok": "The live feed is fine"
        case "warning": "The live feed differs from the settings"
        case "notFound": "No feed at the live address"
        case "notAFeed": "The address answers with something that isn't a feed"
        case "unreachable": "Couldn't reach the live site"
        default: "Nothing to check"
        }
    }

    private func loadingRow(_ text: String) -> some View {
        Section {
            HStack(spacing: 10) {
                ProgressView().controlSize(.small)
                Text(text).foregroundStyle(.secondary)
            }
        }
        .listRowBackground(Palette.sunk)
    }

    private func load() async {
        do {
            let status = try await model.client.siteFeedStatus(site)
            let found = FeedKind(generator: status.generator)
            if found == .config {
                let c = try await model.client.configFeedStatus(site)
                config = c
                desired = ConfigFeedForm(
                    title: c.title, description: c.description, feedOn: c.feedOn, robotsOn: c.robotsOn,
                    sitemapOn: c.sitemapOn, limit: c.limitEditable ? Int(c.limit) : 0)
                openedDesired = desired
            } else {
                written = status
                var s = WrittenFeedForm(status.settings)
                if s.url.isEmpty { s.url = site.liveURL ?? "" }
                if s.title.isEmpty { s.title = site.name }
                if s.limit == 0 { s.limit = 20 }
                if s.collection.isEmpty, status.collections.count == 1 { s.collection = status.collections[0] }
                if !status.feed.owned { s.robots = true; s.sitemap = true }
                settings = s
                openedSettings = s
            }
            kind = found
            waiting = await SiteFiles.waiting(model, site, draft: SiteClient.feedDraft)
            problem = nil
        } catch {
            problem = AppModel.describe(error)
        }
    }

    private func save() async {
        busy = true
        problem = nil
        defer { busy = false }
        do {
            try await SiteFiles.saveAndPublish(model, site, draft: SiteClient.feedDraft, message: "Update the feed") {
                author in
                if kind == .config {
                    return try await model.client.saveConfigFeed(site, desired.wire, author: author)
                }
                return try await model.client.saveSiteFeed(site, settings.wire, author: author)
            }
        } catch {
            problem = AppModel.describe(error)
        }
        await load()
    }

    private func publish(_ draft: Draft) async {
        busy = true
        defer { busy = false }
        do {
            try await model.client.publish(
                site, draft: draft.name, message: "Update the feed", expectTip: draft.tip,
                author: SitePostView.author(of: site, in: model))
        } catch {
            problem = AppModel.describe(error)
        }
        await load()
    }

    private func discard() async {
        busy = true
        defer { busy = false }
        do {
            try await model.client.discardDraft(site, draft: SiteClient.feedDraft)
        } catch {
            problem = AppModel.describe(error)
        }
        await load()
    }

    private func checkLive() async {
        checking = true
        defer { checking = false }
        do {
            live = try await model.client.feedLiveCheck(site)
        } catch {
            problem = AppModel.describe(error)
        }
    }
}

/// Settings > SEO (ADR 0196): sharing tags, the Astro sitemap, and the collections' SEO fields.
struct SiteSEOSettings: View {
    let model: AppModel
    let site: Site

    @State private var status: SEOStatus?
    @State private var waiting: Draft?
    @State private var busy = false
    @State private var problem: String?

    /// Whether Set Up has something to write: sharing tags the app can add, or fields it can add to collections.
    /// The site's own Astro code writes the tags, so the fields it reads are its own (ADR 0198).
    static func ownTags(_ status: SEOStatus) -> Bool { status.generator == "astro" && status.sharing.state == "on" }

    static func canSetUp(_ status: SEOStatus) -> Bool {
        (status.sharing.state == "off" && status.sharing.writable)
            || (status.editable && status.collections.contains { !$0.missing.isEmpty })
    }

    static func sharingWord(_ state: String) -> String {
        switch state {
        case "on": "On"
        case "off": "Off"
        case "reported": "To add by hand"
        default: "Not available"
        }
    }

    var body: some View {
        Form {
            if let status {
                sharingSection(status)
                if status.sitemap.supported {
                    Section {
                        LabeledContent("Sitemap", value: status.sitemap.on ? "On" : "Off")
                        if !status.sitemap.message.isEmpty {
                            Text(status.sitemap.message).foregroundStyle(Palette.muted)
                        }
                    } header: {
                        Text("Sitemap")
                    } footer: {
                        Text("The app reads the sitemap's setup and does not change it.")
                    }
                    .listRowBackground(Palette.sunk)
                }
                fieldsSection(status)
            } else if problem == nil {
                Section {
                    HStack(spacing: 10) {
                        ProgressView().controlSize(.small)
                        Text("Reading the site's SEO…").foregroundStyle(.secondary)
                    }
                }
                .listRowBackground(Palette.sunk)
            }
            if let waiting {
                Section {
                    WaitingDraftRow(
                        what: "SEO", busy: busy, onPublish: { Task { await publish(waiting) } },
                        onDiscard: { Task { await discard() } })
                }
                .listRowBackground(Palette.sunk)
            }
            if let problem {
                Section { Text(problem).foregroundStyle(Palette.red) }.listRowBackground(Palette.sunk)
            }
        }
        .settingsForm()
        .pageTitle("SEO")
        .toolbar {
            ToolbarItem(placement: .primaryAction) {
                Button {
                    Task { await setUp() }
                } label: {
                    BarActionLabel(title: "Set Up", symbol: "wand.and.stars", running: busy ? "Publishing…" : nil)
                }
                .prominentActionStyle()
                .help("Add what the app can for sharing and SEO, and publish it")
                .disabled(busy || waiting != nil || !(status.map(Self.canSetUp) ?? false))
            }
        }
        .task(id: site) { await load() }
    }

    private func sharingSection(_ status: SEOStatus) -> some View {
        Section {
            LabeledContent("Sharing tags", value: Self.sharingWord(status.sharing.state))
            if !status.sharing.file.isEmpty {
                LabeledContent("File") { Text(status.sharing.file).monospaced() }
            }
            if !status.sharing.lines.isEmpty {
                VStack(alignment: .leading, spacing: 6) {
                    Text(status.sharing.lines.joined(separator: "\n"))
                        .font(.system(.caption, design: .monospaced))
                        .textSelection(.enabled)
                        .frame(maxWidth: .infinity, alignment: .leading)
                    Button("Copy Lines") { SiteFiles.copy(status.sharing.lines.joined(separator: "\n")) }
                        .rowActionStyle()
                }
            }
            if !status.sharing.message.isEmpty {
                Text(status.sharing.message).foregroundStyle(Palette.muted)
            }
        } header: {
            Text("Search and sharing")
        } footer: {
            Text("The tags that give a shared link its title, description and picture.")
        }
        .listRowBackground(Palette.sunk)
    }

    private func fieldsSection(_ status: SEOStatus) -> some View {
        Section {
            let missing = status.collections.filter { !$0.missing.isEmpty }
            if Self.ownTags(status) {
                Text("The site's own tags choose which fields they read, so the app doesn't check or add any.")
                    .foregroundStyle(Palette.muted)
            } else if missing.isEmpty {
                Text("Every collection has the fields the tags read.").foregroundStyle(Palette.muted)
            }
            ForEach(missing, id: \.name) { c in
                LabeledContent(c.name) {
                    Text("Missing " + c.missing.joined(separator: ", ")).foregroundStyle(.orange)
                }
            }
        } header: {
            Text("SEO fields")
        } footer: {
            Text(
                Self.ownTags(status)
                    ? "Written by \(status.sharing.file)."
                    : status.editable
                    ? "Set Up adds the missing fields to the collections, and saving publishes them."
                    : "This site's collections are read from its files, so the fields can't be added here.")
        }
        .listRowBackground(Palette.sunk)
    }

    private func load() async {
        do {
            status = try await model.client.seoStatus(site)
            waiting = await SiteFiles.waiting(model, site, draft: SiteClient.seoDraft)
            problem = nil
        } catch {
            problem = AppModel.describe(error)
        }
    }

    private func setUp() async {
        busy = true
        problem = nil
        defer { busy = false }
        do {
            try await SiteFiles.saveAndPublish(model, site, draft: SiteClient.seoDraft, message: "Set up SEO") {
                author in try await model.client.setUpSEO(site, author: author)
            }
        } catch {
            problem = AppModel.describe(error)
        }
        await load()
    }

    private func publish(_ draft: Draft) async {
        busy = true
        defer { busy = false }
        do {
            try await model.client.publish(
                site, draft: draft.name, message: "Set up SEO", expectTip: draft.tip,
                author: SitePostView.author(of: site, in: model))
        } catch {
            problem = AppModel.describe(error)
        }
        await load()
    }

    private func discard() async {
        busy = true
        defer { busy = false }
        do {
            try await model.client.discardDraft(site, draft: SiteClient.seoDraft)
        } catch {
            problem = AppModel.describe(error)
        }
        await load()
    }
}

/// The feed form of an Astro or Eleventy site: the wire settings, editable.
struct WrittenFeedForm: Equatable {
    var title = "", description = "", url = "", collection = ""
    var limit = 20
    var robots = true, sitemap = true

    init() {}

    init(_ s: OmasivKit.SiteFeedSettings) {
        title = s.title
        description = s.description
        url = s.url
        collection = s.collection
        limit = Int(s.limit)
        robots = s.robots
        sitemap = s.sitemap
    }

    var wire: OmasivKit.SiteFeedSettings {
        .init(
            title: title, description: description, url: url, collection: collection, limit: Int64(limit),
            robots: robots, sitemap: sitemap)
    }
}

/// The feed form of a Hugo, Zola or Jekyll site: the config's settings, editable. A limit of 0 leaves it as it is.
struct ConfigFeedForm: Equatable {
    var title = "", description = ""
    var feedOn = false, robotsOn = false, sitemapOn = false
    var limit = 0

    var wire: ConfigFeedDesired {
        .init(
            title: title, description: description, feedOn: feedOn, robotsOn: robotsOn, sitemapOn: sitemapOn,
            limit: Int64(limit))
    }
}
