import Foundation
import OmasivKit

/// Services that know some keys. What they do not know is refused.
actor FakeServices: ServiceReader {
    /// dev.to keys and the user each belongs to.
    var devto: [String: String] = [:]
    /// Micropub tokens that work.
    var micropub: Set<String> = []
    var sites: [UUID: SiteServices] = [:]
    var storageAnswer: OmasivError?
    /// The fediverse account and the Bluesky account the browser comes back with.
    var acct = "sid"
    var did = "did:plc:aaaaaaaaaaaaaaaaaaaaaaaa"
    var handle = "sid.example"
    /// The servers that refuse the app's own address.
    var refusesRedirect = false
    var beginProblem: OmasivError?
    let gate = Gate()
    private(set) var asked: [String] = []

    init(devto: [String: String] = [:], micropub: Set<String> = [], sites: [UUID: SiteServices] = [:]) {
        self.devto = devto
        self.micropub = micropub
        self.sites = sites
    }

    func set(_ change: @Sendable (isolated FakeServices) -> Void) { change(self) }

    func micropubSignIn(endpoint: String, token: String) async throws -> MicropubSignedIn {
        asked.append("micropub \(endpoint) \(token)")
        _ = await gate.pass()
        guard micropub.contains(token) else {
            throw OmasivError(code: "signedOut", message: "Micropub refused the token.")
        }
        return MicropubSignedIn(endpoint: endpoint, label: URL(string: endpoint)?.host ?? "")
    }

    func devtoSignIn(key: String) async throws -> String {
        asked.append("devto \(key)")
        _ = await gate.pass()
        guard let user = devto[key] else { throw OmasivError(code: "signedOut", message: "dev.to refused the key.") }
        return user
    }

    func storageTest(
        endpoint: String, region: String, accessKey: String, secret: String, bucket: String
    ) async throws {
        asked.append("storage \(endpoint) \(region) \(accessKey) \(secret) \(bucket)")
        if let storageAnswer { throw storageAnswer }
    }

    func siteServices(_ site: Site) async throws -> SiteServices {
        guard let found = sites[site.id] else { throw OmasivError(code: "notFound", message: "no clone") }
        return found
    }

    func fediverseBegin(server: String, redirect: String) async throws -> FediverseSignInStart {
        asked.append("begin \(server) \(redirect)")
        if let beginProblem { throw beginProblem }
        if refusesRedirect, redirect.hasPrefix("com.omasiv:") {
            throw OmasivError(code: "redirectRefused", message: "the server refused the address")
        }
        return FediverseSignInStart(
            instance: "https://social.example", clientID: "id", clientSecret: "cs",
            authorizeURL: "https://social.example/oauth/authorize", verifier: "v", state: "st")
    }

    func fediverseFinish(
        _ start: FediverseSignInStart, redirect: String, state: String, code: String
    ) async throws -> FediverseSignedIn {
        asked.append("finish \(redirect) \(state) \(code)")
        _ = await gate.pass()
        return FediverseSignedIn(
            instance: start.instance, acct: acct, displayName: "", avatar: "", accessToken: "at-\(code)")
    }

    func blueskyBegin(handle: String, redirect: String) async throws -> BlueskySignInStart {
        asked.append("begin \(handle) \(redirect)")
        if let beginProblem { throw beginProblem }
        return BlueskySignInStart(
            handle: handle, did: did, authorizeURL: "https://pds.example/authorize", pending: "pending")
    }

    func blueskyFinish(_ start: BlueskySignInStart, callback: SignInCallback) async throws -> BlueskySignedIn {
        asked.append("finish \(callback.code) \(callback.state) \(callback.issuer)")
        _ = await gate.pass()
        return BlueskySignedIn(did: did, handle: handle, metadata: "meta", credentials: "creds-\(callback.code)")
    }
}
