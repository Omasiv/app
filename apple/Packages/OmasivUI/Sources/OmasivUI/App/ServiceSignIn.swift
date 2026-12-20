import Foundation
import OmasivKit
import OmasivSync
import os

/// One sign-in to Bluesky or to a fediverse server, through the browser (ADR 0129). The codes and the secrets of the
/// exchange stay in memory, and nothing is saved until the account is known.
@MainActor
@Observable
final class ServiceSignIn {
    enum Phase: Equatable {
        case form
        case waiting
        /// The account is known and is being saved. It is too late to cancel.
        case saving
        /// The server refused the app's address. It shows a code, and the user pastes it.
        case code
        case failed(String)
        case done(SyncedServiceAccount)
    }

    /// The address that asks a fediverse server to show the code instead of coming back with it.
    private static let showsCode = "urn:ietf:wg:oauth:2.0:oob"

    private(set) var phase = Phase.form
    /// The page that shows the code.
    private(set) var codePage: URL?
    private(set) var codeProblem: String?
    let service: Service
    /// The account to sign in to again. Nil adds one.
    let again: SyncedServiceAccount?
    private let model: AppModel
    private let browser: any BrowserSignIn
    private var pendingCode: FediverseSignInStart?
    private var task: Task<Void, Never>?
    /// Counts the tries, so that one the user left does not change the screen.
    private var attempt = 0
    private var opensPrivately = false

    init(service: Service, model: AppModel, browser: any BrowserSignIn, again: SyncedServiceAccount? = nil) {
        self.service = service
        self.model = model
        self.browser = browser
        self.again = again
    }

    /// What the form starts with: the handle or the server of the account to sign in to again.
    var startText: String {
        guard let again else { return "" }
        if service == .bluesky { return Self.handle(again.label) }
        return URL(string: again.address)?.host ?? again.address
    }

    /// Opens the service's page for a handle or a server, and keeps the account the user approves.
    @discardableResult
    func start(_ text: String) -> Task<Void, Never> {
        run { [self] in
            let text = text.trimmed
            guard !text.isEmpty else {
                throw OmasivError(code: "invalid", message: service == .bluesky ? "Enter a handle." : "Enter a server.")
            }
            return service == .bluesky ? try await bluesky(Self.handle(text)) : try await fediverse(text)
        }
    }

    /// Finishes with the code the server showed.
    @discardableResult
    func submit(code: String) -> Task<Void, Never> {
        guard let start = pendingCode else { return Task {} }
        guard !code.trimmed.isEmpty else {
            codeProblem = "Enter the code."
            return Task {}
        }
        codeProblem = nil
        return run { [self] in
            try await finishFediverse(start, redirect: Self.showsCode, state: "", code: code.trimmed)
        }
    }

    /// Stops a sign-in. What the service answers after this is not saved. An account that is being saved already stays.
    func cancel() {
        guard phase != .saving else { return }
        attempt += 1
        task?.cancel()
        task = nil
        pendingCode = nil
        codePage = nil
        phase = .form
    }

    private func run(_ work: @escaping @MainActor () async throws -> Phase) -> Task<Void, Never> {
        task?.cancel()
        attempt += 1
        let mine = attempt
        phase = .waiting
        let task = Task {
            let next: Phase
            do {
                next = try await work()
            } catch is CancellationError {
                next = .form
            } catch {
                next = .failed(AppModel.describe(error))
            }
            if mine == attempt { phase = next }
        }
        self.task = task
        return task
    }

    // MARK: - The services

    private func bluesky(_ handle: String) async throws -> Phase {
        defer { browser.stopWaiting() }
        let start = try await model.serviceReader.blueskyBegin(
            handle: handle, redirect: try await browser.blueskyAddress())
        if let again, again.identity != start.did { throw AppModel.differentAccount }
        // Accounts are often on the same server, so any other one counts.
        let callback = try await answer(from: start.authorizeURL) { $0.identity != start.did }
        let got = try await model.serviceReader.blueskyFinish(start, callback: callback)
        try Task.checkCancellation()
        if let again, again.identity != got.did { throw otherAccount() }
        #if DEBUG
            Self.logScope(got.credentials)
        #endif
        phase = .saving
        return .done(
            try await model.keepService(
                .bluesky, identity: got.did, label: "@\(got.handle)", renames: true,
                secret: GitCredential(
                    provider: service.rawValue, username: got.metadata, token: got.credentials,
                    expiresAt: Date().addingTimeInterval(Service.blueskySessionLength))))
    }

    #if DEBUG
        /// What Bluesky allowed, which can be less than what was asked for. Nothing else of the credentials is
        /// logged.
        private static func logScope(_ credentials: String) {
            let fields = try? JSONSerialization.jsonObject(with: Data(credentials.utf8)) as? [String: Any]
            let scope = fields?["Scope"] as? String ?? "unknown"
            Logger(subsystem: "com.omasiv.app", category: "sign-in").notice(
                "Bluesky allowed: \(scope, privacy: .public)")
        }
    #endif

    private func fediverse(_ server: String) async throws -> Phase {
        let start: FediverseSignInStart
        do {
            start = try await model.serviceReader.fediverseBegin(server: server, redirect: SignInCallback.address)
        } catch let e as OmasivError where e.code == "redirectRefused" {
            let start = try await model.serviceReader.fediverseBegin(server: server, redirect: Self.showsCode)
            try Task.checkCancellation()
            codePage = try Self.page(start.authorizeURL)
            pendingCode = start
            return .code
        }
        let callback = try await answer(from: start.authorizeURL) {
            $0.address == start.instance && $0.id != self.again?.id
        }
        return try await finishFediverse(
            start, redirect: SignInCallback.address, state: callback.state, code: callback.code)
    }

    private func finishFediverse(
        _ start: FediverseSignInStart, redirect: String, state: String, code: String
    ) async throws -> Phase {
        let got = try await model.serviceReader.fediverseFinish(start, redirect: redirect, state: state, code: code)
        try Task.checkCancellation()
        // A server gives its own accounts without its name.
        let host = URL(string: got.instance)?.host ?? got.instance
        let name = got.acct.contains("@") ? got.acct : "\(got.acct)@\(host)"
        let identity = name.lowercased()
        if let again, again.identity != identity { throw otherAccount() }
        phase = .saving
        return .done(
            try await model.keepService(
                .fediverse, identity: identity, label: "@\(name)", address: got.instance,
                secret: GitCredential(provider: service.rawValue, username: got.acct, token: got.accessToken)))
    }

    /// The browser gave back an account other than the wanted one, and would again, so the next page opens without it.
    private func otherAccount() -> OmasivError {
        opensPrivately = true
        return OmasivError(
            code: "wrongAccount", message: "That is a different account. Try again to sign in to the right one.")
    }

    /// Opens a page and reads what it came back with. The page opens privately when the browser could give back one of
    /// the accounts that `isOther` says.
    private func answer(
        from address: String, isOther: (SyncedServiceAccount) -> Bool
    ) async throws -> SignInCallback {
        let mine = model.services.filter { $0.service == service.rawValue }
        let address = try await browser.open(
            try Self.page(address), privately: opensPrivately || mine.contains(where: isOther))
        try Task.checkCancellation()
        guard let callback = SignInCallback(address) else { throw Self.notOurs }
        if callback.error == "access_denied" {
            throw OmasivError(code: "auth", message: "The sign-in was declined.")
        }
        if !callback.error.isEmpty {
            throw OmasivError(code: "auth", message: "The service ended the sign-in (\(callback.error)).")
        }
        guard !callback.state.isEmpty, !callback.code.isEmpty else { throw Self.notOurs }
        return callback
    }

    private static let notOurs = OmasivError(
        code: "invalid", message: "The sign-in did not come from this app's request. Start again.")

    private static func page(_ address: String) throws -> URL {
        guard let url = URL(string: address), url.scheme == "https" else {
            throw OmasivError(code: "invalid", message: "The service gave no sign-in page.")
        }
        return url
    }

    private static func handle(_ text: String) -> String { text.hasPrefix("@") ? String(text.dropFirst()) : text }
}
