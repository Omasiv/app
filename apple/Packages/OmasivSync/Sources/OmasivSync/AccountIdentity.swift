import Foundation

/// An account's id, derived from its host and username (ADR 0125). The same sign-in has the same id on every device, and
/// signing out and in again gives the same id.
public enum AccountIdentity {
    /// The namespace of every account id. A fixed random UUID, chosen once: changing it changes every id.
    static let namespace = UUID(uuidString: "B27D9C41-5E06-4F8A-8D13-7C94E2A6F035")!

    public static func id(host: String, username: String) -> UUID {
        SiteIdentity.uuidV5(
            namespace: namespace, name: Data("\(host.lowercased())\n\(username.lowercased())".utf8))
    }
}
