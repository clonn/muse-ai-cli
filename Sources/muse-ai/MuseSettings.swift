import AppKit
import ApplicationServices

// Restrict presses to the Muse settings menu and known navigation buttons.
// Only return the verified destination, never the contents of the page.
func openMuseSettings(_ section: String) async throws {
    let pages = [
        "permissions": ["Permissions", "權限"],
        "devices": ["Devices", "裝置"],
        "connectors": ["Connectors", "連接器"],
        "files": ["Files and folders", "檔案和資料夾"]
    ]
    guard let target = pages[section] else { throw CLIError("Unknown settings page.") }
    guard AXIsProcessTrusted() else { throw CLIError("Enable Accessibility for your terminal.") }
    let apps = NSRunningApplication.runningApplications(withBundleIdentifier: "com.meta.endo")
    guard apps.count == 1, let app = apps.first else { throw CLIError("Open one Muse.app instance first.") }
    let root = AXUIElementCreateApplication(app.processIdentifier)
    AXUIElementSetMessagingTimeout(root, 0.4)
    func children(_ item: AXUIElement) -> [AXUIElement] {
        attribute(item, kAXChildrenAttribute as CFString) as? [AXUIElement] ?? []
    }
    func matches(_ item: AXUIElement, _ role: String, _ labels: [String]) -> Bool {
        guard attribute(item, kAXRoleAttribute as CFString) as? String == role else { return false }
        return [kAXTitleAttribute, kAXValueAttribute].contains { key in
            guard let text = attribute(item, key as CFString) as? String else { return false }
            return labels.contains { $0.caseInsensitiveCompare(text) == .orderedSame }
        }
    }
    func settings() -> [AXUIElement]? {
        guard let window = attribute(root, kAXMainWindowAttribute as CFString),
              CFGetTypeID(window) == AXUIElementGetTypeID() else { return nil }
        var stack = [window as! AXUIElement]
        for _ in 0..<1500 {
            guard let item = stack.popLast() else { break }
            let nodes = children(item)
            if matches(item, "AXGroup", ["Settings","設定"]) &&
                nodes.contains(where: { matches($0, "AXHeading", ["Settings","設定"]) }) {
                return nodes
            }
            stack.append(contentsOf: nodes)
        }
        return nil
    }
    func press(_ nodes: [AXUIElement], _ role: String, _ labels: [String]) throws {
        let candidates = nodes.filter { matches($0, role, labels) }
        guard candidates.count == 1, AXUIElementPerformAction(candidates[0], kAXPressAction as CFString) == .success
        else { throw CLIError("Could not identify a unique Muse navigation control.") }
    }
    func waitForPage(_ title: [String]) async throws -> [AXUIElement] {
        for _ in 0..<20 {
            try await Task.sleep(nanoseconds: 150_000_000)
            if let nodes = settings(), nodes.contains(where: { matches($0, "AXHeading", title) }) {
                return nodes
            }
        }
        throw CLIError("Could not verify the Muse settings page. Keep the Muse main window open in English or Traditional Chinese.")
    }
    app.activate()
    if settings() == nil {
        guard let bar = attribute(root, kAXMenuBarAttribute as CFString) else { throw CLIError("Muse menu unavailable.") }
        let menus = children(bar as! AXUIElement).filter { matches($0, "AXMenuBarItem", ["Muse"]) }
        let items = menus.flatMap(children).flatMap(children)
        try press(items, "AXMenuItem", ["Settings","Settings…","Settings...","設定","設定…","設定⋯"])
    }
    var nodes = try await waitForPage(["Settings","設定"])
    let route = section == "files" ? [pages["permissions"]!, target] : [target]
    for page in route {
        if nodes.contains(where: { matches($0, "AXHeading", target) }) { break }
        if !nodes.contains(where: { matches($0, "AXHeading", page) }) {
            try press(nodes, "AXButton", page)
            nodes = try await waitForPage(page)
        }
    }
    try json(["page": section, "state": "opened", "source": "Muse.app"])
}
