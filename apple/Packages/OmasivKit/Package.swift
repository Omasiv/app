// swift-tools-version: 6.4
// The shell's model layer: generated models, the typed bridge calls and the platform implementations of the core's
// interfaces. No screens (ADR 0095).
import PackageDescription

let package = Package(
    name: "OmasivKit",
    platforms: [.macOS(.v14), .iOS(.v17)],
    products: [.library(name: "OmasivKit", targets: ["OmasivKit"])],
    dependencies: [.package(path: "../OmasivCore"), .package(path: "../OmasivSync")],
    targets: [
        .target(
            name: "OmasivKit",
            dependencies: [
                .product(name: "OmasivCore", package: "OmasivCore"),
                .product(name: "OmasivSync", package: "OmasivSync"),
            ]
        ),
        .testTarget(name: "OmasivKitTests", dependencies: ["OmasivKit"]),
    ]
)
