// swift-tools-version: 5.9
import Foundation
import PackageDescription

let plist = URL(fileURLWithPath: #filePath).deletingLastPathComponent().appendingPathComponent("Support/Info.plist")
let package = Package(
    name: "muse-ai-cli",
    platforms: [.macOS("15.0")],
    targets: [.executableTarget(name: "muse-ai", linkerSettings: [
        .unsafeFlags(["-Xlinker", "-sectcreate", "-Xlinker", "__TEXT", "-Xlinker", "__info_plist", "-Xlinker", plist.path])
    ])]
)
