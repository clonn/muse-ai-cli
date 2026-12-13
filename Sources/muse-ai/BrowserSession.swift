import AppKit
import ApplicationServices
import Foundation

private let museWebsite = URL(string: "https://muse.ai/")!
private let browsers = ["com.apple.Safari", "com.google.Chrome", "com.microsoft.edgemac"]
private let composerLabels = Set(["send a message", "send message", "message muse", "message your muse", "type a message",
                                 "傳送訊息", "发送消息", "傳送訊息⋯", "輸入訊息"])
private func official(_ url: URL) -> Bool {
    url.scheme?.lowercased() == "https" && url.host?.lowercased() == "muse.ai" && [nil, 443].contains(url.port)
        && url.user == nil && url.password == nil
}

private enum ViewState: String {
    case signedIn = "signed_in"
    case signedOut = "signed_out"
    case waiting = "unverified_muse_page"
    case closed = "no_visible_muse_tab"
    case denied = "accessibility_required"
}

// Inspect browser chrome only until reaching a top-level web document. Never traverse
// another site's DOM or nested documents. Read control labels, never field values.
private func inspectBrowser(_ bundle: String) -> ViewState {
    guard AXIsProcessTrusted() else { return .denied }
    var observed: ViewState = .closed
    for app in NSRunningApplication.runningApplications(withBundleIdentifier: bundle) {
        let root = AXUIElementCreateApplication(app.processIdentifier)
        AXUIElementSetMessagingTimeout(root, 0.4)
        var stack = (attribute(root, kAXWindowsAttribute as CFString) as? [AXUIElement] ?? []).map { ($0, false) }
        var inspected = 0
        while let (element, inMuse) = stack.popLast(), inspected < 12000 {
            inspected += 1
            let role = attribute(element, kAXRoleAttribute as CFString) as? String ?? ""
            var inside = inMuse
            if role == "AXWebArea" {
                guard !inside, let url = attribute(element, kAXURLAttribute as CFString) as? URL, official(url) else { continue }
                inside = true
                if observed == .closed { observed = .waiting }
            }
            if inside && ["AXButton", "AXLink"].contains(role) {
                let label = (attribute(element, kAXTitleAttribute as CFString) as? String ?? "").lowercased()
                if ["log in", "sign in", "登入", "登录"].contains(label) { observed = .signedOut }
            }
            if inside && role == "AXTextArea" {
                let labels = ["AXPlaceholderValue", "AXTitle", "AXDescription"].compactMap { attribute(element, $0 as CFString) as? String }
                if labels.contains(where: { composerLabels.contains($0.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()) }) {
                    return .signedIn
                }
            }
            if !inside && ["AXToolbar", "AXTabGroup", "AXMenu", "AXMenuBar"].contains(role) { continue }
            let children = attribute(element, kAXChildrenAttribute as CFString) as? [AXUIElement] ?? []
            stack.append(contentsOf: children.map { ($0, inside) })
        }
    }
    return observed
}

@MainActor
func browserCommand(_ action: String, preferred: String?) async throws {
    let workspace = NSWorkspace.shared
    let defaultID = workspace.urlForApplication(toOpen: museWebsite).flatMap { Bundle(url: $0)?.bundleIdentifier }
    var ordered: [String] = []
    for id in [preferred, defaultID].compactMap({ $0 }) + browsers
        where browsers.contains(id) && !ordered.contains(id) && workspace.urlForApplication(withBundleIdentifier: id) != nil {
        ordered.append(id)
    }
    guard let first = ordered.first else { try json(["state": "browser_unavailable", "browser": ""]); return }
    if action == "open", let url = workspace.urlForApplication(withBundleIdentifier: first) {
        _ = try await workspace.open([museWebsite], withApplicationAt: url, configuration: .init())
        try json(["browser": first]); return
    }
    var result = (first, ViewState.closed)
    for id in ordered {
        let state = inspectBrowser(id)
        if state == .signedIn || state == .denied { result = (id, state); break }
        if result.1 == .closed && state != .closed { result = (id, state) }
    }
    try json(["state": result.1.rawValue, "browser": result.0])
}
