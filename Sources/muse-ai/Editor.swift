import Foundation
import WebKit

private let editorSHA = "73039b8d8595151b4668e959a49c79e4a00a35c95af0635a77faa4c13e3f666e"
private let installedEditor = "/Applications/Muse.app/Contents/Resources/markdown-editor.html"

private func readEditor(_ path: String) throws -> Data {
    let data = try Data(contentsOf: URL(fileURLWithPath: path))
    guard digest(data) == editorSHA else {
        throw CLIError("Unrecognized editor. This adapter currently supports Muse 16.1 build 1137910674.")
    }
    return data
}

func exportEditor(_ path: String) throws {
    let data = try readEditor(installedEditor)
    try data.write(to: URL(fileURLWithPath: path), options: .withoutOverwriting)
    try json(["path": path, "sha256": editorSHA, "source_build": "1137910674"])
}

@MainActor
func renderMarkdown(input: String, editor: String?) async throws {
    let data = try readEditor(editor ?? installedEditor)
    let inputData = input == "-" ? FileHandle.standardInput.readDataToEndOfFile() : try Data(contentsOf: URL(fileURLWithPath: input))
    guard String(data: inputData, encoding: .utf8) != nil else { throw CLIError("Input must be UTF-8 Markdown.") }
    let configuration = WKWebViewConfiguration()
    configuration.websiteDataStore = .nonPersistent()
    let web = WKWebView(frame: NSRect(x: 0, y: 0, width: 900, height: 600), configuration: configuration)
    let policy = """
    <meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data:">
    """
    let source = String(decoding: data, as: UTF8.self).replacingOccurrences(of: "<head>", with: "<head>" + policy)
    web.loadHTMLString(source, baseURL: nil)
    defer { web.stopLoading() }
    let deadline = ContinuousClock.now.advanced(by: .seconds(15))
    while true {
        if (try? await web.evaluateJavaScript("typeof window.setContent === 'function' && typeof window.flushAndGetContent === 'function'")) as? Bool == true { break }
        if ContinuousClock.now >= deadline { throw CLIError("Muse editor did not initialize within 15 seconds.") }
        try await Task.sleep(for: .milliseconds(50))
    }
    // A temporary marker lets us observe React consuming each input, including an empty document.
    let script = """
    const el = document.querySelector('[contenteditable="true"]');
    if (!el) throw new Error('Editor content area unavailable.');
    const waitFor = async test => {
        for (let n = 0; n < 150; n++) {
            if (test()) return;
            await new Promise(resolve => setTimeout(resolve, 30));
        }
        throw new Error('Editor did not commit the new document.');
    };
    window.setContent(btoa(marker));
    await waitFor(() => el.textContent === marker);
    window.setContent(input64);
    await waitFor(() => el.textContent !== marker);
    return el.innerHTML;
    """
    let result = try await web.callAsyncJavaScript(script, arguments: ["input64": inputData.base64EncodedString(), "marker": UUID().uuidString], in: nil, contentWorld: .page)
    guard let html = result as? String else { throw CLIError("Editor returned no HTML.") }
    print(html)
}
