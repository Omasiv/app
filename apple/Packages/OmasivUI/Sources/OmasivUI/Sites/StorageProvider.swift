import Foundation

/// The object storages whose address the form can fill in.
enum StorageProvider: String, CaseIterable, Identifiable {
    case r2, s3, b2, wasabi, other

    var id: String { rawValue }

    var title: String {
        switch self {
        case .r2: "Cloudflare R2"
        case .s3: "Amazon S3"
        case .b2: "Backblaze B2"
        case .wasabi: "Wasabi"
        case .other: "Other"
        }
    }

    var endpoint: String {
        switch self {
        case .r2: "https://<account>.r2.cloudflarestorage.com"
        case .s3: "https://s3.us-east-1.amazonaws.com"
        case .b2: "https://s3.us-west-004.backblazeb2.com"
        case .wasabi: "https://s3.us-east-1.wasabisys.com"
        case .other: ""
        }
    }

    var region: String {
        switch self {
        case .r2: "auto"
        case .s3, .wasabi: "us-east-1"
        case .b2: "us-west-004"
        case .other: ""
        }
    }

    private var domain: String? {
        switch self {
        case .r2: ".r2.cloudflarestorage.com"
        case .s3: ".amazonaws.com"
        case .b2: ".backblazeb2.com"
        case .wasabi: ".wasabisys.com"
        case .other: nil
        }
    }

    /// The provider an endpoint belongs to.
    init(endpoint: String) {
        let host = URL(string: endpoint)?.host?.lowercased() ?? ""
        self = Self.allCases.first { $0.domain.map(host.hasSuffix) ?? false } ?? .other
    }
}
