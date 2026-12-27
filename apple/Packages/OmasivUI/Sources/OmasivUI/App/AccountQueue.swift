import Foundation

/// Lets one call at a time use an account (ADR 0254). A Bluesky session renews only once, so two calls that renew it at the
/// same moment would sign the account out.
@MainActor
final class AccountQueue {
    private var busy: Set<UUID> = []
    private var waiting: [UUID: [CheckedContinuation<Void, Never>]] = [:]

    /// Runs a call when no other uses the account. The call must not use the same account here again: it would wait for
    /// itself. No account waits for nothing.
    func using<T>(_ account: UUID?, _ call: @MainActor () async throws -> T) async rethrows -> T {
        guard let account else { return try await call() }
        if busy.contains(account) {
            await withCheckedContinuation { waiting[account, default: []].append($0) }
        } else {
            busy.insert(account)
        }
        defer { release(account) }
        return try await call()
    }

    /// Hands the account to the next call, still busy, so that no other gets in between.
    private func release(_ account: UUID) {
        guard var queue = waiting[account], !queue.isEmpty else {
            busy.remove(account)
            return
        }
        let next = queue.removeFirst()
        waiting[account] = queue.isEmpty ? nil : queue
        next.resume()
    }
}
