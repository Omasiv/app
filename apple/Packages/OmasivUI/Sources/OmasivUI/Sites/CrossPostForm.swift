import Foundation
import OmasivKit
import OmasivSync

/// A site's cross-post destinations (ADR 0197).
enum CrossPostDestination: String, CaseIterable, Identifiable {
    case bluesky, fediverse, micropub, devto

    var id: String { rawValue }
    var service: Service {
        switch self {
        case .bluesky: .bluesky
        case .fediverse: .fediverse
        case .micropub: .micropub
        case .devto: .devto
        }
    }

    var title: String {
        switch self {
        case .bluesky: "Bluesky"
        case .fediverse: "Fediverse"
        case .micropub: "Micropub"
        case .devto: "dev.to"
        }
    }

    /// What it does, for a destination that is off.
    var blurb: String {
        switch self {
        case .bluesky: "Post a link to Bluesky when you publish"
        case .fediverse: "Post to Mastodon and compatible servers"
        case .micropub: "Post to Micro.blog and other Micropub servers"
        case .devto: "Send articles to dev.to"
        }
    }

    var hasTemplate: Bool { self != .devto }
}

/// A destination's state on the Open web page.
enum CrossPostState: Equatable {
    case on, off, signedOut, fixNeeded

    init(on: Bool, problem: String, hasAccount: Bool) {
        if !problem.isEmpty {
            self = .fixNeeded
        } else if !on {
            self = .off
        } else {
            self = hasAccount ? .on : .signedOut
        }
    }

    var word: String {
        switch self {
        case .on: "On"
        case .off: "Off"
        case .signedOut: "Signed out"
        case .fixNeeded: "Fix needed"
        }
    }
}

/// How a collection posts: the core's "off", "explicit" and "auto".
enum CrossPostMode: String, CaseIterable, Identifiable {
    case off, explicit, auto
    var id: String { rawValue }
    var title: String {
        switch self {
        case .off: "Off"
        case .explicit: "Ask on each publish"
        case .auto: "Automatically"
        }
    }
}

/// One destination's settings, editable, whatever the service. Each service reads and writes the fields it has.
struct CrossPostForm: Equatable {
    struct Collection: Identifiable, Equatable {
        var name: String
        var post = CrossPostMode.off
        var url = ""
        var template = ""
        var linkCard = true
        var visibility = "public"
        var title = false
        var tags = false
        var publish = false
        var cover = false
        var id: String { name }
    }

    /// Who the settings name: a DID, a fediverse account, a Micropub endpoint or a dev.to username. "" when none.
    var identity = ""
    var url = ""
    var key = ""
    var collections: [Collection] = []

    /// A server names its own accounts without itself; the accounts on this device are kept with it.
    private static func fullAccount(_ acct: String, on instance: String) -> String {
        guard !acct.isEmpty, !acct.contains("@"), let host = URL(string: instance)?.host() else { return acct }
        return "\(acct)@\(host)"
    }

    private static func mode(_ raw: String) -> CrossPostMode { CrossPostMode(rawValue: raw) ?? .off }

    init(identity: String = "", url: String = "", key: String = "", collections: [Collection] = []) {
        self.identity = identity
        self.url = url
        self.key = key
        self.collections = collections
    }

    init(_ s: BlueskySettings) {
        self.init(
            identity: s.did, url: s.url, key: s.key,
            collections: s.collections.map {
                Collection(name: $0.name, post: Self.mode($0.post), url: $0.url, template: $0.template, linkCard: $0.linkCard)
            })
    }

    init(_ s: FediverseSettings) {
        self.init(
            identity: Self.fullAccount(s.acct, on: s.instance), url: s.url, key: s.key,
            collections: s.collections.map {
                Collection(
                    name: $0.name, post: Self.mode($0.post), url: $0.url, template: $0.template,
                    visibility: $0.visibility.isEmpty ? "public" : $0.visibility)
            })
    }

    init(_ s: MicropubSettings) {
        self.init(
            identity: s.endpoint, url: s.url, key: s.key,
            collections: s.collections.map {
                Collection(
                    name: $0.name, post: Self.mode($0.post), url: $0.url, template: $0.template, title: $0.title,
                    tags: $0.tags)
            })
    }

    init(_ s: DevtoSettings) {
        self.init(
            identity: s.account, url: s.url, key: s.key,
            collections: s.collections.map {
                Collection(
                    name: $0.name, post: Self.mode($0.post), url: $0.url, tags: $0.tags, publish: $0.publish,
                    cover: $0.cover)
            })
    }

    var bluesky: [BlueskyCollection] {
        collections.map {
            BlueskyCollection(name: $0.name, post: $0.post.rawValue, url: $0.url, template: $0.template, linkCard: $0.linkCard)
        }
    }

    var fediverse: [FediverseCollection] {
        collections.map {
            FediverseCollection(
                name: $0.name, post: $0.post.rawValue, url: $0.url, template: $0.template, visibility: $0.visibility)
        }
    }

    var micropub: [MicropubCollection] {
        collections.map {
            MicropubCollection(
                name: $0.name, post: $0.post.rawValue, url: $0.url, template: $0.template, title: $0.title, tags: $0.tags)
        }
    }

    var devto: [DevtoCollection] {
        collections.map {
            DevtoCollection(
                name: $0.name, post: $0.post.rawValue, url: $0.url, publish: $0.publish, tags: $0.tags, cover: $0.cover)
        }
    }

    /// "2 collections · ask on each publish", for a destination that is on.
    var summary: String {
        let posting = collections.filter { $0.post != .off }
        let auto = posting.filter { $0.post == .auto }.count
        let count = posting.count == 1 ? "1 collection" : "\(posting.count) collections"
        let how =
            auto == 0 ? "ask on each publish" : auto == posting.count ? "posts automatically" : "some automatic"
        return posting.isEmpty ? "No collection posts" : "\(count) · \(how)"
    }

    /// Whether an account names the same one as the settings.
    static func names(_ account: SyncedServiceAccount, _ identity: String, for d: CrossPostDestination) -> Bool {
        switch d {
        case .bluesky, .micropub: account.identity == identity
        case .fediverse, .devto: account.identity.lowercased() == identity.lowercased()
        }
    }
}

/// One destination's status as the core reads it, in the form's terms.
struct CrossPostStatus: Equatable {
    var on: Bool
    var problem: String
    var settings: CrossPostForm
    var suggestion: CrossPostForm

    /// The form to edit: the saved settings, else the suggestion for turning it on.
    var form: CrossPostForm { on ? settings : suggestion }
}
