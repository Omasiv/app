import Foundation
import Observation
import OmasivKit
import OmasivSync

/// A post on Bluesky or the fediverse, and whose account reads and answers it (ADR 0254).
struct ConversationPlace: Hashable {
    let dest: CrossPostDestination
    /// What the network calls the post.
    let id: String
    /// Its page.
    let url: String
    /// The account, as a site's settings name it. "" for none.
    let identity: String
    /// The fediverse server the post is on, when that is not the account's.
    var elsewhere = ""

    /// Where the post is, in a sentence.
    var name: String { dest == .bluesky ? "Bluesky" : "the Fediverse" }
}

/// A reply in the list, with its text ready to show.
struct ConversationRow: Identifiable, Equatable {
    let place: ConversationPlace
    let post: ConversationPost
    /// 0 for a reply to the post itself.
    let depth: Int
    let text: AttributedString
    /// They are shown under the text.
    var pictures: [CopyPicture] = []
    var id: String { "\(place.dest.rawValue)|\(post.id)" }
}

/// What people answered to one post, on each network that has it (ADR 0254). Nothing is kept: it is read when it is opened.
@MainActor @Observable
final class ConversationModel {
    /// One network's part.
    struct Part: Identifiable {
        let place: ConversationPlace
        fileprivate(set) var thread: Conversation?
        fileprivate(set) var problem: OmasivError?
        /// The network refused a like for want of the permission.
        fileprivate(set) var refusedLikes = false
        var id: CrossPostDestination { place.dest }

        var canAnswer: Bool { thread?.signIn == false }
        func canLike(_ post: ConversationPost) -> Bool { canAnswer && !post.mine && !asksForLikes }
        var asksForLikes: Bool { canAnswer && (refusedLikes || thread?.allowLikes == true) }
    }

    enum Filter: Hashable, Identifiable {
        case all
        case one(CrossPostDestination)
        var id: Self { self }
        var title: String {
            switch self {
            case .all: "All"
            case .one(let dest): dest.title
            }
        }
    }

    /// What to say about a network's part, and what the user can do.
    struct Note: Equatable {
        enum Action: Equatable { case signIn, again, open }
        let text: String
        let action: Action?
    }

    private struct Sent {
        let dest: CrossPostDestination
        let parent: String
        let post: ConversationPost
        let at: Date
    }

    /// A network can take some time to show what was just done, so for this long it stays as the user did it.
    static let settling: TimeInterval = 60

    private(set) var parts: [Part]
    private(set) var isReading = false
    /// Every network's replies, in reading order.
    private(set) var rows: [ConversationRow] = []
    /// Why the last like was refused.
    var problem: String?
    var filter = Filter.all

    @ObservationIgnored private let app: AppModel
    @ObservationIgnored private var keeper: any ConversationKeeper { app.conversationKeeper }
    @ObservationIgnored private var hasStarted = false
    @ObservationIgnored private var isAskedAgain = false
    /// The likes the user made or took back, by network and post, until the network shows them.
    private var likes: [String: (like: String, at: Date)] = [:]
    private var liking: Set<String> = []
    private var sent: [Sent] = []

    init(app: AppModel, places: [ConversationPlace]) {
        self.app = app
        parts = places.map { Part(place: $0) }
    }

    /// A post in a list, with what its network said when the list was read (ADR 0279). Its replies are read when it is opened.
    convenience init(app: AppModel, place: ConversationPlace, item: ReaderItem) {
        self.init(app: app, places: [place])
        update(item)
    }

    /// What the list said last. The same again says nothing new, and the user can have liked the post since.
    @ObservationIgnored private var listed: ReaderSocial?

    /// Takes over what a newer reading of the list says.
    func update(_ item: ReaderItem) {
        guard item.social.shown, item.social != listed, let place = places.first else { return }
        listed = item.social
        parts[0].refusedLikes = false
        let post = ConversationPost(item, text: parts[0].thread?.post.text ?? item.summary)
        parts[0].thread = Conversation(
            post: post, replies: parts[0].thread?.replies ?? [], trimmed: parts[0].thread?.trimmed ?? false,
            limit: parts[0].thread?.limit ?? 0, signIn: app.account(of: place) == nil,
            allowLikes: parts[0].thread?.allowLikes ?? false, account: "", secret: "")
        settle(place, before: Date().addingTimeInterval(-Self.settling))
    }

    /// The post is opened again, so its replies are read again.
    func reopen() { hasStarted = false }

    /// Lets the user try a like again after they signed in.
    func allowLikes(in place: ConversationPlace) {
        if let i = parts.firstIndex(where: { $0.place == place }) { parts[i].refusedLikes = false }
    }

    /// Drops what the user did before a time, which the network shows by now.
    private func settle(_ place: ConversationPlace, before settled: Date) {
        let prefix = place.dest.rawValue + "|"
        likes = likes.filter { !$0.key.hasPrefix(prefix) || $0.value.at > settled || liking.contains($0.key) }
        let ids = Set(parts.first { $0.place == place }?.thread?.replies.map(\.id) ?? [])
        sent.removeAll { $0.dest == place.dest && (ids.contains($0.post.id) || $0.at < settled) }
    }

    var places: [ConversationPlace] { parts.map(\.place) }
    var filters: [Filter] { [.all] + parts.map { .one($0.place.dest) } }
    var shownParts: [Part] { parts.filter { filter == .all || filter == .one($0.place.dest) } }
    var shownRows: [ConversationRow] { rows.filter { filter == .all || filter == .one($0.place.dest) } }
    /// How many replies each network that was read has, the ones just sent too.
    var seen: [SeenReplies] {
        parts.compactMap { part in
            part.thread.map { SeenReplies(place: part.place, at: $0.post.at, count: replyCount(part)) }
        }
    }

    // MARK: Reading

    /// Reads it the first time it is shown.
    func open() async {
        if !hasStarted { await read() }
    }

    /// Reads it again. Asked for while it is being read, it is read once more after that.
    func read() async {
        guard !isReading else {
            isAskedAgain = true
            return
        }
        hasStarted = true
        isReading = true
        defer { isReading = false }
        repeat {
            isAskedAgain = false
            await withTaskGroup(of: Void.self) { group in
                for place in places where place.elsewhere.isEmpty { group.addTask { await self.read(place) } }
            }
        } while isAskedAgain
    }

    private func read(_ place: ConversationPlace) async {
        let settled = Date().addingTimeInterval(-Self.settling)
        let out = await app.conversing(place) { [keeper] account, secret in
            await keeper.conversation(place.dest.rawValue, account: account, secret: secret, id: place.id)
        }
        guard let i = parts.firstIndex(where: { $0.place == place }) else { return }
        parts[i].problem = out.error
        guard out.error == nil, let thread = out.value else { return }
        parts[i].thread = thread
        parts[i].refusedLikes = false
        settle(place, before: settled)
        arrange()
    }

    // MARK: The list

    private func arrange() {
        rows = Self.order(
            parts.compactMap { part in
                part.thread.map { thread in
                    let mine = sent.filter { $0.dest == part.place.dest }.map { (parent: $0.parent, post: $0.post) }
                    return (part.place, Self.adding(mine, to: thread.replies))
                }
            })
    }

    /// The networks' replies as one list: the direct ones oldest first, each followed by its own answers.
    static func order(_ threads: [(ConversationPlace, [(post: ConversationPost, depth: Int)])]) -> [ConversationRow] {
        var groups: [[ConversationRow]] = []
        for (place, replies) in threads {
            for reply in replies {
                let (text, pictures) = SavedCopy.reply(reply.post.text)
                let row = ConversationRow(
                    place: place, post: reply.post, depth: reply.depth, text: text, pictures: pictures)
                if reply.depth == 0 || groups.isEmpty { groups.append([row]) } else { groups[groups.count - 1].append(row) }
            }
        }
        // The sort keeps the order of two at the same time. Every time is in UTC, so the text sorts as the time does.
        return groups.sorted { ($0.first?.post.at ?? "") < ($1.first?.post.at ?? "") }.flatMap { $0 }
    }

    /// A thread's replies with the user's new ones, each after what it answers and the answers already there.
    static func adding(
        _ new: [(parent: String, post: ConversationPost)], to replies: [ConversationPost]
    ) -> [(post: ConversationPost, depth: Int)] {
        var out = replies.map { (post: $0, depth: max(Int($0.depth) - 1, 0)) }
        for item in new where !out.contains(where: { $0.post.id == item.post.id }) {
            guard let parent = out.firstIndex(where: { $0.post.id == item.parent }) else {
                out.append((item.post, 0))
                continue
            }
            let depth = out[parent].depth
            let end = out[(parent + 1)...].firstIndex { $0.depth <= depth } ?? out.endIndex
            out.insert((item.post, depth + 1), at: end)
        }
        return out
    }

    // MARK: Words

    /// The line on the post's card: its counts, or what the line opens until they are known.
    func line(_ dest: CrossPostDestination) -> String {
        guard let part = parts.first(where: { $0.place.dest == dest }), let post = part.thread?.post else {
            return "Conversation"
        }
        return Self.count(replyCount(part), "reply", "replies") + " · "
            + Self.count(likeCount(post, dest), "like", "likes")
    }

    private func replyCount(_ part: Part) -> Int { part.thread.map { replyCount($0.post, part.place.dest) } ?? 0 }

    /// A post's answers, with the ones just sent.
    func replyCount(_ post: ConversationPost, _ dest: CrossPostDestination) -> Int {
        Int(post.replies) + sent.filter { $0.dest == dest && $0.parent == post.id }.count
    }

    /// A post's counts. It always says something of the replies, so the line is never empty; the others only when there are any.
    func counts(_ part: Part) -> String {
        guard let post = part.thread?.post else { return "" }
        let word = part.place.dest == .bluesky ? "repost" : "boost"
        let replies = replyCount(part)
        let answered =
            replies > 0 ? Self.count(replies, "reply", "replies") : post.closed ? "No replies" : "No replies yet"
        let rest = [
            (likeCount(post, part.place.dest), "like", "likes"),
            (Int(post.boosts), word, word + "s"),
        ]
        .filter { $0.0 > 0 }.map { Self.count($0.0, $0.1, $0.2) }
        return ([answered] + rest).joined(separator: " · ")
    }

    private static func count(_ n: Int, _ one: String, _ many: String) -> String { "\(n.formatted()) \(n == 1 ? one : many)" }

    /// What is wrong with a network's part, or missing from it. Nil when nothing is.
    func note(_ part: Part) -> Note? {
        let place = part.place
        if !place.elsewhere.isEmpty {
            let server = URL(string: place.elsewhere)?.host() ?? place.elsewhere
            return Note(text: "This post is on \(server), and you are signed in to another server.", action: .open)
        }
        if let error = part.problem {
            switch error.code {
            case "signedOut":
                return Note(text: "Sign in to \(place.name) to see replies.", action: .signIn)
            case "notFound": return Note(text: "This post is no longer on \(place.name).", action: nil)
            default: return Note(text: "\(place.dest.title): \(AppModel.describe(error))", action: .again)
            }
        }
        if part.thread?.signIn == true {
            return Note(text: "Sign in to \(place.name) to like and reply.", action: .signIn)
        }
        return nil
    }

    // MARK: Likes

    private func key(_ post: ConversationPost, _ dest: CrossPostDestination) -> String { "\(dest.rawValue)|\(post.id)" }

    private func like(_ post: ConversationPost, _ dest: CrossPostDestination) -> String {
        likes[key(post, dest)]?.like ?? post.like
    }

    func isLiked(_ post: ConversationPost, _ dest: CrossPostDestination) -> Bool { !like(post, dest).isEmpty }

    func likeCount(_ post: ConversationPost, _ dest: CrossPostDestination) -> Int {
        max(Int(post.likes) + (isLiked(post, dest) ? 1 : 0) - (post.like.isEmpty ? 0 : 1), 0)
    }

    /// Likes a post, or takes the like back. The heart changes at once, and back when the network refuses.
    func toggleLike(_ post: ConversationPost, in place: ConversationPlace) async {
        let key = key(post, place.dest)
        guard liking.insert(key).inserted else { return }
        defer { liking.remove(key) }
        problem = nil
        let was = like(post, place.dest)
        likes[key] = (was.isEmpty ? "sending" : "", Date())
        let out = await app.conversing(place) { [keeper] account, secret in
            await keeper.like(place.dest.rawValue, account: account, secret: secret, id: post.id, like: was)
        }
        guard let error = out.error else {
            likes[key] = (out.value?.like ?? "", Date())
            return
        }
        likes[key] = (was, Date())
        if error.code == "likesNotAllowed" {
            if let i = parts.firstIndex(where: { $0.place == place }) { parts[i].refusedLikes = true }
            problem = "This sign-in is from before Omasiv could like posts. Choose Allow Likes to sign in again."
        } else {
            problem = "\(was.isEmpty ? "The like was not sent" : "The like was not taken back"): \(AppModel.describe(error))"
        }
    }

    // MARK: Replies

    /// The reply to a post, as the user left it, or a new one.
    func draft(to post: ConversationPost, in place: ConversationPlace) -> ReplyDraft {
        let limit = Int(parts.first { $0.place == place }?.thread?.limit ?? 0)
        if let draft = app.replyDrafts.find(place, post.id) {
            if limit > 0 { draft.limit = limit }
            return draft
        }
        let draft = ReplyDraft(place: place, to: post, limit: limit, key: keeper.replyKey())
        app.replyDrafts.add(draft)
        return draft
    }

    /// Whether the user began a reply to a post and has not sent it.
    func hasDraft(to post: ConversationPost, in place: ConversationPlace) -> Bool {
        app.replyDrafts.find(place, post.id)?.hasContent == true
    }

    func discardDraft(to post: ConversationPost, in place: ConversationPlace) {
        if let draft = app.replyDrafts.find(place, post.id), !draft.isSending { app.replyDrafts.remove(draft) }
    }

    /// Sends a reply and puts it in the list. False when it is not sent, and the draft says why.
    func send(_ draft: ReplyDraft) async -> Bool {
        guard !draft.isSending, draft.hasContent else { return false }
        draft.isSending = true
        draft.problem = nil
        defer { draft.isSending = false }
        // Its key must be on the device before the network has the reply, or a try after a crash would make a second one.
        app.replyDrafts.save(draft)
        let (place, text, pictures) = (draft.place, draft.text.trimmed, draft.pictures)
        guard let uploads = await app.replyDrafts.uploads(pictures) else {
            draft.problem = "A picture can't be read any more. Remove it and add it again."
            return false
        }
        var out = PostOutcome<ConversationSent>(value: nil, error: nil)
        await AppModel.finishingInBackground {
            out = await app.conversing(place) { [keeper] account, secret in
                await keeper.reply(
                    place.dest.rawValue, account: account, secret: secret, id: draft.to.id, text: text, key: draft.key,
                    unanswered: draft.unanswered, pictures: uploads)
            }
        }
        guard out.error == nil, let done = out.value else {
            if out.value?.unanswered == true {
                (draft.unanswered, draft.unansweredPictures) = (text, pictures)
                draft.problem = "\(place.dest.title) did not answer, so the reply may be out. Send again: it is not sent twice."
                app.replyDrafts.save(draft)
            } else {
                draft.problem = out.error.map(AppModel.describe) ?? "The reply was not sent."
            }
            return false
        }
        sent.append(Sent(dest: place.dest, parent: draft.to.id, post: done.post, at: Date()))
        arrange()
        if done.earlier, text != draft.unanswered || pictures != draft.unansweredPictures {
            (draft.unanswered, draft.unansweredPictures) = ("", [])
            draft.key = keeper.replyKey()
            draft.problem = "Your first reply had already gone out, so this one was not sent. Send it too, or cancel."
            app.replyDrafts.save(draft)
            return false
        }
        app.replyDrafts.remove(draft)
        return true
    }
}

extension ConversationPost {
    /// A post of a list as its network described it.
    init(_ item: ReaderItem, text: String) {
        let social = item.social
        self.init(
            id: item.ref, url: item.url, name: item.author, handle: social.handle, mention: social.mention,
            at: item.published, text: text, warning: social.warning, visibility: social.visibility, hidden: "",
            like: social.like, likes: social.likes, replies: social.replies, boosts: social.boosts, mine: social.mine,
            closed: social.closed, depth: 0)
    }
}
