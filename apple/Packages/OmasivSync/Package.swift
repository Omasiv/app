// swift-tools-version: 6.4
// Syncs the device's accounts and sites through iCloud, and its sign-in tokens through iCloud Keychain (ADR 0099).
// A standalone package: Foundation and Security only, no screens, so any target can use it.
import PackageDescription

let package = Package(
    name: "OmasivSync",
    platforms: [.macOS(.v14), .iOS(.v17)],
    products: [.library(name: "OmasivSync", targets: ["OmasivSync"])],
    targets: [
        .target(name: "OmasivSync"),
        .testTarget(name: "OmasivSyncTests", dependencies: ["OmasivSync"]),
    ]
)
