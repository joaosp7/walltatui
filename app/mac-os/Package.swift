// swift-tools-version: 5.9

import PackageDescription

let package = Package(
    name: "WallTaTUI",
    platforms: [.macOS(.v12)],
    dependencies: [
        .package(path: "Vendor/SwiftTUI")
    ],
    targets: [
        .executableTarget(
            name: "WallTaTUI",
            dependencies: [
                .product(name: "SwiftTUI", package: "SwiftTUI")
            ],
            path: "WallTaTUI/WallTaTUI"
        )
    ]
)
