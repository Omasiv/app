import OmasivKit
import QuickLook
import SwiftUI

/// Who a post is from and when, over its text in a list.
struct PostByline: View {
    let row: PostRow
    /// The feed whose icon is shown.
    var feed: ReaderSource?

    var body: some View {
        if !row.boostedBy.isEmpty {
            Label("Boosted by \(row.boostedBy)", systemImage: "arrow.2.squarepath")
                .font(.footnote)
                .foregroundStyle(Palette.muted)
                .lineLimit(1)
        }
        HStack(spacing: 6) {
            if let feed { FeedBadge(feed: feed, size: 16) }
            Text(row.feed).lineLimit(1)
            Spacer(minLength: 2)
            Text(row.date).fixedSize()
        }
        .font(.footnote)
        .foregroundStyle(Palette.muted)
    }
}

/// A post of someone the user follows, with its picture and its buttons, so that it need not be opened (ADR 0279).
struct SocialRow<Links: View>: View {
    let row: PostRow
    /// The picture's width by its height, 0 when the network does not say.
    let shape: Double
    /// Nil until the list is read again, for a post from before the app kept what its network says.
    let conversation: ConversationModel?
    let isOpen: Bool
    let isSplit: Bool
    let signIn: SettingsForm?
    @Binding var sheets: ConversationSheets
    let onOpen: () -> Void
    /// The picture as the open post has it. The list has only a small one.
    let fullPicture: () async -> CopyPicture?
    @ViewBuilder let links: Links

    var body: some View {
        OpeningRow(isOpen: isOpen, isSplit: isSplit, onOpen: onOpen) {
            PostByline(row: row)
            Text(row.title)
                .foregroundStyle(Palette.text)
                .lineLimit(8)
                .multilineTextAlignment(.leading)
        } footer: {
            if let picture = row.picture {
                ListedPicture(url: picture, shape: shape, full: fullPicture).padding(.vertical, 4)
            }
            HStack(spacing: 0) {
                if let conversation, let place = conversation.places.first, let post = conversation.parts[0].thread?.post {
                    ConversationActions(
                        post: post, place: place, conversation: conversation, isListed: true, sheets: $sheets)
                }
                Spacer(minLength: 8)
                Menu {
                    actions
                } label: {
                    Image(systemName: "ellipsis")
                        .foregroundStyle(Palette.muted)
                        .frame(minWidth: 32, minHeight: 28, alignment: .trailing)
                        .contentShape(Rectangle().inset(by: -8))
                }
                .menuIndicator(.hidden)
                .buttonStyle(.plain)
                .fixedSize()
                .accessibilityLabel("More")
                .help("More")
            }
        }
        .contextMenu { actions }
        .alert(
            "The like wasn't changed",
            isPresented: Binding(
                // The open post says it itself.
                get: { !isOpen && conversation?.problem != nil }, set: { if !$0 { conversation?.problem = nil } })
        ) {
            if let conversation, let part = conversation.parts.first, part.asksForLikes, let signIn {
                Button("Sign In") {
                    conversation.allowLikes(in: part.place)
                    sheets.signingIn = signIn
                }
            }
            Button("OK", role: .cancel) {}
        } message: {
            Text(conversation?.problem ?? "")
        }
    }

    @ViewBuilder
    private var actions: some View {
        links
        if let conversation, let place = conversation.places.first, let post = conversation.parts[0].thread?.post,
            conversation.hasDraft(to: post, in: place)
        {
            Button("Discard Draft", systemImage: "trash", role: .destructive) {
                conversation.discardDraft(to: post, in: place)
            }
        }
    }
}

/// A post's picture across its row, which a tap opens. Its room is there before it is, and stays when it can't be loaded.
private struct ListedPicture: View {
    let url: URL
    let shape: Double
    let full: () async -> CopyPicture?
    @State private var image: CGImage?
    @State private var isGone = false
    @State private var preview: URL?
    @Environment(\.openURL) private var openURL

    /// A tall picture is cropped, so that one post does not fill the screen.
    static func proportion(_ shape: Double) -> Double { shape > 0 ? min(max(shape, 1), 3) : 16 / 9 }

    var body: some View {
        Button {
            Task { await open() }
        } label: {
            RoundedRectangle(cornerRadius: 8)
                .fill(Palette.line)
                .overlay {
                    if let image {
                        Image(decorative: image, scale: 1).resizable().scaledToFill()
                    } else if isGone {
                        Image(systemName: "photo").foregroundStyle(Palette.muted)
                    }
                }
                .aspectRatio(Self.proportion(shape), contentMode: .fit)
                .clipShape(RoundedRectangle(cornerRadius: 8))
                // What is cropped away would still take taps.
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel("Picture")
        .accessibilityHint("Opens it")
        .accessibilityAddTraits(.isImage)
        .quickLookPreview($preview)
        .task(id: url) {
            let found = try? await CopyPictures.shared.picture(url).image
            guard !Task.isCancelled else { return }
            (image, isGone) = (found, found == nil)
        }
    }

    /// Opens what the picture is of when it has a link, such as a video, as the open post does. The small one is better than none.
    private func open() async {
        let picture = await full()
        if let link = picture?.link { return openURL(link) }
        for address in [picture?.url, url].compactMap({ $0 }) {
            guard let found = try? await CopyPictures.shared.picture(address) else { continue }
            preview = try? await CopyPictures.shared.preview(found, name: picture?.name ?? "")
            return
        }
    }
}
