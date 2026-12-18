// swift-tools-version: 6.4
// The Go core for Apple (ADR 0001, ADR 0095). OmasivCore.xcframework is built by scripts/build-core-xcframework.sh and
// is not committed.
import PackageDescription

let package = Package(
    name: "OmasivCore",
    platforms: [.macOS(.v14), .iOS(.v17)],
    products: [.library(name: "OmasivCore", targets: ["OmasivCoreBinary"])],
    targets: [
        .binaryTarget(name: "OmasivCoreBinary", path: "OmasivCore.xcframework"),
    ]
)
