import Foundation
import Observation
import OmasivKit
import OmasivSync

/// A picture of a reply that is not sent yet. Its file is with the draft on this device.
struct ReplyPicture: Codable, Equatable, Identifiable {
    var id = UUID().uuidString
    /// What it shows, for people who can't see it.
    var about = ""
}

/// A reply that is being written. It stays on this device until it is sent or discarded (ADR 0278).
@MainActor @Observable
final class ReplyDraft: Identifiable {
    /// The most pictures that both networks take.
    static let mostPictures = 4

    let id: String
    let place: ConversationPlace
    let to: ConversationPost
    /// 0 when the network's is not known.
    var limit: Int
    /// What the text starts with: the writer's name on the fediverse, whose servers tell only people who are named.
    let start: String
    var text: String
    var pictures: [ReplyPicture] = []
    /// Stays with the text until it is sent, so that no try makes a second reply.
    var key: String
    /// The text and the pictures of a try that got no answer, which may be out.
    var unanswered = ""
    var unansweredPictures: [ReplyPicture] = []
    var isSending = false
    var problem: String?

    init(place: ConversationPlace, to: ConversationPost, limit: Int, key: String, id: String = UUID().uuidString) {
        self.id = id
        self.place = place
        self.to = to
        self.limit = limit
        self.key = key
        start = to.mention.isEmpty ? "" : to.mention + " "
        text = start
    }

    /// A name alone is not a reply. A picture is.
    var hasContent: Bool { !pictures.isEmpty || !text.trimmed.isEmpty && text.trimmed != start.trimmed }

    /// Who sees the reply. "" where everyone does.
    var audience: String {
        switch to.visibility {
        case "unlisted": "Anyone can see it, but it is not in public lists."
        case "private": "Only your followers and the people it names see it."
        case "direct": "Only the people it names see it."
        default: ""
        }
    }
}

/// The replies that are written and not sent: a file for each, and one for each of its pictures.
@MainActor @Observable
final class ReplyDrafts {
    private struct Saved: Codable {
        let id, network, post, url, identity, elsewhere: String
        let to: ConversationPost
        let limit: Int
        let text: String
        let pictures: [ReplyPicture]
        let key, unanswered: String
        let unansweredPictures: [ReplyPicture]
    }

    @ObservationIgnored private let folder: URL
    private var all: [String: ReplyDraft] = [:]

    init(folder: URL) {
        self.folder = folder
        let files = (try? FileManager.default.contentsOfDirectory(at: folder, includingPropertiesForKeys: nil)) ?? []
        for file in files where file.pathExtension == "json" {
            // One that can't be read is left where it is.
            guard let saved = try? JSONDecoder().decode(Saved.self, from: Data(contentsOf: file)),
                let dest = CrossPostDestination(rawValue: saved.network)
            else { continue }
            var place = ConversationPlace(dest: dest, id: saved.post, url: saved.url, identity: saved.identity)
            place.elsewhere = saved.elsewhere
            let draft = ReplyDraft(place: place, to: saved.to, limit: saved.limit, key: saved.key, id: saved.id)
            (draft.text, draft.pictures) = (saved.text, saved.pictures)
            (draft.unanswered, draft.unansweredPictures) = (saved.unanswered, saved.unansweredPictures)
            all[Self.key(place, saved.to.id)] = draft
        }
    }

    /// Another account's reply to the same post is another draft.
    private static func key(_ place: ConversationPlace, _ post: String) -> String {
        "\(place.dest.rawValue)|\(place.identity)|\(post)"
    }

    private func file(_ draft: ReplyDraft) -> URL { folder.appendingPathComponent(draft.id + ".json") }
    private nonisolated static func file(_ picture: ReplyPicture, in folder: URL) -> URL {
        folder.appendingPathComponent(picture.id + ".picture")
    }
    func file(_ picture: ReplyPicture) -> URL { Self.file(picture, in: folder) }

    func find(_ place: ConversationPlace, _ post: String) -> ReplyDraft? { all[Self.key(place, post)] }

    func add(_ draft: ReplyDraft) { all[Self.key(draft.place, draft.to.id)] = draft }

    /// Keeps a draft as it is now. One with nothing in it has no file, and one that was sent gets none again.
    func save(_ draft: ReplyDraft) {
        guard find(draft.place, draft.to.id) === draft else { return }
        guard draft.hasContent else {
            try? FileManager.default.removeItem(at: file(draft))
            return
        }
        let place = draft.place
        let saved = Saved(
            id: draft.id, network: place.dest.rawValue, post: place.id, url: place.url, identity: place.identity,
            elsewhere: place.elsewhere, to: draft.to, limit: draft.limit, text: draft.text, pictures: draft.pictures,
            key: draft.key, unanswered: draft.unanswered, unansweredPictures: draft.unansweredPictures)
        do {
            try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
            try JSONEncoder().encode(saved).write(to: file(draft), options: .atomic)
        } catch {
            draft.problem = "This reply can't be kept on this device: \(error.localizedDescription)"
        }
    }

    func remove(_ draft: ReplyDraft) {
        all[Self.key(draft.place, draft.to.id)] = nil
        try? FileManager.default.removeItem(at: file(draft))
        for picture in draft.pictures { try? FileManager.default.removeItem(at: file(picture)) }
    }

    /// The replies an account began go with it.
    func forget(identity: String) {
        for draft in all.values where draft.place.identity == identity { remove(draft) }
    }

    // MARK: Pictures

    /// Adds a picture as the network takes it.
    func attach(_ data: Data, to draft: ReplyDraft) async {
        let dest = draft.place.dest
        guard let ready = await Task.detached(operation: { ReplyPictures.prepared(data, for: dest) }).value else {
            draft.problem = "This file is not a picture that can be sent."
            return
        }
        // Several can be chosen while one is made ready.
        guard draft.pictures.count < ReplyDraft.mostPictures else { return }
        let picture = ReplyPicture()
        do {
            try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
            try ready.write(to: file(picture), options: .atomic)
        } catch {
            draft.problem = "The picture can't be kept on this device: \(error.localizedDescription)"
            return
        }
        draft.problem = nil
        draft.pictures.append(picture)
        save(draft)
    }

    func detach(_ picture: ReplyPicture, from draft: ReplyDraft) {
        draft.pictures.removeAll { $0.id == picture.id }
        try? FileManager.default.removeItem(at: file(picture))
        save(draft)
    }

    /// The pictures' bytes, or nil when one is gone.
    func uploads(_ pictures: [ReplyPicture]) async -> [ReplyUpload]? {
        let folder = folder
        return await Task.detached {
            var out: [ReplyUpload] = []
            for picture in pictures {
                guard let data = try? Data(contentsOf: Self.file(picture, in: folder)) else { return nil }
                out.append(ReplyUpload(data: data, about: picture.about.trimmed))
            }
            return out
        }.value
    }
}
