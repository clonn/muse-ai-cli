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
            if inside && ["AXTextArea", "AXTextField"].contains(role) && isComposer(element) {
                return .signedIn
            }
            if !inside && ["AXToolbar", "AXTabGroup", "AXMenu", "AXMenuBar"].contains(role) { continue }
            let children = attribute(element, kAXChildrenAttribute as CFString) as? [AXUIElement] ?? []
            stack.append(contentsOf: children.map { ($0, inside) })
        }
    }
    return observed
}

@MainActor
func browserCommand(_ action: String, preferred: String?, imageToken: String? = nil) async throws {
    if action == "clipboard" {
        let board = NSPasteboard.general
        let token = String(board.changeCount)
        if let image = NSImage(pasteboard: board), let rep = image.representations.first {
            try json(["token": token, "width": rep.pixelsWide, "height": rep.pixelsHigh])
        } else {
            try json(["text": board.string(forType: .string) ?? ""])
        }
        return
    }
    if action == "read" {
        let message = String(decoding: FileHandle.standardInput.readDataToEndOfFile(), as: UTF8.self)
        guard !message.isEmpty, let chat = focusedChat(preferred ?? "", matching: message), chat.stillOpen else {
            try json(["state": "unavailable"])
            return
        }
        try json(["page": chat.url.absoluteString, "count": chat.matches, "reply": chat.reply.joined(separator: "\n")])
        return
    }
    if action == "send" {
        let state = try await submitMessage(preferred ?? "", imageToken: imageToken)
        try json(["state": state])
        return
    }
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

private func isComposer(_ element: AXUIElement) -> Bool {
    let labels = ["AXPlaceholderValue", "AXTitle", "AXDescription"].compactMap {
        attribute(element, $0 as CFString) as? String
    }
    return labels.contains { composerLabels.contains($0.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()) }
}

private struct ChatControls {
    let document: AXUIElement
    let url: URL
    let editor: AXUIElement
    let send: AXUIElement?
    let previews: Int
    let matches: Int
    let reply: [String]

    var value: String? { attribute(editor, kAXValueAttribute as CFString) as? String }
    var stillOpen: Bool { attribute(document, kAXURLAttribute as CFString) as? URL == url }
}

// Limit actions to the selected document of the browser's focused window.
private func focusedChat(_ browser: String, matching message: String? = nil) -> ChatControls? {
    guard browsers.contains(browser), AXIsProcessTrusted(),
          let app = NSRunningApplication.runningApplications(withBundleIdentifier: browser).first,
          let window = attribute(AXUIElementCreateApplication(app.processIdentifier), kAXFocusedWindowAttribute as CFString),
          CFGetTypeID(window) == AXUIElementGetTypeID() else { return nil }
    let windowElement = window as! AXUIElement
    var stack: [(AXUIElement, AXUIElement?)] = [(windowElement, nil)]
    var document: AXUIElement?
    var address: URL?
    var editor: AXUIElement?
    var buttons: [AXUIElement] = []
    var previews = 0
    var transcript: [String] = []
    var count = 0
    while let (node, parent) = stack.popLast() {
        count += 1
        guard count <= 12000 else { return nil }
        let role = attribute(node, kAXRoleAttribute as CFString) as? String ?? ""
        var page = parent
        if role == "AXWebArea" {
            guard parent == nil, let url = attribute(node, kAXURLAttribute as CFString) as? URL, official(url) else { continue }
            guard document == nil else { return nil }
            document = node
            address = url
            page = node
        } else if page != nil {
            if role == "AXImage" { previews += 1 }
            if message != nil, editor == nil, role == "AXStaticText",
               let text = attribute(node, kAXValueAttribute as CFString) as? String {
                transcript.append(contentsOf: text.split(whereSeparator: \.isNewline).map(String.init))
            }
            if ["AXTextArea", "AXTextField"].contains(role), isComposer(node) {
                guard editor == nil else { return nil }
                editor = node
            }
            if role == "AXButton", attribute(node, kAXEnabledAttribute as CFString) as? Bool == true {
                let labels = ["AXTitle", "AXDescription"].compactMap { attribute(node, $0 as CFString) as? String }
                if labels.contains(where: { ["remove", "移除", "刪除", "删除"].contains(where: $0.lowercased().hasPrefix) }) {
                    previews += 1
                }
                if labels.contains(where: { ["send", "send message", "send a message", "傳送", "送出", "傳送訊息", "发送", "发送消息"].contains($0.lowercased()) }) {
                    buttons.append(node)
                }
            }
        } else if ["AXToolbar", "AXTabGroup", "AXMenu", "AXMenuBar"].contains(role) { continue }
        for child in (attribute(node, kAXChildrenAttribute as CFString) as? [AXUIElement] ?? []).reversed() {
            stack.append((child, page))
        }
    }
    guard let document, let address, let editor else { return nil }
    // Chrome can expose each line of a single message as a separate AXStaticText.
    let lines = (message ?? "").split(whereSeparator: \.isNewline).map(String.init)
    var matches = 0
    var end = 0
    if !lines.isEmpty && lines.count <= transcript.count {
        for i in 0...(transcript.count - lines.count) where i >= end && transcript[i...].starts(with: lines) {
            matches += 1
            end = i + lines.count
        }
    }
    let reply = matches == 0 ? [] : Array(transcript[end...])
    return ChatControls(document: document, url: address, editor: editor, send: buttons.count == 1 ? buttons.first : nil, previews: previews, matches: matches, reply: reply)
}

@MainActor
private func pasteImage(_ chat: ChatControls, browser: String, token: String) async throws -> Bool {
    let board = NSPasteboard.general
    guard String(board.changeCount) == token, NSImage(pasteboard: board) != nil,
          let app = NSRunningApplication.runningApplications(withBundleIdentifier: browser).first else { return false }
    let previous = NSWorkspace.shared.frontmostApplication
    app.activate()
    defer { if app.isActive { previous?.activate() } }
    guard AXUIElementSetAttributeValue(chat.editor, kAXFocusedAttribute as CFString, kCFBooleanTrue) == .success else { return false }
    try await Task.sleep(nanoseconds: 250_000_000)
    guard app.isActive, chat.stillOpen, chat.value == "", board.changeCount.description == token,
          attribute(chat.editor, kAXFocusedAttribute as CFString) as? Bool == true else { return false }
    for down in [true, false] {
        guard let key = CGEvent(keyboardEventSource: nil, virtualKey: 9, keyDown: down) else { return false }
        key.flags = .maskCommand
        key.postToPid(app.processIdentifier)
    }
    for _ in 0..<24 {
        try await Task.sleep(nanoseconds: 250_000_000)
        guard let current = focusedChat(browser), CFEqual(chat.document, current.document),
              chat.stillOpen, current.value == "" else { return false }
        if current.previews > chat.previews { return true }
    }
    return false
}

@MainActor
private func submitMessage(_ browser: String, imageToken: String?) async throws -> String {
    let input = FileHandle.standardInput.readDataToEndOfFile()
    guard let message = String(data: input, encoding: .utf8), !message.isEmpty,
          let chat = focusedChat(browser), chat.stillOpen, let original = chat.value else { return "unavailable" }
    guard original.isEmpty else { return "draft" }
    if let token = imageToken {
        guard try await pasteImage(chat, browser: browser, token: token) else { return "image_unconfirmed" }
    }
    guard AXUIElementSetAttributeValue(chat.editor, kAXValueAttribute as CFString, message as CFString) == .success else {
        return "unconfirmed"
    }
    for _ in 0..<12 {
        try await Task.sleep(nanoseconds: 150_000_000)
        guard let current = focusedChat(browser), CFEqual(chat.document, current.document),
              CFEqual(chat.editor, current.editor), chat.stillOpen, current.value == message else { return "unconfirmed" }
        if imageToken != nil && current.previews <= chat.previews { return "image_unconfirmed" }
        guard let button = current.send else { continue }
        guard AXUIElementPerformAction(button, kAXPressAction as CFString) == .success else { return "unconfirmed" }
        for _ in 0..<30 {
            try await Task.sleep(nanoseconds: 100_000_000)
            if chat.stillOpen && chat.value == "" { return "submitted" }
        }
        break
    }
    return "unconfirmed"
}
