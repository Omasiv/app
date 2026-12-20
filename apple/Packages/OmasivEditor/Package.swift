// swift-tools-version: 6.4
import PackageDescription

// A Markdown editor for the Mac, the iPad and the iPhone (ADR 0136). It knows nothing about notes, posts or where they are kept.
let package = Package(
    name: "OmasivEditor",
    platforms: [.macOS(.v14), .iOS(.v17)],
    products: [.library(name: "OmasivEditor", targets: ["OmasivEditor"])],
    targets: [
        .target(name: "OmasivEditor"),
        .testTarget(name: "OmasivEditorTests", dependencies: ["OmasivEditor"]),
    ]
)
