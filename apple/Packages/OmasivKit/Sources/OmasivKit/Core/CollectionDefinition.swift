import Foundation

/// A collection as the site's schema declares it, with its fields: the part of `CollectionDefinitions` the editor reads
/// (ADR 0179). Other keys are left out.
public struct CollectionDefinition: Decodable, Equatable, Sendable {
    public let name: String
    public let label: String
    public let fields: [FieldDefinition]

    enum CodingKeys: String, CodingKey { case name, label, fields }

    public init(name: String, label: String = "", fields: [FieldDefinition]) {
        self.name = name
        self.label = label
        self.fields = fields
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        name = try c.decode(String.self, forKey: .name)
        label = try c.decodeIfPresent(String.self, forKey: .label) ?? ""
        fields = try c.decodeIfPresent([FieldDefinition].self, forKey: .fields) ?? []
    }
}

/// One field of a collection.
public struct FieldDefinition: Decodable, Equatable, Sendable {
    public let name: String
    public let label: String
    /// string, text, markdown, number, boolean, date, datetime, select, list, image, object, raw, relation or ref.
    public let type: String
    public let required: Bool
    public let options: [String]
    /// A list's item type.
    public let of: String
    /// An object's fields, or a list of objects' item fields.
    public let fields: [FieldDefinition]
    /// The media target new pictures go to, for a picture or the text; empty for the site's first.
    public let media: String
    /// A relation's collection.
    public let to: String
    /// A reference's data file, and the top-level key that holds its records.
    public let file: String
    public let key: String

    enum CodingKeys: String, CodingKey { case name, label, type, required, options, of, fields, media, to, file, key }

    public init(
        name: String, label: String = "", type: String, required: Bool = false, options: [String] = [], of: String = "",
        fields: [FieldDefinition] = [], media: String = "", to: String = "", file: String = "", key: String = ""
    ) {
        self.name = name
        self.label = label
        self.type = type
        self.required = required
        self.options = options
        self.of = of
        self.fields = fields
        self.media = media
        self.to = to
        self.file = file
        self.key = key
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        name = try c.decode(String.self, forKey: .name)
        label = try c.decodeIfPresent(String.self, forKey: .label) ?? ""
        media = try c.decodeIfPresent(String.self, forKey: .media) ?? ""
        to = try c.decodeIfPresent(String.self, forKey: .to) ?? ""
        file = try c.decodeIfPresent(String.self, forKey: .file) ?? ""
        key = try c.decodeIfPresent(String.self, forKey: .key) ?? ""
        type = try c.decodeIfPresent(String.self, forKey: .type) ?? "raw"
        required = try c.decodeIfPresent(Bool.self, forKey: .required) ?? false
        options = try c.decodeIfPresent([String].self, forKey: .options) ?? []
        of = try c.decodeIfPresent(String.self, forKey: .of) ?? ""
        fields = try c.decodeIfPresent([FieldDefinition].self, forKey: .fields) ?? []
    }
}
