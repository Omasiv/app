import Foundation
import OmasivCore

/// A failed call. Switch on `code`, never on `message` (ADR 0010).
public struct OmasivError: Error, Equatable, Sendable {
    public let code: String
    public let message: String
    public let path: String
    public let ref: String
    public let draft: String
    /// The error's fields as JSON, for the codes that have some, such as the versions of a "conflict".
    public let detail: String

    public init(
        code: String, message: String, path: String = "", ref: String = "", draft: String = "", detail: String = ""
    ) {
        self.code = code
        self.message = message
        self.path = path
        self.ref = ref
        self.draft = draft
        self.detail = detail
    }

    /// The posts that use a file whose deletion was refused for them (ADR 0224).
    public var mediaInUse: [MediaUsage]? {
        guard code == "inUse", let found = try? JSONDecoder().decode(MediaInUseDetail.self, from: Data(detail.utf8))
        else { return nil }
        return found.files.flatMap(\.uses)
    }

    /// The files to choose a version of, each with both versions, when a publish or a sync needs a choice (ADR 0220).
    public var versionsToChoose: [DraftDetail]? {
        let data = Data(detail.utf8)
        switch code {
        case "conflict":
            guard let found = try? JSONDecoder().decode(ConflictDetail.self, from: data) else { return nil }
            return [DraftDetail(draft: draft, paths: found.paths)]
        case "syncConflict":
            return try? JSONDecoder().decode(SyncDetail.self, from: data).drafts
        default:
            return nil
        }
    }
}

/// Turns a bridge reply into a decoded value, or throws its error. The bridge's value is JSON (ADR 0010).
enum CoreReply {
    static func value<T: Decodable>(_ type: T.Type, from reply: BridgeReply?) throws -> T {
        let r = try check(reply)
        return try JSONDecoder().decode(T.self, from: Data(r.value.utf8))
    }

    static func empty(_ reply: BridgeReply?) throws {
        _ = try check(reply)
    }

    /// A reply whose value is set even when it failed, as a post's is: what was made so far, and the error.
    static func outcome<T: Decodable>(_ type: T.Type, from reply: BridgeReply?) -> PostOutcome<T> {
        guard let reply else {
            return PostOutcome(value: nil, error: OmasivError(code: "unknown", message: "the core returned no reply"))
        }
        let value = reply.value.isEmpty ? nil : try? JSONDecoder().decode(T.self, from: Data(reply.value.utf8))
        let error =
            reply.code.isEmpty
            ? nil
            : OmasivError(code: reply.code, message: reply.message, path: reply.path, ref: reply.ref, draft: reply.draft)
        return PostOutcome(value: value, error: error)
    }

    static func check(_ reply: BridgeReply?) throws -> BridgeReply {
        guard let reply else {
            throw OmasivError(code: "unknown", message: "the core returned no reply")
        }
        if !reply.code.isEmpty {
            throw OmasivError(
                code: reply.code, message: reply.message, path: reply.path, ref: reply.ref, draft: reply.draft,
                detail: reply.detailJSON)
        }
        return reply
    }
}

/// What a post made, and its error when a step failed: a post can exist even when linking the entry to it did not.
public struct PostOutcome<T: Sendable>: Sendable {
    public let value: T?
    public let error: OmasivError?

    public init(value: T?, error: OmasivError?) {
        self.value = value
        self.error = error
    }
}
