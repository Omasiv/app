import Foundation
import OmasivKit
import Observation
import SwiftUI

/// The search over all sites (ADR 0233): the sites by name, and their posts by title, text and tags. It reads what is on
/// this device.
@MainActor
@Observable
final class SitesSearch {
    var words = ""
    /// The search field has the keyboard.
    var isPresented = false
    /// What was found, and the words it is for.
    private(set) var page: SitesSearchPage?
    private(set) var found = ""
    private(set) var problem: String?

    static let limit = 50

    var isOn: Bool { !words.trimmed.isEmpty }
    /// The posts shown are not yet the ones for the words typed.
    var isRunning: Bool { isOn && found != words.trimmed }

    /// Nothing was found. What the search left out is still said, at the top of the list.
    func isEmpty(over sites: [Site]) -> Bool {
        !isRunning && problem == nil && page?.hits.isEmpty == true && Self.matching(sites, words).isEmpty
    }

    /// The sites with the words in their name or address.
    static func matching(_ sites: [Site], _ words: String) -> [Site] {
        sites.filter { site in
            [site.name, site.host, site.liveURL ?? ""].contains { $0.localizedStandardContains(words.trimmed) }
        }
    }

    /// A short pause first, so that typing does not search at every letter.
    func run(over sites: [Site], client: SiteClient) async {
        await run {
            try await client.search(sites.filter { client.hasClone($0) }, text: $0, limit: Self.limit)
        }
    }

    func run(pause: Duration = .milliseconds(250), _ find: (String) async throws -> SitesSearchPage) async {
        let text = words.trimmed
        guard !text.isEmpty else {
            page = nil
            found = ""
            problem = nil
            return
        }
        try? await Task.sleep(for: pause)
        guard !Task.isCancelled else { return }
        do {
            let new = try await find(text)
            // The words may have changed while it searched.
            guard !Task.isCancelled, text == words.trimmed else { return }
            page = new
            problem = nil
        } catch {
            guard !Task.isCancelled, text == words.trimmed else { return }
            page = nil
            problem = AppModel.describe(error)
        }
        found = text
    }

    /// What the search left out. `missing` are the sites that are not on this device at all.
    static func notes(_ page: SitesSearchPage?, sites: [Site], missing: [Site], saysMore: Bool = true) -> [String] {
        guard let page else { return [] }
        var notes: [String] = []
        if page.more, saysMore { notes.append("These are the best \(page.hits.count). Type more to narrow them.") }
        if !missing.isEmpty { notes.append("Not on this device, so not searched: \(names(missing)).") }
        func gaps(_ reason: String) -> [Site] {
            page.gaps.filter { $0.reason == reason }.compactMap { gap in
                sites.first { $0.id.uuidString == gap.siteID }
            }
        }
        for (reason, start) in [
            ("notLocal", "Some posts are not on this device, so there may be more in"),
            ("unread", "Some posts couldn't be read in"),
            ("limit", "Only the last 5,000 posts of each collection were searched in"),
            ("failed", "Couldn't search"),
        ] {
            let found = gaps(reason)
            if !found.isEmpty { notes.append("\(start) \(names(found)).") }
        }
        return notes
    }

    private static func names(_ sites: [Site]) -> String {
        sites.map(\.name).formatted(.list(type: .and).locale(Locale(identifier: "en_US")))
    }

    /// Where a post is, and the tags that match: "Travel · Posts · #packing".
    static func place(_ hit: SiteSearchHit, sites: [Site]) -> String {
        let site = sites.first { $0.id.uuidString == hit.siteID }?.name
        return ([site, hit.collection].compactMap { $0 } + hit.hit.tags.map { "#" + $0 }).joined(separator: " · ")
    }
}

/// What the search found, as sections of the page's list: sites first, then posts, best first.
struct SitesSearchResults: View {
    let search: SitesSearch
    let model: AppModel
    let isOnPanel: Bool
    /// The Mac's and the iPad's grouped page.
    let isGrouped: Bool
    let onOpenSite: (UUID) -> Void
    let onOpen: (PostToOpen) -> Void

    var body: some View {
        let sites = SitesSearch.matching(model.sites, search.words)
        if !sites.isEmpty {
            Section("Sites") {
                ForEach(sites) { site in
                    Button {
                        onOpenSite(site.id)
                    } label: {
                        SiteRow(site: site, health: model.health[site.id], deploy: model.deploy[site.id], compact: true)
                    }
                    .buttonStyle(.plain)
                    .modifier(place)
                }
            }
        }
        if let problem = search.problem {
            Section { StatusNote(text: problem, isProblem: true) }.modifier(place)
        }
        if let hits = search.page?.hits, !hits.isEmpty {
            Section("Posts") {
                ForEach(hits, id: \.key) { hit in
                    Button {
                        if let site = UUID(uuidString: hit.siteID) {
                            onOpen(PostToOpen(siteID: site, collection: hit.hit.ref.collection, path: hit.hit.ref.path))
                        }
                    } label: {
                        row(hit)
                    }
                    .buttonStyle(.plain)
                    .modifier(place)
                }
            }
        } else if search.isRunning {
            Section { ProgressView().frame(maxWidth: .infinity) }.modifier(place)
        }
        let notes = SitesSearch.notes(
            search.page, sites: model.sites, missing: model.sites.filter { !model.client.hasClone($0) })
        if !notes.isEmpty {
            Section {
                ForEach(notes, id: \.self) { Text($0).font(.footnote).foregroundStyle(Palette.muted) }
            }
            .modifier(place)
        }
    }

    private var place: SearchRowPlace { SearchRowPlace(isOnPanel: isOnPanel, isGrouped: isGrouped) }

    private func row(_ hit: SiteSearchHit) -> some View {
        VStack(alignment: .leading, spacing: 3) {
            HStack(alignment: .firstTextBaseline, spacing: 8) {
                Text(hit.hit.title).fontWeight(.semibold).foregroundStyle(Palette.text).lineLimit(2)
                EntryBadge(badge: hit.hit.draft ? .draft : nil)
                Spacer(minLength: 0)
            }
            Text(SitesSearch.place(hit, sites: model.sites))
                .font(.footnote).foregroundStyle(Palette.muted).lineLimit(1)
            if !hit.hit.snippet.isEmpty {
                Text(hit.hit.snippet).font(.footnote).foregroundStyle(Palette.muted).lineLimit(2)
            }
        }
        .padding(.vertical, 2)
        .frame(maxWidth: .infinity, alignment: .leading)
        .contentShape(Rectangle())
        .accessibilityElement(children: .combine)
        .accessibilityHint("Opens the post on its site")
    }
}

/// A result's background and margins, as the page's own rows have them.
private struct SearchRowPlace: ViewModifier {
    let isOnPanel: Bool
    let isGrouped: Bool

    func body(content: Content) -> some View {
        if isOnPanel {
            content
                .listRowInsets(EdgeInsets(top: 6, leading: 18, bottom: 6, trailing: 18))
                .panelRowBackground(Color.clear)
        } else {
            content.listRowBackground(isGrouped ? Palette.sunk : Palette.page)
        }
    }
}

extension SiteSearchHit {
    fileprivate var key: String { siteID + "/" + hit.ref.path }
}
