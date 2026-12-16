import AppKit
import ApplicationServices
import CryptoKit
import Foundation
import ScreenCaptureKit

struct CLIError: LocalizedError {
    let message: String
    init(_ message: String) { self.message = message }
    var errorDescription: String? { message }
}

let version = "0.5.0"

let usage = """
muse-ai --version
muse-ai doctor
muse-ai app list
muse-ai app open BUNDLE_ID
muse-ai window list [--pid PID]
muse-ai window capture WINDOW_ID OUTPUT.png
muse-ai ui tree PID
muse-ai ui press PID SNAPSHOT ELEMENT_PATH
muse-ai ui set PID SNAPSHOT ELEMENT_PATH TEXT
muse-ai access status|request calendar|reminders|contacts
muse-ai calendar list FROM_ISO TO_ISO
muse-ai calendar search FROM_ISO TO_ISO TITLE
muse-ai reminders list
muse-ai contacts search NAME
muse-ai editor export OUTPUT.html
muse-ai markdown render INPUT.md|- [EXPORTED_EDITOR.html]
muse-ai inspect [APP_PATH]
muse-ai features [SEARCH_TEXT]
"""

func json(_ value: Any) throws {
    let data = try JSONSerialization.data(withJSONObject: value, options: [.prettyPrinted, .sortedKeys])
    FileHandle.standardOutput.write(data)
    FileHandle.standardOutput.write(Data([10]))
}

func digest(_ data: Data) -> String {
    SHA256.hash(data: data).map { String(format: "%02x", $0) }.joined()
}

func fileDigest(_ url: URL) throws -> String {
    let handle = try FileHandle(forReadingFrom: url)
    defer { try? handle.close() }
    var hash = SHA256()
    while let part = try handle.read(upToCount: 1024 * 1024), !part.isEmpty {
        hash.update(data: part)
    }
    return hash.finalize().map { String(format: "%02x", $0) }.joined()
}

func inspect(_ path: String) throws {
    let base = URL(fileURLWithPath: path, isDirectory: true)
    let contents = base.appendingPathComponent("Contents")
    let plist = contents.appendingPathComponent("Info.plist")
    let raw = try Data(contentsOf: plist)
    guard let info = try PropertyListSerialization.propertyList(from: raw, format: nil) as? [String: Any],
          info["CFBundleIdentifier"] as? String == "com.meta.endo" else {
        throw CLIError("Expected the Meta Muse application bundle.")
    }
    let resourceKeys: [URLResourceKey] = [.isRegularFileKey, .isSymbolicLinkKey, .fileSizeKey]
    var errors: [String] = []
    guard let en = FileManager.default.enumerator(at: contents, includingPropertiesForKeys: resourceKeys, errorHandler: { url, _ in
        errors.append(url.lastPathComponent); return true
    }) else { throw CLIError("Cannot enumerate app bundle.") }
    var inventory: [[String: Any]] = []
    for case let file as URL in en {
        let values = try file.resourceValues(forKeys: Set(resourceKeys))
        let rel = String(file.path.dropFirst(contents.path.count + 1))
        if values.isSymbolicLink == true {
            inventory.append(["path": rel, "kind": "symlink", "target": try FileManager.default.destinationOfSymbolicLink(atPath: file.path)])
        } else if values.isRegularFile == true {
            inventory.append(["path": rel, "kind": "file", "bytes": values.fileSize ?? 0, "sha256": try fileDigest(file)])
        }
    }
    let htmlData = try Data(contentsOf: contents.appendingPathComponent("Resources/hatch/index.html"))
    guard let html = String(data: htmlData, encoding: .utf8) else { throw CLIError("Invalid UI bundle encoding.") }
    let marker = "//# endo-chunk="
    let chunks = html.split(separator: "\n").compactMap { line -> String? in
        guard line.hasPrefix(marker) else { return nil }
        return String(line.dropFirst(marker.count)).trimmingCharacters(in: .whitespacesAndNewlines)
    }
    try json(["bundle_id": "com.meta.endo", "version": info["CFBundleShortVersionString"] ?? NSNull(),
              "build": info["CFBundleVersion"] ?? NSNull(), "frontend_sha256": digest(htmlData),
              "frontend_chunks": chunks, "files": inventory.sorted { ($0["path"] as? String ?? "") < ($1["path"] as? String ?? "") },
              "enumeration_errors": errors])
}

func pidArgument(_ text: String) throws -> pid_t {
    guard let pid = Int32(text), pid > 0 else { throw CLIError("Expected a positive process ID.") }
    return pid
}

func attribute(_ e: AXUIElement, _ key: CFString) -> CFTypeRef? {
    var value: CFTypeRef?
    guard AXUIElementCopyAttributeValue(e, key, &value) == .success else { return nil }
    return value
}

func appTree(pid: pid_t) throws -> (rows: [[String: Any]], elements: [String: AXUIElement], fingerprint: String, partial: Bool) {
    guard AXIsProcessTrusted() else { throw CLIError("Accessibility permission is required for UI inspection.") }
    var info = proc_bsdinfo()
    let size = Int32(MemoryLayout<proc_bsdinfo>.stride)
    guard proc_pidinfo(pid, PROC_PIDTBSDINFO, 0, &info, size) == size else {
        throw CLIError("Cannot identify target process or its launch time.")
    }
    let app = AXUIElementCreateApplication(pid)
    guard let windowValue = attribute(app, kAXFocusedWindowAttribute as CFString),
          CFGetTypeID(windowValue) == AXUIElementGetTypeID() else { throw CLIError("No accessible focused window for this application.") }
    let window = windowValue as! AXUIElement
    var rows: [[String: Any]] = []
    var elements: [String: AXUIElement] = [:]
    var limited = false
    func visit(_ node: AXUIElement, _ path: String, _ depth: Int) {
        guard depth < 20, rows.count < 500 else { limited = true; return }
        let role = attribute(node, kAXRoleAttribute as CFString) as? String ?? ""
        let title = attribute(node, kAXTitleAttribute as CFString) as? String ?? ""
        let desc = attribute(node, kAXDescriptionAttribute as CFString) as? String ?? ""
        let identifier = attribute(node, kAXIdentifierAttribute as CFString) as? String ?? ""
        let subrole = attribute(node, kAXSubroleAttribute as CFString) as? String ?? ""
        var actions: CFArray?
        let actionStatus = AXUIElementCopyActionNames(node, &actions)
        var row: [String: Any] = ["path": path, "role": role, "title": title, "description": desc,
                                  "identifier": identifier, "subrole": subrole,
                                  "can_press": actionStatus == .success && ((actions as? [String]) ?? []).contains(kAXPressAction as String)]
        if subrole != "AXSecureTextField", let value = attribute(node, kAXValueAttribute as CFString) as? String {
            row["value"] = String(value.prefix(1024))
            row["value_truncated"] = value.count > 1024
        }
        rows.append(row)
        elements[path] = node
        if let children = attribute(node, kAXChildrenAttribute as CFString) as? [AXUIElement] {
            for (index, child) in children.enumerated() {
                if rows.count >= 500 { limited = true; break }
                visit(child, path + "." + String(index), depth + 1)
            }
        }
    }
    visit(window, "0", 0)
    let identity: [String: Any] = ["pid": Int(pid), "start_s": info.pbi_start_tvsec, "start_us": info.pbi_start_tvusec, "rows": rows, "limited": limited]
    return (rows, elements, digest(try JSONSerialization.data(withJSONObject: identity, options: [.sortedKeys])), limited)
}

func performUI(_ args: [String]) throws {
    let pid = try pidArgument(args[2])
    let tree = try appTree(pid: pid)
    if args[1] == "tree" {
        try json(["pid": Int(pid), "snapshot": tree.fingerprint, "nodes": tree.rows, "limit_reached": tree.partial])
        return
    }
    guard args[3] == tree.fingerprint, let node = tree.elements[args[4]] else {
        throw CLIError("Window or element tree changed. Read ui tree again.")
    }
    let status: AXError
    if args[1] == "press" {
        status = AXUIElementPerformAction(node, kAXPressAction as CFString)
    } else {
        if attribute(node, kAXSubroleAttribute as CFString) as? String == "AXSecureTextField" {
            throw CLIError("This command does not write secure text fields.")
        }
        var settable = DarwinBoolean(false)
        guard AXUIElementIsAttributeSettable(node, kAXValueAttribute as CFString, &settable) == .success,
              settable.boolValue else { throw CLIError("The element has no writable AXValue.") }
        status = AXUIElementSetAttributeValue(node, kAXValueAttribute as CFString, args[5] as CFString)
    }
    guard status == .success else { throw CLIError("Accessibility returned \(status.rawValue). Inspect the target before retrying.") }
    try json(["status": "accepted_by_accessibility", "pid": Int(pid), "path": args[4]])
}

@MainActor
func desktop(_ args: [String]) async throws {
    _ = NSApplication.shared
    guard CGPreflightScreenCaptureAccess() else { throw CLIError("Screen Recording permission is required.") }
    let content = try await SCShareableContent.excludingDesktopWindows(true, onScreenWindowsOnly: true)
    if args[1] == "list" {
        let selected = args.count == 4 ? try pidArgument(args[3]) : nil
        try json(content.windows.filter { $0.windowLayer == 0 && (selected == nil || $0.owningApplication?.processID == selected) }.map { win -> [String: Any] in
            ["id": win.windowID, "title": win.title ?? "", "pid": win.owningApplication?.processID ?? 0,
             "bundle_id": win.owningApplication?.bundleIdentifier ?? ""]
        })
        return
    }
    guard let id = UInt32(args[2]), let window = content.windows.first(where: { $0.windowID == id }) else {
        throw CLIError("Window ID is unavailable.")
    }
    let filter = SCContentFilter(desktopIndependentWindow: window)
    let config = SCStreamConfiguration()
    config.width = max(1, Int(filter.contentRect.width * CGFloat(filter.pointPixelScale)))
    config.height = max(1, Int(filter.contentRect.height * CGFloat(filter.pointPixelScale)))
    config.showsCursor = false
    let image = try await SCScreenshotManager.captureImage(contentFilter: filter, configuration: config)
    guard let data = NSBitmapImageRep(cgImage: image).representation(using: .png, properties: [:]) else {
        throw CLIError("PNG encoding failed.")
    }
    try data.write(to: URL(fileURLWithPath: args[3]), options: .withoutOverwriting)
    try json(["id": id, "path": args[3], "bytes": data.count])
}

@MainActor
func run(_ args: [String]) async throws {
    if args == ["--version"] { print("muse-ai " + version); return }
    if args == ["--help"] || args == ["help"] { print(usage); return }
    if args.count == 4, args[0] == "browser", args[1] == "send-image" {
        try await browserCommand("send", preferred: args[2], imageToken: args[3])
        return
    }
    if args.count == 3, args[0] == "browser", ["open","probe","send","read","clipboard"].contains(args[1]) {
        try await browserCommand(args[1], preferred: args[2]); return
    }
    if args.isEmpty { print(usage); return }
    if args.count == 2, args[0] == "muse-settings" { try await openMuseSettings(args[1]); return }
    if args == ["doctor"] {
        try json(["accessibility": AXIsProcessTrusted(), "screen_recording": CGPreflightScreenCaptureAccess(),
                  "requires_muse_app_for_desktop_commands": false])
    } else if args == ["app", "list"] {
        try json(NSWorkspace.shared.runningApplications.filter { $0.activationPolicy == .regular }.map { app -> [String: Any] in
            ["pid": app.processIdentifier, "name": app.localizedName ?? "", "bundle_id": app.bundleIdentifier ?? ""]
        })
    } else if args.count == 3, args.prefix(2) == ["app", "open"] {
        guard let url = NSWorkspace.shared.urlForApplication(withBundleIdentifier: args[2]) else {
            throw CLIError("Application bundle ID not found.")
        }
        let app = try await NSWorkspace.shared.openApplication(at: url, configuration: .init())
        try json(["pid": app.processIdentifier, "bundle_id": args[2]])
    } else if args == ["window", "list"] || (args.count == 4 && args.prefix(3) == ["window", "list", "--pid"]) || (args.count == 4 && args.prefix(2) == ["window", "capture"]) {
        try await desktop(args)
    } else if (args.count == 3 && args.prefix(2) == ["ui", "tree"]) ||
              (args.count == 5 && args.prefix(2) == ["ui", "press"]) ||
              (args.count == 6 && args.prefix(2) == ["ui", "set"]) {
        try performUI(args)
    } else if args.count == 3 && args[0] == "access" && ["status", "request"].contains(args[1]) {
        try await json(["service": args[2], "read_access": checkService(args[2], request: args[1] == "request")])
    } else if (args.count == 4 && args.prefix(2) == ["calendar", "list"]) ||
              (args.count == 5 && args.prefix(2) == ["calendar", "search"]) {
        try await events(args[2], args[3], query: args.count == 5 ? args[4] : nil)
    } else if args == ["reminders", "list"] {
        try await reminders()
    } else if args.count == 3 && args.prefix(2) == ["contacts", "search"] {
        try await contacts(named: args[2])
    } else if args.count == 3 && args.prefix(2) == ["editor", "export"] {
        try exportEditor(args[2])
    } else if (args.count == 3 || args.count == 4) && args.prefix(2) == ["markdown", "render"] {
        try await renderMarkdown(input: args[2], editor: args.count == 4 ? args[3] : nil)
    } else if args[0] == "inspect", args.count <= 2 {
        try inspect(args.count == 2 ? args[1] : "/Applications/Muse.app")
    } else if args[0] == "features", args.count <= 2 {
        try printFeatures(args.count == 2 ? args[1] : "")
    } else {
        throw CLIError("Unknown command or arguments.\n" + usage)
    }
}
do { try await run(Array(CommandLine.arguments.dropFirst())) }
catch {
    FileHandle.standardError.write(Data(("muse-ai: " + error.localizedDescription + "\n").utf8))
    exit(1)
}
