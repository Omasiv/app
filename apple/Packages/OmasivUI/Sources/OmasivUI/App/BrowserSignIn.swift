import AuthenticationServices
import Foundation
import OmasivKit
import os

/// Opens a service's sign-in page and returns the address it came back with (ADR 0129). Closing the page throws
/// `CancellationError`.
@MainActor
protocol BrowserSignIn {
    /// - Parameter privately: whether the page starts without the browser's cookies, so that it does not give back the
    ///   account that is signed in there.
    func open(_ url: URL, privately: Bool) async throws -> URL
}

/// Apple's sign-in sheet. It comes back to the app itself, so nothing listens on the device.
@MainActor
final class SystemBrowserSignIn: NSObject, BrowserSignIn, ASWebAuthenticationPresentationContextProviding {
    private var session: ASWebAuthenticationSession?

    func open(_ url: URL, privately: Bool) async throws -> URL {
        try Task.checkCancellation()
        defer { session = nil }
        // Starting can fail, and the session can be cancelled, with or without a call to its handler. The caller is
        // resumed once, by the first of them.
        let waiting = OSAllocatedUnfairLock<CheckedContinuation<URL, Error>?>(initialState: nil)
        let finish: @Sendable (Result<URL, Error>) -> Void = { result in
            let caller = waiting.withLock { held in
                defer { held = nil }
                return held
            }
            caller?.resume(with: result)
        }
        return try await withTaskCancellationHandler {
            try await withCheckedThrowingContinuation { continuation in
                waiting.withLock { $0 = continuation }
                let session = ASWebAuthenticationSession(url: url, callbackURLScheme: SignInCallback.scheme) {
                    @Sendable address, error in
                    finish(address.map(Result.success) ?? .failure(Self.problem(error)))
                }
                session.presentationContextProvider = self
                session.prefersEphemeralWebBrowserSession = privately
                self.session = session
                if !session.start() { finish(.failure(Self.problem(nil))) }
            }
        } onCancel: {
            // On the main actor, so after the session has started: `open` does not give way before that.
            Task { @MainActor in
                self.session?.cancel()
                finish(.failure(CancellationError()))
            }
        }
    }

    private nonisolated static func problem(_ error: Error?) -> Error {
        if (error as? ASWebAuthenticationSessionError)?.code == .canceledLogin { return CancellationError() }
        return OmasivError(code: "unknown", message: "The sign-in page could not be opened.")
    }

    func presentationAnchor(for session: ASWebAuthenticationSession) -> ASPresentationAnchor {
        #if os(macOS)
            return NSApp.keyWindow ?? NSApp.mainWindow ?? NSApp.windows.first ?? ASPresentationAnchor()
        #else
            let scenes = UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }
            let scene = scenes.first { $0.activationState == .foregroundActive } ?? scenes.first
            return scene?.keyWindow ?? scene.map { ASPresentationAnchor(windowScene: $0) } ?? ASPresentationAnchor()
        #endif
    }
}
