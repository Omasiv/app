import OmasivKit
import SwiftUI

/// Every feed in one list, to move, pause or unfollow several at once (ADR 0150).
struct ManageFeedsView: View {
    let reader: ReaderModel
    /// The Reader is synced with other devices.
    let isLinked: Bool

    @State private var chosen: Set<String> = []
    @State private var editing: Feeds?
    @State private var leaving: Feeds?
    /// The feeds that go to a folder that is being named.
    @State private var moving: Feeds?
    @State private var folderName = ""
    @State private var problem: String?
    @State private var busy = false

    /// Feeds that something is asked about.
    private struct Feeds: Identifiable {
        let ids: [String]
        var id: [String] { ids }
    }

    /// The chosen feeds that are still followed.
    private var selected: [ReaderSource] { (reader.feeds ?? []).filter { chosen.contains($0.id) } }

    var body: some View {
        // The bar is below the list, not over it: on glass the rows would show through.
        VStack(spacing: 0) {
            list
            bar
        }
            .pageBackground()
            #if os(macOS)
                .frame(height: 460)
            #endif
            .formSheet(title: "Manage feeds", state: FormSheetState(isSaving: busy), closeTitle: "Done")
            .sheet(item: $editing) { feeds in
                if let feed = feeds.ids.first.flatMap(reader.feed) { FeedSettingsForm(reader: reader, feed: feed) }
            }
            .alert("New folder", isPresented: isShown($moving), presenting: moving) { feeds in
                TextField("Name", text: $folderName)
                Button("Move") { change(feeds.ids, ReaderSourceChange(folder: folderName.trimmed)) }
                    .disabled(folderName.trimmed.isEmpty)
                Button("Cancel", role: .cancel) {}
            }
            .confirmationDialog(
                leaving.map { Self.question($0.ids.compactMap(reader.feed)) } ?? "", isPresented: isShown($leaving),
                titleVisibility: .visible, presenting: leaving
            ) { feeds in
                Button(isFollowing(feeds) ? "Remove" : "Unfollow", role: .destructive) {
                    run { try await reader.unfollow(feeds.ids) }
                }
                Button("Cancel", role: .cancel) {}
            } message: { feeds in
                Text(
                    isFollowing(feeds)
                        ? "Its posts go from the Reader. The account and the people it follows stay as they are."
                        : isLinked
                            ? "Posts go from this device, and the next sync unfollows on your other devices. Links you saved stay."
                            : "Posts go from this device. Links you saved stay.")
            }
    }

    private func isFollowing(_ feeds: Feeds) -> Bool {
        feeds.ids.compactMap(reader.feed).contains(where: \.isFollowing)
    }

    static func question(_ feeds: [ReaderSource]) -> String {
        if let feed = feeds.first, feed.isFollowing {
            return "Remove the \(Following.place(feed)) list of \(ReaderModel.name(feed))?"
        }
        return feeds.count == 1
            ? "Unfollow \u{201C}\(ReaderModel.name(feeds[0]))\u{201D}?" : "Unfollow \(feeds.count) feeds?"
    }

    private func isShown(_ feeds: Binding<Feeds?>) -> Binding<Bool> {
        Binding(get: { feeds.wrappedValue != nil }, set: { if !$0 { feeds.wrappedValue = nil } })
    }

    // MARK: The list

    private var list: some View {
        List {
            if let problem { Text(problem).foregroundStyle(Palette.red).listRowBackground(Color.clear) }
            let moved = reader.moved
            if moved.count > 1 {
                HStack {
                    Text("\(moved.count) feeds have new addresses.").foregroundStyle(Palette.text)
                    Spacer(minLength: 8)
                    Button("Use them") { followMoves(moved) }.pillStyle()
                }
                .listRowBackground(Color.clear)
            }
            if !reader.following.isEmpty {
                Section {
                    ForEach(reader.following, id: \.id) { followingRow($0) }
                } header: {
                    Text("Following").font(.subheadline.weight(.semibold)).foregroundStyle(Palette.muted).textCase(nil)
                }
            }
            ForEach(reader.folders, id: \.self) { section($0, title: $0) }
            if !reader.feeds(in: "").isEmpty { section("", title: reader.folders.isEmpty ? "Feeds" : "No folder") }
            if reader.feeds?.isEmpty == true {
                ContentUnavailableView("No feeds", systemImage: "newspaper").listRowBackground(Color.clear)
            }
        }
        #if os(iOS)
            .listStyle(.plain)
        #else
            .listStyle(.inset)
        #endif
        .scrollContentBackground(.hidden)
        .disabled(busy)
    }

    private func section(_ folder: String, title: String) -> some View {
        let feeds = reader.feeds(in: folder)
        let ids = Set(feeds.map(\.id))
        let isAll = ids.isSubset(of: chosen)
        return Section {
            ForEach(feeds, id: \.id) { row($0) }
        } header: {
            HStack {
                Text(title).foregroundStyle(Palette.muted)
                Spacer(minLength: 8)
                Button(isAll ? "Select none" : "Select all") {
                    if isAll { chosen.subtract(ids) } else { chosen.formUnion(ids) }
                }
                .buttonStyle(.plain)
                .foregroundStyle(Palette.accent)
                .accessibilityLabel(isAll ? "Select none in \(title)" : "Select all in \(title)")
            }
            .font(.subheadline.weight(.semibold))
            .textCase(nil)
        }
    }

    /// A list of people the user follows. It is in no folder, so it is not chosen with the others.
    private func followingRow(_ feed: ReaderSource) -> some View {
        let remove = Button("Remove", systemImage: "trash") { leaving = Feeds(ids: [feed.id]) }
        return HStack(spacing: 10) {
            FeedBadge(feed: feed, size: 28).opacity(feed.paused ? 0.5 : 1)
            VStack(alignment: .leading, spacing: 2) {
                Text(ReaderModel.name(feed)).foregroundStyle(Palette.text).lineLimit(1)
                Text(Following.place(feed)).font(.footnote).foregroundStyle(Palette.muted).lineLimit(1)
                if let state = FeedText.state(feed) {
                    Text(state.text).font(.footnote).lineLimit(2)
                        .foregroundStyle(state.isProblem ? Palette.red : Palette.muted)
                }
            }
            Spacer(minLength: 0)
            Menu {
                pauseButton([feed])
                remove
            } label: {
                Image(systemName: "ellipsis").foregroundStyle(Palette.text)
                    .frame(width: 32, height: 32)
                    .contentShape(Rectangle())
            }
            .menuStyle(.button)
            .buttonStyle(.plain)
            .menuIndicator(.hidden)
            .fixedSize()
            .accessibilityLabel("Actions for \(ReaderModel.name(feed))")
        }
        .padding(.vertical, 2)
        .listRowBackground(Color.clear)
        .swipeActions(edge: .trailing) {
            remove.tint(Palette.dangerFill)
            pauseButton([feed]).tint(Palette.neutralFill)
        }
    }

    private func row(_ feed: ReaderSource) -> some View {
        let isChosen = chosen.contains(feed.id)
        let name = ReaderModel.name(feed)
        return HStack(spacing: 10) {
            Button {
                if isChosen { chosen.remove(feed.id) } else { chosen.insert(feed.id) }
            } label: {
                HStack(spacing: 10) {
                    Image(systemName: isChosen ? "checkmark.circle.fill" : "circle")
                        .font(.title3)
                        .foregroundStyle(isChosen ? Palette.accent : Palette.muted)
                        .accessibilityHidden(true)
                    FeedBadge(feed: feed, size: 28).opacity(feed.paused ? 0.5 : 1)
                    VStack(alignment: .leading, spacing: 2) {
                        Text(name).foregroundStyle(Palette.text).lineLimit(1)
                        Text(FeedText.address(feed)).font(.footnote).foregroundStyle(Palette.muted).lineLimit(1)
                            .truncationMode(.middle)
                        if !feed.movedTo.isEmpty {
                            Text("New address: \(FeedText.short(feed.movedTo))").font(.footnote).lineLimit(2)
                                .foregroundStyle(Palette.accent)
                        }
                        if let state = FeedText.state(feed) {
                            Text(state.text).font(.footnote).lineLimit(2)
                                .foregroundStyle(state.isProblem ? Palette.red : Palette.muted)
                        }
                    }
                    Spacer(minLength: 0)
                }
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityAddTraits(isChosen ? .isSelected : [])
            Menu {
                actions(feed)
            } label: {
                Image(systemName: "ellipsis").foregroundStyle(Palette.text)
                    .frame(width: 32, height: 32)
                    .contentShape(Rectangle())
            }
            .menuStyle(.button)
            .buttonStyle(.plain)
            .menuIndicator(.hidden)
            .fixedSize()
            .accessibilityLabel("Actions for \(name)")
        }
        .padding(.vertical, 2)
        .listRowBackground(Color.clear)
        .contextMenu { actions(feed) }
        .swipeActions(edge: .trailing) {
            // It asks first, so it has no destructive role: the list would take the row away at once.
            Button("Unfollow", systemImage: "trash") { leaving = Feeds(ids: [feed.id]) }.tint(Palette.dangerFill)
            pauseButton([feed]).tint(Palette.neutralFill)
        }
    }

    // MARK: Actions

    @ViewBuilder
    private func actions(_ feed: ReaderSource) -> some View {
        if !feed.movedTo.isEmpty {
            Button("Use the new address", systemImage: "arrow.turn.down.right") { followMoves([feed]) }
        }
        Button("Settings", systemImage: "gearshape") { editing = Feeds(ids: [feed.id]) }
        Menu {
            folders([feed])
        } label: {
            Label("Move to folder", systemImage: "folder")
        }
        pauseButton([feed])
        Divider()
        Button("Unfollow", systemImage: "trash", role: .destructive) { leaving = Feeds(ids: [feed.id]) }
    }

    @ViewBuilder
    private func folders(_ feeds: [ReaderSource]) -> some View {
        let ids = feeds.map(\.id)
        ForEach(reader.folders.filter { name in !feeds.allSatisfy { $0.folder == name } }, id: \.self) { name in
            Button(name) { change(ids, ReaderSourceChange(folder: name)) }
        }
        if feeds.contains(where: { !$0.folder.isEmpty }) {
            Button("No folder") { change(ids, ReaderSourceChange(folder: "")) }
        }
        Divider()
        Button("New folder\u{2026}", systemImage: "folder.badge.plus") {
            folderName = ""
            moving = Feeds(ids: ids)
        }
    }

    /// Resumes when all of them are paused.
    private func pauseButton(_ feeds: [ReaderSource]) -> some View {
        let resumes = feeds.allSatisfy(\.paused)
        return Button(resumes ? "Resume" : "Pause", systemImage: resumes ? "play" : "pause") {
            change(feeds.map(\.id), ReaderSourceChange(paused: !resumes))
        }
    }

    @ViewBuilder
    private var bar: some View {
        let feeds = selected
        if !feeds.isEmpty {
            ViewThatFits(in: .horizontal) {
                barRow(feeds).labelStyle(.titleOnly)
                barRow(feeds).labelStyle(.iconOnly)
            }
            .padding(.horizontal, 20)
            .padding(.vertical, 10)
            .overlay(alignment: .top) { Palette.line.frame(height: 1) }
            .disabled(busy)
        }
    }

    private func barRow(_ feeds: [ReaderSource]) -> some View {
        HStack(spacing: 8) {
            Text("\(feeds.count) selected").foregroundStyle(Palette.muted).fixedSize()
            Spacer(minLength: 8)
            Menu {
                folders(feeds)
            } label: {
                Label("Move", systemImage: "folder")
            }
            .menuStyle(.button)
            .menuIndicator(.hidden)
            .fixedSize()
            pauseButton(feeds).fixedSize()
            Button("Unfollow", systemImage: "trash", role: .destructive) { leaving = Feeds(ids: feeds.map(\.id)) }
                .fixedSize()
        }
        .pillStyle()
    }

    private func change(_ ids: [String], _ change: ReaderSourceChange) {
        run { try await reader.change(ids, change) }
    }

    private func followMoves(_ feeds: [ReaderSource]) {
        run {
            let failed = try await reader.followMoves(feeds.map(\.id))
            if !failed.isEmpty {
                problem =
                    "The new address can't be read: \(failed.formatted(.list(type: .and))). Nothing was changed there."
            }
        }
    }

    private func run(_ work: @escaping () async throws -> Void) {
        guard !busy else { return }
        busy = true
        problem = nil
        Task {
            defer { busy = false }
            do {
                try await work()
                chosen = []
            } catch {
                problem = AppModel.describe(error)
                // Another device may have changed them.
                await reader.read(keepingRead: true)
            }
        }
    }
}

/// A feed's own words in the list and in its settings.
enum FeedText {
    /// The address without what every address has. An account's own address is only a code, so its page is said.
    static func address(_ feed: ReaderSource) -> String {
        short(feed.url.hasPrefix("at://") && !feed.siteUrl.isEmpty ? feed.siteUrl : feed.url)
    }

    static func short(_ address: String) -> String {
        for scheme in ["https://", "http://"] where address.hasPrefix(scheme) {
            return String(address.dropFirst(scheme.count))
        }
        return address
    }

    static func state(_ feed: ReaderSource) -> (text: String, isProblem: Bool)? {
        if feed.paused { return ("Paused", false) }
        if !feed.supported { return ("This kind can't be read yet", false) }
        return feed.lastError.isEmpty ? nil : ("Could not be read: \(feed.lastError)", true)
    }

    static func every(_ minutes: Int64) -> String {
        switch minutes {
        case 0: "Every time"
        case 60: "Hourly"
        case 1440: "Daily"
        case 10080: "Weekly"
        default:
            Duration.seconds(minutes * 60).formatted(
                .units(allowed: [.days, .hours, .minutes], width: .wide, maximumUnitCount: 2))
        }
    }

    /// The choices, with the feed's own when another app or device set one.
    static func intervals(with own: Int64) -> [Int64] { Set([0, 60, 1440, 10080, own]).sorted() }
}
