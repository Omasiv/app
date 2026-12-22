import Foundation

/// A collection as the site's schema declares it, with every key, for the collections editor (ADR 0201). What is read
/// is written back as it was, so a save changes only what the editor changed.
public struct SchemaCollection: Codable, Equatable, Sendable {
    public var name: String
    public var label: String
    public var icon: String
    public var path: String
    public var filename: String
    public var url: String
    /// Set when the site names no page address but one could be worked out; never written.
    public var urlGuess: String
    /// yaml-frontmatter, toml-frontmatter or json-frontmatter.
    public var format: String
    public var fields: [SchemaField]
    /// How the entry list looks; nil is the default list.
    public var view: SchemaListView?

    enum CodingKeys: String, CodingKey { case name, label, icon, path, filename, url, urlGuess, format, fields, view }

    public init(
        name: String = "", label: String = "", icon: String = "", path: String = "", filename: String = "{slug}.md",
        url: String = "", urlGuess: String = "", format: String = "yaml-frontmatter", fields: [SchemaField] = [],
        view: SchemaListView? = nil
    ) {
        self.name = name
        self.label = label
        self.icon = icon
        self.path = path
        self.filename = filename
        self.url = url
        self.urlGuess = urlGuess
        self.format = format
        self.fields = fields
        self.view = view
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        name = try c.decodeIfPresent(String.self, forKey: .name) ?? ""
        label = try c.decodeIfPresent(String.self, forKey: .label) ?? ""
        icon = try c.decodeIfPresent(String.self, forKey: .icon) ?? ""
        path = try c.decodeIfPresent(String.self, forKey: .path) ?? ""
        filename = try c.decodeIfPresent(String.self, forKey: .filename) ?? ""
        url = try c.decodeIfPresent(String.self, forKey: .url) ?? ""
        urlGuess = try c.decodeIfPresent(String.self, forKey: .urlGuess) ?? ""
        format = try c.decodeIfPresent(String.self, forKey: .format) ?? ""
        fields = try c.decodeIfPresent([SchemaField].self, forKey: .fields) ?? []
        view = try c.decodeIfPresent(SchemaListView.self, forKey: .view)
    }
}

/// The entry list's columns, sorting, search and opening order.
public struct SchemaListView: Codable, Equatable, Sendable {
    /// Nothing set: the default list, which is no view at all.
    public var isEmpty: Bool { fields.isEmpty && sort.isEmpty && search.isEmpty && defaultOrder == nil }

    public var fields: [String]
    public var sort: [String]
    public var search: [String]
    public var defaultOrder: SchemaListDefault?

    enum CodingKeys: String, CodingKey {
        case fields, sort, search
        case defaultOrder = "default"
    }

    public init(fields: [String] = [], sort: [String] = [], search: [String] = [], defaultOrder: SchemaListDefault? = nil) {
        self.fields = fields
        self.sort = sort
        self.search = search
        self.defaultOrder = defaultOrder
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        fields = try c.decodeIfPresent([String].self, forKey: .fields) ?? []
        sort = try c.decodeIfPresent([String].self, forKey: .sort) ?? []
        search = try c.decodeIfPresent([String].self, forKey: .search) ?? []
        defaultOrder = try c.decodeIfPresent(SchemaListDefault.self, forKey: .defaultOrder)
    }
}

/// The order a list opens in: a column, and asc or desc.
public struct SchemaListDefault: Codable, Equatable, Sendable {
    public var sort: String
    public var order: String

    public init(sort: String = "", order: String = "") {
        self.sort = sort
        self.order = order
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        sort = try c.decodeIfPresent(String.self, forKey: .sort) ?? ""
        order = try c.decodeIfPresent(String.self, forKey: .order) ?? ""
    }

    enum CodingKeys: String, CodingKey { case sort, order }
}

/// One field of a collection, with its type's options and its rules (ADR 0033).
public struct SchemaField: Codable, Equatable, Sendable {
    public var name: String
    public var label: String
    /// string, text, markdown, number, boolean, date, datetime, select, list, image, object, raw, relation or ref.
    public var type: String
    public var required: Bool
    public var min: Double?
    public var max: Double?
    public var pattern: String
    /// The pattern may match anywhere in the value.
    public var partial: Bool
    public var unique: Bool
    public var message: String
    public var options: [String]
    /// A list's item type.
    public var of: String
    /// An object's fields, or a list of objects' item fields.
    public var fields: [SchemaField]
    public var media: String
    /// A relation's collection.
    public var to: String
    /// A reference's data file, and the top-level key that holds its records.
    public var file: String
    public var key: String

    enum CodingKeys: String, CodingKey {
        case name, label, type, required, min, max, pattern, partial, unique, message, options, of, fields, media, to, file,
            key
    }

    public init(
        name: String = "", label: String = "", type: String = "string", required: Bool = false, min: Double? = nil,
        max: Double? = nil, pattern: String = "", partial: Bool = false, unique: Bool = false, message: String = "",
        options: [String] = [], of: String = "", fields: [SchemaField] = [], media: String = "", to: String = "",
        file: String = "", key: String = ""
    ) {
        self.name = name
        self.label = label
        self.type = type
        self.required = required
        self.min = min
        self.max = max
        self.pattern = pattern
        self.partial = partial
        self.unique = unique
        self.message = message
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
        name = try c.decodeIfPresent(String.self, forKey: .name) ?? ""
        label = try c.decodeIfPresent(String.self, forKey: .label) ?? ""
        type = try c.decodeIfPresent(String.self, forKey: .type) ?? ""
        required = try c.decodeIfPresent(Bool.self, forKey: .required) ?? false
        min = try c.decodeIfPresent(Double.self, forKey: .min)
        max = try c.decodeIfPresent(Double.self, forKey: .max)
        pattern = try c.decodeIfPresent(String.self, forKey: .pattern) ?? ""
        partial = try c.decodeIfPresent(Bool.self, forKey: .partial) ?? false
        unique = try c.decodeIfPresent(Bool.self, forKey: .unique) ?? false
        message = try c.decodeIfPresent(String.self, forKey: .message) ?? ""
        options = try c.decodeIfPresent([String].self, forKey: .options) ?? []
        of = try c.decodeIfPresent(String.self, forKey: .of) ?? ""
        fields = try c.decodeIfPresent([SchemaField].self, forKey: .fields) ?? []
        media = try c.decodeIfPresent(String.self, forKey: .media) ?? ""
        to = try c.decodeIfPresent(String.self, forKey: .to) ?? ""
        file = try c.decodeIfPresent(String.self, forKey: .file) ?? ""
        key = try c.decodeIfPresent(String.self, forKey: .key) ?? ""
    }
}

/// The collections editor's start: where the collections come from, the reply to send back as opened, the collections,
/// and the site's media folder names (ADR 0201).
public struct CollectionSchemaInfo: Equatable, Sendable {
    /// omasiv.yml, .pages.yml, decap or inferred.
    public let source: String
    public let opened: String
    public let collections: [SchemaCollection]
    public let media: [String]
    /// The sidebar icons a collection can name, in the order a picker shows them (ADR 0203).
    public let icons: [String]

    public init(
        source: String, opened: String, collections: [SchemaCollection], media: [String], icons: [String] = []
    ) {
        self.source = source
        self.opened = opened
        self.collections = collections
        self.media = media
        self.icons = icons
    }
}

/// One collection of an edited list: the name it had when opened ("" for a new one), and what it is now.
public struct CollectionEdit: Encodable, Equatable, Sendable {
    public var from: String
    public var collection: SchemaCollection

    public init(from: String, collection: SchemaCollection) {
        self.from = from
        self.collection = collection
    }
}
