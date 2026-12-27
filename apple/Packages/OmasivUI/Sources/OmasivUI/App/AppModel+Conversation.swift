import Foundation
import OmasivKit
import OmasivSync

extension AppModel {
    /// The account that reads and answers a place's post. Nil when it is not on this device.
    func account(of place: ConversationPlace) -> SyncedServiceAccount? {
        place.identity.isEmpty ? nil : crossPostAccount(place.dest, identity: place.identity)
    }

    /// The form that signs in to a place's account. Nil when this build can't sign in there.
    func signInForm(for place: ConversationPlace) -> SettingsForm? {
        guard let service = Service(rawValue: place.dest.rawValue), Service.shown.contains(service) else { return nil }
        return account(of: place).map { .editService($0.id) } ?? .addService(service)
    }

    /// Runs a call with a place's sign-in while nothing else uses the account, and keeps the session it renewed.
    func conversing<T: SessionReply>(
        _ place: ConversationPlace,
        _ call: @MainActor (_ account: String, _ secret: String) async -> PostOutcome<T>
    ) async -> PostOutcome<T> {
        let account = account(of: place)
        return await accountQueue.using(account?.id) {
            guard let account, let saved = await serviceSecret(account) else { return await call("", "") }
            let isBluesky = place.dest == .bluesky
            let out = await call(isBluesky ? saved.username : account.address, saved.token)
            if isBluesky, let now = out.value {
                await keepSession(account, used: saved, metadata: now.account, credentials: now.secret)
            }
            return out
        }
    }

    /// Keeps a session that a call renewed, unless the user has signed in again or out since.
    func keepSession(
        _ account: SyncedServiceAccount, used: GitCredential, metadata: String, credentials secret: String
    ) async {
        guard !metadata.isEmpty, !secret.isEmpty, secret != used.token || metadata != used.username,
            await serviceSecret(account) == used
        else { return }
        var renewed = used
        (renewed.username, renewed.token) = (metadata, secret)
        try? await credentials.save(renewed, key: Service.bluesky.secretKey(account.id))
    }

    /// Runs a call with the Bluesky account and its session, nil without one, while nothing else uses that account.
    func usingBluesky<T>(
        _ call: @MainActor ((account: SyncedServiceAccount, session: (metadata: String, credentials: String))?) async throws
            -> T
    ) async rethrows -> T {
        let account = services.first { $0.service == Service.bluesky.rawValue && !$0.removed }
        return try await accountQueue.using(account?.id) { try await call(await blueskySignIn()) }
    }
}
