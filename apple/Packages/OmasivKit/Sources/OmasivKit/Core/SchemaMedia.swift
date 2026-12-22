import Foundation

/// A media target as the site's schema declares it, with every key (ADR 0202): a folder in the repository, or an object
/// storage bucket.
public struct SchemaMedia: Codable, Equatable, Sendable {
    public var name: String
    /// The repository folder, as "public/images"; "" for object storage.
    public var input: String
    /// The public path prefix, as "/images".
    public var output: String
    /// repo or s3.
    public var storage: String
    /// 0 is the default width.
    public var maxWidth: Int
    public var s3: SchemaS3?
    /// Guessed from the site's folders, not configured.
    public var inferred: Bool

    enum CodingKeys: String, CodingKey { case name, input, output, storage, maxWidth, s3, inferred }

    public init(
        name: String = "", input: String = "", output: String = "", storage: String = "repo", maxWidth: Int = 0,
        s3: SchemaS3? = nil, inferred: Bool = false
    ) {
        self.name = name
        self.input = input
        self.output = output
        self.storage = storage
        self.maxWidth = maxWidth
        self.s3 = s3
        self.inferred = inferred
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        name = try c.decodeIfPresent(String.self, forKey: .name) ?? ""
        input = try c.decodeIfPresent(String.self, forKey: .input) ?? ""
        output = try c.decodeIfPresent(String.self, forKey: .output) ?? ""
        storage = try c.decodeIfPresent(String.self, forKey: .storage) ?? ""
        maxWidth = try c.decodeIfPresent(Int.self, forKey: .maxWidth) ?? 0
        s3 = try c.decodeIfPresent(SchemaS3.self, forKey: .s3)
        inferred = try c.decodeIfPresent(Bool.self, forKey: .inferred) ?? false
    }
}

/// An object storage bucket and where its objects are served from.
public struct SchemaS3: Codable, Equatable, Sendable {
    public var endpoint: String
    public var bucket: String
    public var publicUrl: String
    /// A folder in the bucket; may use {year} and {month}.
    public var prefix: String

    public init(endpoint: String = "", bucket: String = "", publicUrl: String = "", prefix: String = "") {
        self.endpoint = endpoint
        self.bucket = bucket
        self.publicUrl = publicUrl
        self.prefix = prefix
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        endpoint = try c.decodeIfPresent(String.self, forKey: .endpoint) ?? ""
        bucket = try c.decodeIfPresent(String.self, forKey: .bucket) ?? ""
        publicUrl = try c.decodeIfPresent(String.self, forKey: .publicUrl) ?? ""
        prefix = try c.decodeIfPresent(String.self, forKey: .prefix) ?? ""
    }

    enum CodingKeys: String, CodingKey { case endpoint, bucket, publicUrl, prefix }
}

/// The Media page's start: where the schema comes from, the reply to send back as opened, the targets, and the width
/// pictures are made at when a target sets none.
public struct MediaSchemaInfo: Equatable, Sendable {
    public let source: String
    public let opened: String
    public let media: [SchemaMedia]
    public let defaultMaxWidth: Int

    public init(source: String, opened: String, media: [SchemaMedia], defaultMaxWidth: Int) {
        self.source = source
        self.opened = opened
        self.media = media
        self.defaultMaxWidth = defaultMaxWidth
    }
}
