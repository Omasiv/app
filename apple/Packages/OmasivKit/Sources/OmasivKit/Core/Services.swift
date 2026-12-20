import Foundation
import OmasivCore
import OmasivSync

/// The services a site can use besides git and deploy hosts (ADR 0128). The raw value is what a synced record keeps.
public enum Service: String, CaseIterable, Identifiable, Sendable {
    case bluesky
    case fediverse
    case storage
    case micropub
    case devto

    public var id: String { rawValue }

    /// The name a person sees.
    public var title: String {
        switch self {
        case .bluesky: "Bluesky & Standard.site"
        case .fediverse: "Fediverse"
        case .storage: "Object storage"
        case .micropub: "Micropub"
        case .devto: "dev.to"
        }
    }

    /// Whether the user signs in on the service's own page. The others take a pasted key or token.
    public var usesBrowser: Bool { self == .bluesky || self == .fediverse }

    /// A Bluesky session lasts two weeks at most for an app that cannot keep a secret of its own (ADR 0129).
    public static let blueskySessionLength: TimeInterval = 14 * 24 * 60 * 60

    /// Where the secret of an account is kept.
    public func secretKey(_ account: UUID) -> String {
        self == .bluesky ? GitCredential.key(session: account) : GitCredential.key(service: account)
    }

    /// A failed call in words that name the service.
    func explained(_ error: OmasivError, bucket: String = "") -> OmasivError {
        let refused: String? =
            switch self {
            case .devto: "dev.to refused the key."
            case .micropub: "Micropub refused the token."
            case .storage: "The storage refused the keys for \(bucket)."
            case .bluesky, .fediverse: nil
            }
        switch error.code {
        case "auth", "signedOut":
            return OmasivError(code: error.code, message: refused ?? error.message)
        case "notFound" where self == .storage:
            return OmasivError(code: error.code, message: "The storage has no bucket named \(bucket).")
        case "network" where !usesBrowser:
            return OmasivError(code: error.code, message: "Could not read from \(title): \(error.message)")
        default:
            return error
        }
    }
}

/// What a service's page sent back to the app's own address (ADR 0129).
public struct SignInCallback: Equatable, Sendable {
    /// The app's return address. Its scheme belongs to this app, and Bluesky's client file names it.
    public static let address = "com.omasiv:/oauth/callback"
    public static let scheme = "com.omasiv"

    public static let path = "/oauth/callback"

    public let code: String
    public let state: String
    public let issuer: String
    /// "" when the sign-in was approved, otherwise what the service says went wrong, e.g. "access_denied".
    public let error: String

    /// Nil when the address is not the app's.
    public init?(_ url: URL) {
        guard let parts = URLComponents(url: url, resolvingAgainstBaseURL: false),
            Self.isOurs(parts), parts.path == Self.path
        else { return nil }
        func value(_ name: String) -> String { parts.queryItems?.first { $0.name == name }?.value ?? "" }
        code = value("code")
        state = value("state")
        issuer = value("iss")
        error = value("error")
    }

    private static func isOurs(_ parts: URLComponents) -> Bool {
        if parts.scheme?.lowercased() == scheme, (parts.host ?? "").isEmpty { return true }
        #if DEBUG
            // Bluesky's development sign-in comes back to this device (ADR 0156).
            return parts.scheme == "http" && parts.host == "127.0.0.1"
        #else
            return false
        #endif
    }
}

/// Asks the services about accounts, and reads which ones a site names. The app uses `SiteClient`, and tests use a fake.
public protocol ServiceReader: Sendable {
    func micropubSignIn(endpoint: String, token: String) async throws -> MicropubSignedIn
    /// The key's username.
    func devtoSignIn(key: String) async throws -> String
    /// Reads the first page of a bucket's list, and writes nothing.
    func storageTest(
        endpoint: String, region: String, accessKey: String, secret: String, bucket: String
    ) async throws
    /// The accounts the site's settings name. Uses no network, and fails when the site is not on this device.
    func siteServices(_ site: Site) async throws -> SiteServices

    func fediverseBegin(server: String, redirect: String) async throws -> FediverseSignInStart
    /// - Parameter state: what the browser came back with, or "" when the user pasted the code.
    func fediverseFinish(
        _ start: FediverseSignInStart, redirect: String, state: String, code: String
    ) async throws -> FediverseSignedIn
    func blueskyBegin(handle: String, redirect: String) async throws -> BlueskySignInStart
    func blueskyFinish(_ start: BlueskySignInStart, callback: SignInCallback) async throws -> BlueskySignedIn
}

extension SiteClient: ServiceReader {
    public nonisolated func micropubSignIn(endpoint: String, token: String) async throws -> MicropubSignedIn {
        try await Self.asking(.micropub) {
            try CoreReply.value(MicropubSignedIn.self, from: BridgeMicropubSignIn(endpoint, token))
        }
    }

    public nonisolated func devtoSignIn(key: String) async throws -> String {
        try await Self.asking(.devto) {
            try CoreReply.value(DevtoSignedIn.self, from: BridgeDevtoSignIn(key)).account
        }
    }

    public nonisolated func storageTest(
        endpoint: String, region: String, accessKey: String, secret: String, bucket: String
    ) async throws {
        try await Self.asking(.storage, bucket: bucket) {
            try CoreReply.empty(BridgeStorageTest(endpoint, region, accessKey, secret, bucket))
        }
    }

    public nonisolated func siteServices(_ site: Site) async throws -> SiteServices {
        let dir = folder(for: site).path
        return try await Task.detached {
            try CoreReply.value(SiteServices.self, from: BridgeSiteServices(dir, site.branch, site.prefix))
        }.value
    }

    public nonisolated func fediverseBegin(server: String, redirect: String) async throws -> FediverseSignInStart {
        try await Self.asking(.fediverse) {
            try CoreReply.value(FediverseSignInStart.self, from: BridgeFediverseBeginSignIn(server, redirect))
        }
    }

    public nonisolated func fediverseFinish(
        _ start: FediverseSignInStart, redirect: String, state: String, code: String
    ) async throws -> FediverseSignedIn {
        try await Self.asking(.fediverse) {
            try CoreReply.value(
                FediverseSignedIn.self,
                from: BridgeFediverseFinishSignIn(
                    start.instance, start.clientID, start.clientSecret, redirect, start.verifier, start.state, state,
                    code))
        }
    }

    public nonisolated func blueskyBegin(handle: String, redirect: String) async throws -> BlueskySignInStart {
        try await Self.asking(.bluesky) {
            try CoreReply.value(BlueskySignInStart.self, from: BridgeBlueskyBeginSignIn(handle, redirect))
        }
    }

    public nonisolated func blueskyFinish(
        _ start: BlueskySignInStart, callback: SignInCallback
    ) async throws -> BlueskySignedIn {
        try await Self.asking(.bluesky) {
            try CoreReply.value(
                BlueskySignedIn.self,
                from: BridgeBlueskyFinishSignIn(
                    start.pending, callback.code, callback.state, callback.issuer, callback.error))
        }
    }

    private nonisolated static func asking<T: Sendable>(
        _ service: Service, bucket: String = "", _ call: @escaping @Sendable () throws -> T
    ) async throws -> T {
        do {
            return try await Task.detached { try call() }.value
        } catch let e as OmasivError {
            throw service.explained(e, bucket: bucket)
        }
    }
}
