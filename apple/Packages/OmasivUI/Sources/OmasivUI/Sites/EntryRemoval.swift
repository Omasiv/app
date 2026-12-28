import OmasivKit
import SwiftUI

/// What a post's row offers to take away, by its state (ADR 0186): the published post, its draft, or the draft that
/// deletes it.
enum EntryRemoval: Equatable {
    case delete, discard
    /// The draft is all there is of the post.
    case discardNew
    case keep

    init(_ row: EntryRow) {
        switch row.badge {
        case nil: self = .delete
        case .draft: self = .discard
        case .new: self = .discardNew
        case .deleting: self = .keep
        }
    }

    /// In the row's menu, and on the question's button.
    var title: String {
        switch self {
        case .delete: "Delete"
        case .discard, .discardNew: "Discard Draft"
        case .keep: "Keep the Post"
        }
    }

    /// Under a swipe, where there is little room.
    var shortTitle: String {
        switch self {
        case .delete: "Delete"
        case .discard, .discardNew: "Discard"
        case .keep: "Keep"
        }
    }

    var symbol: String { self == .delete ? "trash" : "arrow.uturn.backward" }

    func question(_ title: String) -> String {
        switch self {
        case .delete: "Delete “\(title)”?"
        case .discard, .discardNew: "Discard the draft of “\(title)”?"
        case .keep: "Keep “\(title)”?"
        }
    }

    var message: String {
        switch self {
        case .delete: "A draft deletes it. Publish the deletion to take it off the site."
        case .discard: "Its changes are deleted for every device."
        case .discardNew: "It was never published, so the whole post is deleted for every device."
        case .keep: "The draft that deletes it is discarded."
        }
    }
}

/// A post whose removal the user asked for in a list, until they confirm.
struct EntryToRemove {
    let row: EntryRow
    let ref: EntryRef
    var removal: EntryRemoval { EntryRemoval(row) }
}

/// The removal in a row's menu. It asks first.
struct EntryRemovalButton: View {
    let row: EntryRow
    let ask: () -> Void

    var body: some View {
        let removal = EntryRemoval(row)
        Button(
            removal == .delete ? "Delete…" : removal.title, systemImage: removal.symbol,
            role: removal == .keep ? nil : .destructive, action: ask)
    }
}

extension View {
    /// Asks before a post's draft or the post itself goes, does it, and says when it failed.
    func confirmsRemovingEntry(
        _ entry: Binding<EntryToRemove?>, model: AppModel, site: Site, onDone: @escaping () -> Void
    ) -> some View {
        modifier(ConfirmsRemovingEntry(entry: entry, model: model, site: site, onDone: onDone))
    }
}

private struct ConfirmsRemovingEntry: ViewModifier {
    @Binding var entry: EntryToRemove?
    let model: AppModel
    let site: Site
    let onDone: () -> Void
    @State private var problem: String?

    func body(content: Content) -> some View {
        content
            .alert(
                entry.map { $0.removal.question($0.row.title) } ?? "",
                isPresented: Binding(get: { entry != nil }, set: { if !$0 { entry = nil } }), presenting: entry
            ) { entry in
                Button(entry.removal.title, role: entry.removal == .keep ? nil : .destructive) {
                    Task {
                        do { try await model.remove(entry, from: site) } catch { problem = AppModel.describe(error) }
                        onDone()
                    }
                }
                Button("Cancel", role: .cancel) {}
            } message: {
                Text($0.removal.message)
            }
            .alert(
                "That didn't work", isPresented: Binding(get: { problem != nil }, set: { if !$0 { problem = nil } })
            ) {
                Button("OK", role: .cancel) {}
            } message: {
                Text(problem ?? "")
            }
    }
}

extension AppModel {
    /// The draft that holds a file's changes.
    func draft(touching path: String, of site: Site) async throws -> Draft? {
        try await client.drafts(site).first { $0.touched.contains(path) }
    }

    func remove(_ entry: EntryToRemove, from site: Site) async throws {
        let path = entry.ref.path
        guard entry.removal == .delete else {
            guard let draft = try await draft(touching: path, of: site) else {
                throw OmasivError(code: "notFound", message: "This post has no draft to change.")
            }
            return try await client.discardDraft(site, draft: draft.name)
        }
        let now = try await client.entry(site, path: path)
        _ = try await client.deleteEntry(
            site, collection: entry.ref.collection, path: path, base: now.base,
            author: SitePostView.author(of: site, in: self))
    }
}
