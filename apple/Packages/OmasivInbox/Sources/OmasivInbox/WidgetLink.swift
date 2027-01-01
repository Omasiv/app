import Foundation

/// Where a tap on a widget or a control leads (ADR 0285). Another app can open such a link too, so it only goes to a place.
public enum WidgetLink: Equatable, Sendable {
    case scratchpad
    case newNote
    /// A draft or a note, by its id in `WidgetSummary`.
    case item(String)
    /// A list of the Reader, by its id.
    case list(String)
    case post(id: String, feed: String, list: String)

    /// The app's bundle identifier, so that a debug build and a release never open each other.
    public static func scheme(_ bundle: Bundle = .main) -> String {
        let group = bundle.object(forInfoDictionaryKey: "OmasivAppGroup") as? String ?? ""
        return group.hasPrefix("group.") ? String(group.dropFirst("group.".count)) : "com.omasiv.app"
    }

    public func url(scheme: String = scheme()) -> URL {
        let (place, values): (String, [(String, String)]) =
            switch self {
            case .scratchpad: ("scratchpad", [])
            case .newNote: ("new-note", [])
            case .item(let id): ("item", [("id", id)])
            case .list(let list): ("reader", [("list", list)])
            case .post(let id, let feed, let list): ("reader", [("list", list), ("feed", feed), ("post", id)])
            }
        var parts = URLComponents()
        (parts.scheme, parts.host) = (scheme, place)
        if !values.isEmpty { parts.queryItems = values.map { URLQueryItem(name: $0.0, value: $0.1) } }
        // All of them are made here from a valid scheme and host.
        return parts.url ?? URL(fileURLWithPath: "/")
    }

    /// Nil for a link that is not one of these.
    public init?(_ url: URL, scheme: String = scheme()) {
        guard url.scheme?.lowercased() == scheme.lowercased(),
            let parts = URLComponents(url: url, resolvingAgainstBaseURL: false)
        else { return nil }
        func value(_ name: String) -> String? {
            parts.queryItems?.first { $0.name == name }?.value.flatMap { $0.isEmpty ? nil : $0 }
        }
        switch parts.host {
        case "scratchpad": self = .scratchpad
        case "new-note": self = .newNote
        case "item":
            guard let id = value("id") else { return nil }
            self = .item(id)
        case "reader":
            guard let list = value("list") else { return nil }
            if let id = value("post"), let feed = value("feed") {
                self = .post(id: id, feed: feed, list: list)
            } else {
                self = .list(list)
            }
        default: return nil
        }
    }

    /// What the app does with the place of a control. The system runs a control's intent in the app, and the intent is also
    /// built into the extension, which has no app model.
    @MainActor public static var open: (WidgetLink) -> Void = { _ in }
}
