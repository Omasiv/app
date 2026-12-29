import Foundation

/// How this build was distributed (ADR 0101). A sandboxed build (the Mac App Store) cannot start the user's
/// programs, so features that need one check this first.
public enum AppDistribution {
    /// True when the process runs in the App Sandbox. The system sets APP_SANDBOX_CONTAINER_ID only for sandboxed processes.
    public static var isSandboxed: Bool {
        ProcessInfo.processInfo.environment["APP_SANDBOX_CONTAINER_ID"] != nil
    }
}
