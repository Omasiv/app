import OmasivKit
import SwiftUI

/// What a bulk send would post, before it goes in the Outbox (ADR 0253): the chosen entries, or every published one that
/// has no post on a service yet, oldest first. Each post can be left out.
struct OutboxReviewSheet: View {
    let model: AppModel
    let site: Site
    /// The chosen entries. Nil catches up on `dest`.
    var refs: [EntryRef]?
    var dest: CrossPostDestination?
    /// Called when the posts were queued.
    var onQueued: () -> Void = {}

    @State private var review: OutboxReview?
    /// The accounts this device has no sign-in for, as "dest|account".
    @State private var signedOut: Set<String> = []
    @State private var skipped: Set<String> = []
    @State private var isQueueing = false
    @State private var problem: String?
    @Environment(\.dismiss) private var dismiss

    private var plan: OutboxPlan? { review.map { OutboxPlan($0, signedOut: signedOut, skipped: skipped) } }

    var body: some View {
        Form {
            Group {
                if let problem { Section { Text(problem).foregroundStyle(Palette.red) } }
                if let plan {
                    posts(plan)
                } else if problem == nil {
                    Section { ProgressView().frame(maxWidth: .infinity) }
                }
            }
            .listRowBackground(Palette.sunk)
        }
        .settingsForm()
        .disabled(isQueueing)
        #if os(macOS)
            .frame(height: 560)
        #endif
        .formSheet(
            title: dest.map { "Catch Up on \($0.title)" } ?? "Cross-Post",
            state: FormSheetState(hasInput: !skipped.isEmpty, isSaving: isQueueing),
            action: FormSheetAction(
                title: OutboxPlan.queueTitle(plan?.chosen.count ?? 0), isEnabled: plan?.chosen.isEmpty == false,
                isRunning: isQueueing
            ) { Task { await queue() } }
        )
        .task { await load() }
    }

    @ViewBuilder
    private func posts(_ plan: OutboxPlan) -> some View {
        Section {
            Text(plan.summary).foregroundStyle(Palette.text)
        } footer: {
            VStack(alignment: .leading, spacing: 2) {
                ForEach(plan.leftOut, id: \.self) { Text($0) }
            }
        }
        if !plan.posts.isEmpty {
            Section("Posts, oldest first") {
                ForEach(plan.posts, id: \.id) { row($0) }
            }
        }
    }

    private func row(_ post: OutboxReviewPost) -> some View {
        let isChosen = !skipped.contains(post.id)
        return HStack(alignment: .top, spacing: 12) {
            TickButton(isOn: isChosen, label: "Post \(post.title) to \(OutboxText.service(post.dest))") {
                if isChosen { skipped.insert(post.id) } else { skipped.remove(post.id) }
            }
            VStack(alignment: .leading, spacing: 2) {
                Text(post.title).foregroundStyle(Palette.text)
                Text(OutboxText.service(post.dest)).font(.caption).foregroundStyle(Palette.muted)
                Text(post.content)
                    .font(.footnote).foregroundStyle(Palette.muted).lineLimit(4)
                ForEach(post.warnings, id: \.self) { Text($0).font(.caption).foregroundStyle(.orange) }
            }
            .padding(.vertical, 10)
            .frame(maxWidth: .infinity, alignment: .leading)
        }
    }

    private func load() async {
        do {
            let found = try await model.client.outboxReview(site, refs: refs, dest: dest?.rawValue ?? "")
            var out: Set<String> = []
            for post in found.posts where !out.contains(post.sender) {
                if await model.outboxSignIn(dest: post.dest, account: post.account) == nil { out.insert(post.sender) }
            }
            signedOut = out
            review = found
        } catch {
            problem = AppModel.describe(error)
        }
    }

    private func queue() async {
        guard let plan else { return }
        isQueueing = true
        problem = nil
        defer { isQueueing = false }
        do {
            try await model.outbox.add(plan.chosen.map { $0.item(site: site) }, first: false)
            onQueued()
            dismiss()
        } catch {
            problem = AppModel.describe(error)
        }
    }
}

/// A review with the user's choices: what goes, how long it takes, and what is left out.
struct OutboxPlan {
    let posts: [OutboxReviewPost]
    let chosen: [OutboxReviewPost]
    let summary: String
    /// Each reason with its count, "3 already posted".
    let leftOut: [String]

    /// The pace of an account, in seconds, as the core keeps it.
    private static let pace = 30

    init(_ review: OutboxReview, signedOut: Set<String>, skipped: Set<String>) {
        posts = review.posts.filter { !signedOut.contains($0.sender) }
        chosen = posts.filter { !skipped.contains($0.id) }
        let noAccount = review.posts.count - posts.count
        let reasons: [(Int, String)] = [
            (Int(review.posted), "already posted"), (Int(review.queued), "already in the Outbox"),
            (Int(review.skipped), "marked not to be posted there"), (Int(review.drafts), "with unpublished changes"),
            (Int(review.tooLong), "too long for the service"), (noAccount, "with no sign-in on this device"),
        ]
        leftOut = reasons.filter { $0.0 > 0 }.map { "\($0.0) \($0.1)" }
        if posts.isEmpty {
            summary = leftOut.isEmpty
                ? "These posts don't go anywhere. Choose where the collection posts under Open web." : "Nothing to post."
            return
        }
        let bySender = Dictionary(grouping: chosen, by: \.sender).mapValues(\.count)
        let byService = Dictionary(grouping: chosen, by: \.dest).mapValues(\.count)
        let places = byService.sorted { $0.key < $1.key }.map { "\($0.value) to \(OutboxText.service($0.key))" }
        summary =
            chosen.isEmpty
            ? "Nothing chosen."
            : places.joined(separator: ", ") + ", in "
                + OutboxText.duration(max((bySender.values.max() ?? 1) - 1, 0) * Self.pace) + "."
    }

    static func queueTitle(_ count: Int) -> String { count == 1 ? "Queue 1 Post" : "Queue \(count) Posts" }
}

extension OutboxReviewPost {
    var id: String { "\(dest)|\(path)" }
    var sender: String { "\(dest)|\(account)" }

    func item(site: Site) -> OutboxItem {
        OutboxItem(
            site: site.id.uuidString, collection: collection, path: path, title: title, dest: dest, account: account,
            text: text, anyway: false, embed: "")
    }

    /// What goes: the text, or for a post without any the pictures that can go.
    var content: String {
        if whole { return "The whole article, \(draft ? "as a draft" : "published")." }
        return text.trimmed.isEmpty ? CrossPublishRow.pictures(max(0, Int(images) - warnings.count)) : text
    }
}

/// The tick before a row that can be left out.
struct TickButton: View {
    let isOn: Bool
    let label: String
    let toggle: () -> Void

    var body: some View {
        Button(action: toggle) {
            Image(systemName: isOn ? "checkmark.circle.fill" : "circle")
                .font(.title3)
                .foregroundStyle(isOn ? Palette.accent : Palette.muted)
                .frame(minWidth: 28, minHeight: 44)
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel(label)
        .accessibilityAddTraits(isOn ? .isSelected : [])
    }
}
