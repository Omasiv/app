#if os(macOS)
    import Foundation

    @testable import OmasivKit

    /// Whether a server listens. `nc` refuses some connections that follow each other closely, so one refusal says nothing.
    enum PortCheck {
        static func isOpen(_ address: URL) async throws -> Bool {
            for _ in 0..<5 {
                if LocalPreviewRunner.answers(port: address.port ?? 0) { return true }
                try await Task.sleep(for: .milliseconds(50))
            }
            return false
        }

        /// Waits up to five seconds or so.
        static func isGone(_ address: URL) async throws -> Bool {
            for _ in 0..<25 {
                if try await !isOpen(address) { return true }
                try await Task.sleep(for: .milliseconds(200))
            }
            return false
        }
    }
#endif
