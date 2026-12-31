import Foundation
import OmasivCore

/// Reads what people answered to a post, and likes and answers it (ADR 0254): the core, or a stand-in for tests.
///
/// network is "bluesky" or "fediverse". account and secret are a Bluesky session's metadata and credentials, or a fediverse
/// server's address and token. "" reads without a sign-in, which only Bluesky allows. The value also comes with an error,
/// for the session in it.
public protocol ConversationKeeper: Sendable {
    func conversation(_ network: String, account: String, secret: String, id: String) async -> PostOutcome<Conversation>
    /// Likes a post, or takes `like` back when it is not "".
    func like(
        _ network: String, account: String, secret: String, id: String, like: String
    ) async -> PostOutcome<ConversationLiked>
    /// - Parameters:
    ///   - key: the reply's own, from `replyKey`. Sending with the same key again makes no second reply.
    ///   - unanswered: the text of an earlier try that got no answer.
    ///   - pictures: at most four, each as small as the network wants it. They can go without a text.
    func reply(
        _ network: String, account: String, secret: String, id: String, text: String, key: String, unanswered: String,
        pictures: [ReplyUpload]
    ) async -> PostOutcome<ConversationSent>
    func replyKey() -> String
}

/// A picture that goes with a reply, and what it shows.
public struct ReplyUpload: Equatable, Sendable {
    public let data: Data
    public let about: String

    public init(data: Data, about: String) {
        self.data = data
        self.about = about
    }
}

/// An answer that carries the Bluesky session as it is after the call.
public protocol SessionReply {
    var account: String { get }
    var secret: String { get }
}

extension Conversation: SessionReply {}
extension ConversationLiked: SessionReply {}
extension ConversationSent: SessionReply {}

extension SiteClient: ConversationKeeper {
    public nonisolated func conversation(
        _ network: String, account: String, secret: String, id: String
    ) async -> PostOutcome<Conversation> {
        await Task.detached {
            CoreReply.outcome(Conversation.self, from: BridgeConversationRead(network, account, secret, id))
        }.value
    }

    public nonisolated func like(
        _ network: String, account: String, secret: String, id: String, like: String
    ) async -> PostOutcome<ConversationLiked> {
        await Task.detached {
            CoreReply.outcome(ConversationLiked.self, from: BridgeConversationLike(network, account, secret, id, like))
        }.value
    }

    public nonisolated func reply(
        _ network: String, account: String, secret: String, id: String, text: String, key: String, unanswered: String,
        pictures: [ReplyUpload]
    ) async -> PostOutcome<ConversationSent> {
        await Task.detached {
            var files: [URL] = []
            defer { for file in files { try? FileManager.default.removeItem(at: file.deletingLastPathComponent()) } }
            do {
                var folder = ""
                var named: [ConversationPicture] = []
                for picture in pictures {
                    let (uploads, file) = try Self.uploadFile(picture.data, name: "picture")
                    files.append(file)
                    folder = uploads.path
                    named.append(ConversationPicture(file: file.path, about: picture.about))
                }
                let list = named.isEmpty ? "" : String(decoding: try JSONEncoder().encode(named), as: UTF8.self)
                return CoreReply.outcome(
                    ConversationSent.self,
                    from: BridgeConversationReply(network, account, secret, id, text, key, unanswered, folder, list))
            } catch {
                return PostOutcome(value: nil, error: OmasivError(code: "internal", message: error.localizedDescription))
            }
        }.value
    }

    public nonisolated func replyKey() -> String { BridgeConversationKey()?.value ?? "" }
}
