import Foundation
import Observation
import OmasivKit
import OmasivSync

/// A row of My Posts that is open, or one that the editor asks for (ADR 0255). The core gives a row its key.
struct MyPostSubject: Hashable, Identifiable {
    let key: String
    /// The entry that made the posts. "" for a post from elsewhere.
    var site = ""
    var collection = ""
    var path = ""
    /// The network whose replies are shown first. Nil shows all.
    var dest: CrossPostDestination?

    var id: String { key }

    init(_ row: MyPostsRow) {
        (key, site, collection, path) = (row.key, row.site, row.collection, row.path)
    }

    /// The row a notification leads to.
    init?(_ place: NotificationPlace) {
        guard case .myPost(let key, let site, let collection, let path) = place else { return nil }
        (self.key, self.site, self.collection, self.path) = (key, site, collection, path)
    }

    init(site: UUID, collection: String, path: String, dest: CrossPostDestination?) {
        (self.site, self.collection, self.path, self.dest) = (site.uuidString, collection, path, dest)
        key = "entry|\(site.uuidString)|\(path)"
    }
}

/// How many replies a conversation showed of a post.
struct SeenReplies: Equatable {
    let place: ConversationPlace
    let at: String
    let count: Int
}

/// What the user's Bluesky and fediverse accounts posted (ADR 0255). The pages are kept while the app runs.
@MainActor @Observable
final class MyPostsModel {
    /// Where a post was made, as the core names it.
    enum From: String, CaseIterable, Identifiable {
        case anywhere = ""
        case omasiv
        case elsewhere
        var id: Self { self }
        var title: String {
            switch self {
            case .anywhere: "All"
            case .omasiv: "Omasiv"
            case .elsewhere: "Elsewhere"
            }
        }
    }

    /// The posts are read again when the list is opened after this long.
    static let freshFor: TimeInterval = 5 * 60

    /// Nil until it has been made once.
    private(set) var list: MyPostsList?
    private(set) var isReading = false
    /// Why an account could not be read the last time.
    private(set) var problems: [UUID: OmasivError] = [:]
    /// Why the replies that were seen are not kept.
    private(set) var problem: String?
    private(set) var filter: MyPostsFilter
    /// Every post that was read, by its ID, with its account.
    private(set) var posts: [String: (account: SyncedServiceAccount, post: MyPost)] = [:]

    @ObservationIgnored private unowned let app: AppModel
    @ObservationIgnored private let saveFilter: (MyPostsFilter) -> Void
    @ObservationIgnored private var pages: [UUID: [MyPostsPage]] = [:]
    private var links: [UUID: [MyPostsLink]] = [:]
    @ObservationIgnored private var lastRead: Date?
    @ObservationIgnored private var isAskedAgain = false
    @ObservationIgnored private var making = 0

    private var keeper: any MyPostsKeeper { app.myPostsKeeper }

    init(app: AppModel, filter: MyPostsFilter, saveFilter: @escaping (MyPostsFilter) -> Void) {
        self.app = app
        self.filter = filter
        self.saveFilter = saveFilter
    }

    // MARK: Accounts and filters

    /// The accounts whose posts can be listed: Bluesky's first, each network's by name.
    var accounts: [SyncedServiceAccount] {
        [Service.bluesky, .fediverse].flatMap { service in
            app.services.filter { $0.service == service.rawValue && !$0.removed }
                .sorted { $0.label.localizedStandardCompare($1.label) == .orderedAscending }
        }
    }

    /// Those that are chosen. One that was removed is no longer among them, and none chosen is all.
    var chosen: Set<UUID> { Set(accounts.map(\.id)).intersection(filter.accounts) }
    var shownAccounts: [SyncedServiceAccount] { chosen.isEmpty ? accounts : accounts.filter { chosen.contains($0.id) } }

    /// The sites that made posts, for the filter.
    var sites: [Site] { app.sites.filter { links[$0.id]?.isEmpty == false } }

    var from: From { From(rawValue: filter.from) ?? .anywhere }
    /// The site of the filter, while it is in the app.
    var site: Site? { app.sites.first { $0.id == filter.site } }
    var isFiltered: Bool { !chosen.isEmpty || from != .anywhere || site != nil }

    /// The filter in words: "2 of 4 accounts · Omasiv · blog".
    var filterText: String {
        var parts: [String] = []
        if chosen.count == 1 {
            parts = shownAccounts.map(\.label)
        } else if !chosen.isEmpty {
            parts = ["\(chosen.count) of \(accounts.count) accounts"]
        }
        if from != .anywhere { parts.append(from.title) }
        if let site { parts.append(site.name) }
        return parts.joined(separator: " · ")
    }

    func isChosen(_ account: SyncedServiceAccount) -> Bool { chosen.contains(account.id) }

    func choose(_ account: SyncedServiceAccount, _ on: Bool) async {
        await change { $0.accounts = accounts.map(\.id).filter { $0 == account.id ? on : chosen.contains($0) } }
    }

    /// A site has none of the posts from elsewhere, so the one choice ends the other.
    func choose(_ from: From) async {
        await change {
            $0.from = from.rawValue
            if from == .elsewhere { $0.site = nil }
        }
    }

    func choose(site: UUID?) async {
        await change {
            $0.site = site
            if site != nil, from == .elsewhere { $0.from = "" }
        }
    }

    func clearFilter() async { await change { $0 = MyPostsFilter() } }

    private func change(_ edit: (inout MyPostsFilter) -> Void) async {
        var new = filter
        edit(&new)
        guard new != filter else { return }
        filter = new
        saveFilter(new)
        await arrange()
        // An account that was left out until now has not been asked.
        if shownAccounts.contains(where: { pages[$0.id] == nil }) { await read() }
    }

    // MARK: Reading

    func open(now: Date = Date()) async {
        if let lastRead, now.timeIntervalSince(lastRead) < Self.freshFor,
            !shownAccounts.contains(where: { pages[$0.id] == nil && problems[$0.id] == nil })
        {
            // A site or an account can have changed meanwhile.
            return await arrange()
        }
        await read()
    }

    /// Reads the newest posts of the chosen accounts, and which entries made them. Asked for while it runs, it runs once more.
    func read() async {
        guard !isReading else {
            isAskedAgain = true
            return
        }
        isReading = true
        defer { isReading = false }
        repeat {
            isAskedAgain = false
            await withTaskGroup(of: Void.self) { group in
                for account in shownAccounts { group.addTask { await self.readPage(of: account, isFirst: true) } }
                for site in app.sites { group.addTask { await self.readLinks(of: site) } }
            }
            lastRead = Date()
            await arrange()
            if app.notifications.isInFront, app.notifications.isOn(.replies) { await tellHere() }
        } while isAskedAgain
    }

    /// Reads one more page of each chosen account that has older posts.
    func readOlder() async {
        guard !isReading else { return }
        isReading = true
        await withTaskGroup(of: Void.self) { group in
            for account in shownAccounts where pages[account.id]?.last?.next.isEmpty == false {
                group.addTask { await self.readPage(of: account, isFirst: false) }
            }
        }
        await arrange()
        isReading = false
        if isAskedAgain { await read() }
    }

    private func readPage(of account: SyncedServiceAccount, isFirst: Bool) async {
        let from = isFirst ? "" : pages[account.id]?.last?.next ?? ""
        do {
            let page = try await page(of: account, from: from)
            if isFirst { pages[account.id] = [page] } else { pages[account.id, default: []].append(page) }
            problems[account.id] = nil
        } catch {
            problems[account.id] =
                error as? OmasivError ?? OmasivError(code: "unknown", message: AppModel.describe(error))
        }
    }

    private func page(of account: SyncedServiceAccount, from: String = "") async throws -> MyPostsPage {
        try await keeper.myPosts(
            account.service, account: account.identity, server: account.address, token: await token(of: account),
            from: from)
    }

    /// Bluesky's posts are public, and its session renews only once, so it is not used.
    private func token(of account: SyncedServiceAccount) async -> String {
        account.service == Service.fediverse.rawValue ? await app.serviceSecret(account)?.token ?? "" : ""
    }

    /// The last ones stay when a site can't be read.
    private func readLinks(of site: Site) async {
        if let found = try? await keeper.myPostsLinks(site) { links[site.id] = found }
    }

    /// Makes the rows of what was read. Only the last call's are shown.
    private func arrange() async {
        making += 1
        let mine = making
        let accounts = accounts
        let shown = accounts.map { ($0, pages[$0.id] ?? []) }
        let query = MyPostsQuery(
            pages: shown.flatMap(\.1),
            sites: app.sites.map { MyPostsSite(site: $0.id.uuidString, links: links[$0.id] ?? []) },
            accounts: chosen.isEmpty
                ? [] : shownAccounts.map { MyPostsAccount(network: $0.service, account: $0.identity) },
            from: from.rawValue, site: site?.id.uuidString ?? "")
        let out = await keeper.myPostsList(query)
        guard mine == making else { return }
        posts = Dictionary(
            shown.flatMap { account, pages in pages.flatMap(\.posts).map { ($0.item.id, (account, $0)) } },
            uniquingKeysWith: { first, _ in first })
        if let new = out.value { list = new }
        problem = out.error.map { "New replies can't be marked: \(AppModel.describe($0))" }
    }

    // MARK: Looking for replies

    /// Finds the replies the user was not told of, on every account whatever the filter is, and keeps that they are told of
    /// (ADR 0259). Git is not asked.
    func look() async throws -> [NewReplies] {
        let accounts = accounts
        var read: [UUID: MyPostsPage] = [:]
        await withTaskGroup(of: (UUID, MyPostsPage?).self) { group in
            for account in accounts { group.addTask { (account.id, try? await self.page(of: account)) } }
            for await (id, page) in group { read[id] = page }
        }
        guard !read.isEmpty else { return [] }
        var here = links
        for site in app.sites {
            if let found = try? await keeper.myPostsLinksHere(site) { here[site.id] = found }
        }
        let query = unfiltered(accounts.compactMap { read[$0.id] }, links: here)
        let untold = try await keeper.untoldMyPosts(query)
        var found: [String: (account: SyncedServiceAccount, page: MyPostsPage, post: MyPost)] = [:]
        for account in accounts {
            guard let page = read[account.id] else { continue }
            for post in page.posts where found[post.item.id] == nil { found[post.item.id] = (account, page, post) }
        }
        var told: [MyPostsTold] = []
        var out: [NewReplies] = []
        for one in untold {
            var count = 0
            for fresh in one.posts {
                guard let (account, page, post) = found[fresh.id] else { continue }
                let new = Int(fresh.new)
                // One that can't be read is told of as it is.
                let own =
                    (try? await keeper.ownReplies(
                        account.service, account: account.identity, server: account.address,
                        token: await token(of: account), id: post.item.ref, fresh: new)) ?? 0
                count += max(new - own, 0)
                told.append(Self.told(post, on: page, own: own))
            }
            guard count > 0 else { continue }
            let post = one.row.posts.first.flatMap { found[$0]?.post }
            let title = [one.row.title, post?.item.title ?? "", post?.item.summary ?? ""].first { !$0.isEmpty }
            out.append(NewReplies(subject: MyPostSubject(one.row), title: title ?? "Your post", count: count))
        }
        // A turn that was ended early has told of nothing.
        try Task.checkCancellation()
        if !told.isEmpty { try await keeper.tellMyPosts(told) }
        await show(read)
        return out
    }

    /// Gives the list the counts a look found. The posts that are shown stay, as the user may be reading them.
    private func show(_ read: [UUID: MyPostsPage]) async {
        for (id, page) in read {
            guard let shown = pages[id] else {
                pages[id] = [page]
                continue
            }
            let counts = Dictionary(page.posts.map { ($0.item.ref, $0.replies) }, uniquingKeysWith: { $1 })
            pages[id] = shown.map { old in
                old.posts.reduce(old) { page, post in
                    guard let count = counts[post.item.ref], count != post.replies else { return page }
                    return page.counting(Int(count), on: post.item.ref)
                }
            }
        }
        await arrange()
    }

    /// What the list shows in front is not told of later. A failure leaves it to be told.
    private func tellHere() async {
        let shown = accounts.compactMap { pages[$0.id]?.first }
        guard let untold = try? await keeper.untoldMyPosts(unfiltered(shown, links: links)), !untold.isEmpty
        else { return }
        let ids = Set(untold.flatMap(\.posts).map(\.id))
        try? await keeper.tellMyPosts(
            shown.flatMap { page in
                page.posts.filter { ids.contains($0.item.id) }.map { Self.told($0, on: page, own: 0) }
            })
    }

    private func unfiltered(_ pages: [MyPostsPage], links: [UUID: [MyPostsLink]]) -> MyPostsQuery {
        MyPostsQuery(
            pages: pages, sites: app.sites.map { MyPostsSite(site: $0.id.uuidString, links: links[$0.id] ?? []) },
            accounts: [], from: "", site: "")
    }

    private static func told(_ post: MyPost, on page: MyPostsPage, own: Int) -> MyPostsTold {
        MyPostsTold(
            network: page.network, account: page.account, id: post.item.id, published: post.item.published,
            read: page.read, replies: post.replies, own: Int64(own))
    }

    // MARK: Rows

    /// Older posts are left to read.
    var hasOlder: Bool { list?.until.isEmpty == false }

    /// A row's posts, newest first.
    func posts(of row: MyPostsRow) -> [(account: SyncedServiceAccount, post: MyPost)] {
        row.posts.compactMap { posts[$0] }
    }

    /// The entry's title, or the first words of the post.
    func title(_ row: MyPostsRow) -> String {
        if !row.title.isEmpty { return row.title }
        return posts(of: row).first.map { PostRow.title($0.post.item, feed: "") } ?? "Post"
    }

    /// Where it came from and where it is: "blog · Bluesky, Fediverse", or "Bluesky · @me.example".
    func about(_ row: MyPostsRow) -> String {
        let posts = posts(of: row)
        let networks = posts.compactMap { CrossPostDestination(rawValue: $0.account.service)?.title }
        guard row.site.isEmpty else {
            let names = accounts.map(\.service).compactMap { CrossPostDestination(rawValue: $0)?.title }
                .filter(networks.contains).reduce(into: [String]()) { if !$0.contains($1) { $0.append($1) } }
            let site = app.sites.first { $0.id.uuidString == row.site }?.name ?? ""
            return [site, names.joined(separator: ", ")].filter { !$0.isEmpty }.joined(separator: " · ")
        }
        return (networks + posts.map(\.account.label)).joined(separator: " · ")
    }

    /// Where a row's posts are read and answered, by the accounts that made them.
    func places(_ key: String) -> [ConversationPlace] {
        let keys = list?.rows.first { $0.key == key }?.posts ?? [key]
        return keys.compactMap { posts[$0] }.compactMap { account, post in
            CrossPostDestination(rawValue: account.service).map {
                ConversationPlace(dest: $0, id: post.item.ref, url: post.item.url, identity: account.identity)
            }
        }
    }

    // MARK: Replies seen

    /// Marks the replies that a conversation showed, and gives the list the same counts.
    func see(_ seen: [SeenReplies]) async {
        var marks: [MyPostsSeen] = []
        for one in seen {
            guard let account = app.account(of: one.place) else { continue }
            marks.append(
                MyPostsSeen(
                    network: account.service, account: account.identity, server: account.address, id: one.place.id,
                    published: one.at, replies: Int64(one.count)))
            pages[account.id] = pages[account.id]?.map { $0.counting(one.count, on: one.place.id) }
        }
        guard !marks.isEmpty else { return }
        do {
            try await keeper.seeMyPosts(marks)
        } catch {
            problem = "New replies can't be marked: \(AppModel.describe(error))"
        }
        if list != nil { await arrange() }
    }

    /// Drops an account that was removed.
    func forget(_ account: SyncedServiceAccount) async {
        guard [Service.bluesky.rawValue, Service.fediverse.rawValue].contains(account.service) else { return }
        (pages[account.id], problems[account.id]) = (nil, nil)
        try? await keeper.forgetMyPosts(account.service, account: account.identity)
        if list != nil { await arrange() }
    }
}

extension MyPostsPage {
    /// The page with another count of replies on one of its posts.
    fileprivate func counting(_ replies: Int, on ref: String) -> MyPostsPage {
        MyPostsPage(
            network: network, account: account,
            posts: posts.map {
                $0.item.ref == ref
                    ? MyPost(item: $0.item, replies: Int64(replies), likes: $0.likes, boosts: $0.boosts) : $0
            },
            next: next, oldest: oldest, read: read)
    }
}
