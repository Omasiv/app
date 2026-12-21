import OmasivKit
import SwiftUI

/// The Reader on a screen of one column: the phone and the folded Duo (ADR 0163). It starts with the list of feeds, as Mail
/// starts with its mailboxes, and a feed's posts slide in over it, without the tabs. It opens on the list of posts that was
/// open last.
struct PhoneReader: View {
    let model: AppModel
    @Binding var place: ReaderPlace
    @State private var path: [ReaderPlace] = []
    /// The list that was open last, kept between launches.
    @SceneStorage("reader.lastPlace") private var lastPlace = ""
    @State private var hasStarted = false
    @State private var size = CGSize.zero
    @Environment(\.layoutTarget) private var layoutTarget

    private var reader: ReaderModel { model.reader }
    private var hasFeeds: Bool { model.repositories[.reader]?.isSet == true && reader.feeds?.isEmpty == false }
    /// Two panes, as on the open Duo, keep the list of posts beside the post, as before.
    private var isSplit: Bool {
        if case .split = LibraryLayouts.shape(target: layoutTarget, size: size) { return true }
        return false
    }

    var body: some View {
        Group {
            if isSplit {
                NavigationStack { ReaderView(model: model, place: $place) }
            } else {
                stack
            }
        }
        .background {
            GeometryReader { proxy in Color.clear.task(id: proxy.size) { size = proxy.size } }
        }
    }

    private var stack: some View {
        NavigationStack(path: $path) {
            Group {
                if hasFeeds {
                    ReaderFeedsPage(model: model, place: place) { open($0, showsRead: $1) }
                } else {
                    // Setting up, and the first feed, are on the page of posts as before.
                    ReaderView(model: model, place: $place)
                }
            }
            .navigationDestination(for: ReaderPlace.self) { _ in
                ReaderView(model: model, place: $place, choosesPlace: false)
                    #if os(iOS)
                        .toolbar(.hidden, for: .tabBar)
                    #endif
            }
        }
        .task(id: hasFeeds) {
            guard hasFeeds, !hasStarted else { return }
            hasStarted = true
            if let last = PlaceText.place(lastPlace) { place = last }
            path = [place]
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
        case .everything: "everything"
        case .folder(let name): "folder:" + name
        case .feed(let id): "feed:" + id
        }
    }

    static func place(_ text: String) -> ReaderPlace? {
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
    let onOpen: (ReaderPlace, Bool?) -> Void

    @State private var expanded: Set<String> = []
    @State private var isAdding = false
    @State private var isManaging = false

    private var reader: ReaderModel { model.reader }

    var body: some View {
        List {
            Section {
                row("Unread", symbol: "circle.inset.filled", count: reader.unread(.everything)) {
                    onOpen(.everything, false)
                }
                row("All posts", symbol: "tray.full", count: nil) { onOpen(.everything, true) }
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
        .background(Palette.page.ignoresSafeArea())
        .navigationTitle("Reader")
        .refreshable { await reader.refresh() }
        .toolbar {
            ToolbarItemGroup(placement: .primaryAction) {
                Button {
                    isAdding = true
                } label: {
                    Label("Add a feed", systemImage: "plus")
                }
                Menu {
                    Button("Refresh", systemImage: "arrow.clockwise") { Task { await reader.refresh() } }
                        .disabled(reader.isRefreshing)
                    Button("Manage feeds", systemImage: "slider.horizontal.3") { isManaging = true }
                } label: {
                    Label("More actions", systemImage: "ellipsis")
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
        Button(action: open) {
            HStack(spacing: 12) {
                Image(systemName: symbol).foregroundStyle(Palette.accent).frame(width: 22)
                Text(title).foregroundStyle(Palette.text).lineLimit(1)
                Spacer(minLength: 8)
                if let count { self.count(count) }
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .listRowBackground(Palette.sunk)
    }

    @ViewBuilder
    private func count(_ unread: Int) -> some View {
        if unread > 0 { Text("\(unread)").monospacedDigit().foregroundStyle(Palette.muted) }
    }
}
