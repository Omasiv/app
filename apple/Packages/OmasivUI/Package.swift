// swift-tools-version: 6.4
// The screens shared by the Mac, iPhone and iPad apps (ADR 0095). Platform differences are kept here, in one place.
import PackageDescription

let package = Package(
    name: "OmasivUI",
    platforms: [.macOS(.v14), .iOS(.v17)],
    products: [.library(name: "OmasivUI", targets: ["OmasivUI"])],
    dependencies: [
        .package(path: "../OmasivEditor"), .package(path: "../OmasivInbox"), .package(path: "../OmasivKit"),
        .package(path: "../OmasivSync"),
    ],
    targets: [
        .target(
            name: "OmasivUI",
            dependencies: ["OmasivEditor", "OmasivInbox", .product(name: "OmasivKit", package: "omasivkit")],
            // The third-party notices, written by scripts/gen-acknowledgements.py (ADR 0158).
            resources: [.copy("Resources/Acknowledgements.json")]
        ),
        .testTarget(name: "OmasivUITests", dependencies: ["OmasivUI"]),
    ]
)
