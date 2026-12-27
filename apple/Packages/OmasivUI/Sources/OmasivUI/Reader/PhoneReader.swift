import OmasivKit
import SwiftUI

/// The Reader of the phone and the Duo, folded or open (ADR 0163). It starts with the list of feeds, as Mail
/// starts with its mailboxes, and a feed's posts slide in over it, without the tabs. It opens on the list of posts that was
/// open last.
struct PhoneReader: View {
    let model: AppModel
    @Binding var place: ReaderPlace
    @State private var path: [ReaderPlace] = []
    /// The list that was open last, kept between launches.
    @SceneStorage("reader.lastPlace") private var lastPlace = ""
    @State private var hasStarted = false

    private var reader: ReaderModel { model.reader }
    private var hasFeeds: Bool { model.repositories[.reader]?.isSet == true && reader.feeds?.isEmpty == false }
    /// The Reader has been read, and is not set up or follows nothing. My Posts is there all the same (ADR 0255).
    private var hasOnlyMyPosts: Bool {
        guard !model.myPosts.accounts.isEmpty, !hasFeeds else { return false }
        if model.repositoryProblems[.reader] != nil { return true }
        guard let status = model.repositories[.reader] else { return false }
        return !status.isSet || reader.feeds != nil
    }
    private var hasLists: Bool { hasFeeds || hasOnlyMyPosts }
    /// The same on the folded and the open Duo, so folding or opening it keeps the place. Open, the pushed list of posts
    /// has the post beside it.
    var body: some View {
        NavigationStack(path: $path) {
            Group {
                if hasLists {
                    ReaderFeedsPage(model: model, place: place, hasFeeds: hasFeeds) { open($0, showsRead: $1) }
                } else {
                    // Setting up, and the first feed, are on the page of posts as before.
                    ReaderView(model: model, place: $place)
                }
            }
            .navigationDestination(for: ReaderPlace.self) { _ in
                Group {
                    if place == .myPosts {
                        MyPostsView(model: model, place: $place, choosesPlace: false)
                    } else {
                        ReaderView(model: model, place: $place, choosesPlace: false)
                    }
                }
                #if os(iOS)
                    .toolbar(.hidden, for: .tabBar)
                #endif
            }
        }
        .task(id: hasLists) {
            guard hasLists, !hasStarted else { return }
            hasStarted = true
            if let last = PlaceText.place(lastPlace), last != .myPosts || !model.myPosts.accounts.isEmpty { place = last }
            // Without feeds, the page of posts only says how to begin.
            if hasFeeds || place == .myPosts { path = [place] }
        }
        .onChange(of: place) { _, new in lastPlace = PlaceText.text(new) }
    }

    private func open(_ shown: ReaderPlace, showsRead: Bool?) {
        if let showsRead { Task { await reader.show(shown, showsRead: showsRead) } }
        place = shown
        path = [shown]
    }
}

/// A place as text, to keep it.
enum PlaceText {
    static func text(_ place: ReaderPlace) -> String {
        switch place {
        case .myPosts: "myposts"
        case .everything: "everything"
        case .folder(let name): "folder:" + name
        case .feed(let id): "feed:" + id
        }
    }

    static func place(_ text: String) -> ReaderPlace? {
        if text == "myposts" { return .myPosts }
        if text == "everything" { return .everything }
        if text.hasPrefix("folder:") { return .folder(String(text.dropFirst(7))) }
        if text.hasPrefix("feed:") { return .feed(String(text.dropFirst(5))) }
        return nil
    }
}

/// The feeds, with how many unread posts each has: Unread and All posts, those of people followed, folders and feeds.
struct ReaderFeedsPage: View {
    let model: AppModel
    let place: ReaderPlace
    var hasFeeds = true
    let onOpen: (ReaderPlace, Bool?) -> Void

    @State private var expanded: Set<String> = []
    @State private var isAdding = false
    @State private var isManaging = false
    @State private var isExporting = false

    private var reader: ReaderModel { model.reader }

    var body: some View {
        List {
            if !model.myPosts.accounts.isEmpty {
                Section {
                    row("My Posts", symbol: "person.crop.rectangle.stack", count: Int(model.myPosts.list?.new ?? 0)) {
                        onOpen(.myPosts, nil)
                    }
                }
            }
            Section {
                if hasFeeds {
                    row("Unread", symbol: "circle.inset.filled", count: reader.unread(.everything)) {
                        onOpen(.everything, false)
                    }
                    row("All posts", symbol: "tray.full", count: nil) { onOpen(.everything, true) }
                } else {
                    row("Follow blogs and news sites", symbol: "newspaper", count: nil) { onOpen(.everything, nil) }
                }
            }
            if !reader.following.isEmpty {
                Section("Following") {
                    ForEach(reader.following, id: \.id) { feedRow($0) }
                }
            }
            if !reader.folders.isEmpty {
                Section("Folders") {
                    ForEach(reader.folders, id: \.self) { folderRows($0) }
                }
            }
            let loose = reader.feeds(in: "")
            if !loose.isEmpty {
                Section("Feeds") {
                    ForEach(loose, id: \.id) { feedRow($0) }
                }
            }
        }
        .listRowBackground(Palette.sunk)
        .scrollContentBackground(.hidden)
        .syncBubble(model: model, kind: .reader)
        .background(Palette.page.ignoresSafeArea())
        .navigationTitle("Reader")
        .refreshable { await reader.refresh() }
        .toolbar {
            // They are for the feeds.
            if hasFeeds {
                ToolbarItemGroup(placement: .primaryAction) {
                    RepositorySyncButton(model: model, kind: .reader)
                    Button {
                        isAdding = true
                    } label: {
                        Label("Add a feed", systemImage: "plus")
                    }
                    Menu {
                        Button("Refresh", systemImage: "arrow.clockwise") { Task { await reader.refresh() } }
                            .disabled(reader.isRefreshing)
                        Button("Manage feeds", systemImage: "slider.horizontal.3") { isManaging = true }
                        Button("Export feeds", systemImage: "square.and.arrow.up") { isExporting = true }
                            .disabled(reader.feeds?.isEmpty != false)
                    } label: {
                        Label("More actions", systemImage: "ellipsis")
                    }
                }
            }
        }
        .sheet(isPresented: $isAdding) {
            Task { await model.readRepository(.reader) }
        } content: {
            AddFeedForm(reader: reader, following: model.followingToAdd.map(\.feed)) { onOpen($0, nil) }
        }
        .sheet(isPresented: $isManaging) {
            Task { await model.readRepository(.reader) }
        } content: {
            ManageFeedsView(reader: reader, isLinked: model.repositories[.reader]?.isLinked == true)
        }
        .exportsFeeds(of: reader, isAsked: $isExporting)
    }

    @ViewBuilder
    private func folderRows(_ folder: String) -> some View {
        let isOpen = expanded.contains(folder)
        HStack(spacing: 0) {
            row(folder, symbol: "folder", count: reader.unread(.folder(folder))) { onOpen(.folder(folder), nil) }
            Button {
                withAnimation(.snappy) {
                    if isOpen { expanded.remove(folder) } else { expanded.insert(folder) }
                }
            } label: {
                Image(systemName: "chevron.right").font(.footnote.weight(.semibold)).foregroundStyle(Palette.muted)
                    .rotationEffect(.degrees(isOpen ? 90 : 0))
                    .frame(width: 44, height: 28)
                    .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .padding(.trailing, -12)
            .accessibilityLabel(isOpen ? "Hide the feeds in \(folder)" : "Show the feeds in \(folder)")
        }
        .listRowBackground(Palette.sunk)
        if isOpen {
            ForEach(reader.feeds(in: folder), id: \.id) { feedRow($0).padding(.leading, 28) }
        }
    }

    private func feedRow(_ feed: ReaderSource) -> some View {
        Button {
            onOpen(.feed(feed.id), nil)
        } label: {
            HStack(spacing: 12) {
                FeedBadge(feed: feed, size: 22)
                Text(ReaderModel.name(feed)).foregroundStyle(Palette.text).lineLimit(1)
                Spacer(minLength: 8)
                count(reader.unread(.feed(feed.id)))
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .listRowBackground(Palette.sunk)
    }

    private func row(_ title: String, symbol: String, count: Int?, open: @escaping () -> Void) -> some View {
        ListHomeRow(title: title, symbol: symbol, count: count, open: open)
    }

    @ViewBuilder
    private func count(_ unread: Int) -> some View {
        if unread > 0 { Text("\(unread)").monospacedDigit().foregroundStyle(Palette.muted) }
    }
}
