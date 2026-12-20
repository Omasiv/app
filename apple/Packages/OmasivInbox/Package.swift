// swift-tools-version: 6.4
// The links that other apps share, on their way to the Library (ADR 0139). Foundation only, because the share extension uses
// it too, and the system limits an extension's memory.
import PackageDescription

let package = Package(
    name: "OmasivInbox",
    platforms: [.macOS(.v14), .iOS(.v17)],
    products: [.library(name: "OmasivInbox", targets: ["OmasivInbox"])],
    targets: [
        .target(name: "OmasivInbox"),
        .testTarget(name: "OmasivInboxTests", dependencies: ["OmasivInbox"]),
    ]
)
