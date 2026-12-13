# Muse.app 16.1 technical findings

[繁體中文詳版](ANALYSIS.zh-Hant.md) · [Installation and usage](README.md)

This project studied Meta's Mac app, bundle identifier `com.meta.endo`, build `1137910674`. The CLI uses public macOS frameworks for desktop and local-service operations. The optional Markdown adapter runs the editor from a user's own copy of that exact build.

## What's in the bundle

| Component | Observation | Relevance to the CLI |
| --- | --- | --- |
| Native host | The universal Mach-O executable is about 180.5 MB. It imports AppKit, WebKit, ScreenCaptureKit and Accessibility APIs. | The CLI can capture a window, read its controls, set an editable value and request a button press using macOS frameworks. |
| Embedded frontend | A 45,815,385-byte HTML file embeds 988 named JavaScript chunks. A loader creates Blob URLs and an import map. | Chunk names identify chat, files, scheduled tasks, approvals, voice and other product surfaces. A chunk may contain a library, icon or language resource. |
| Markdown editor | A separate 482,451-byte HTML resource implements a Lexical editor and exposes a content bridge. | Given the verified resource, a nonpersistent WKWebView accepts UTF-8 Markdown and returns the rendered HTML fragment. |
| Local integrations | The binary includes names such as `calendar.search`, `reminders.list`, `contacts.search` and `screen.snap`. | The CLI implements a subset through EventKit, Contacts and ScreenCaptureKit. macOS permissions are checked per service. |
| Localization | The bundle contains 46 native localization directories and 54 frontend language files. | The English and Traditional Chinese resources help identify features. Some strings refer to other platforms or account-dependent capabilities. |

The inventory covers 307 regular files and eight symbolic links. It includes file digests and the frontend chunk names. The native evidence file records selected names found in the binary. These observations describe one installed build. [Bundle inventory](analysis/muse-16.1-inventory.json) · [Native evidence](analysis/muse-16.1-native-evidence.json)

## What was verified

- A temporary AppKit fixture exercised window enumeration, PNG capture, reading and modifying a text field, stale snapshot rejection and a button press. The fixture checks for an actual result after the press. [Desktop smoke test](Tests/desktop_smoke.py)
- The exported editor rendered a Traditional Chinese heading, emoji and bold text, handled an empty document, and refused to overwrite an existing export.
- A message submitted through the signed-in Muse website in Chrome appeared in the Mac app under the same account. The CLI operated the visible UI through Accessibility. This tests a browser-backed workflow. Direct service login, conversation history APIs and streamed replies remain unverified.
- Background operations depend on the target app. Setting a field can succeed with another app in front, and opening a conversation can cause the target app to activate itself. Verification should check both the destination and the resulting UI state.
- Development and desktop verification used an Apple Silicon Mac running macOS 15.5 with Swift 6.1.2. Service authorization checks and input errors were tested separately from personal calendar, reminders and contacts data.

## Local and cloud capabilities

The feature catalog groups the findings into 21 product areas. Each entry has an implementation status and a source hint. Use `muse-ai features` to browse them. Cloud-side tasks, shared spaces, connectors and memories depend on the user's hosted agent and service state. Meta describes this environment as a persistent virtual machine. [Meta's Muse architecture](https://muse.ai/blog/security-and-safety-for-ai-agents-our-approach-with-muse)

Two related implementations informed the investigation. REA's native UI tools address an existing window and apply accessibility actions, while Peekaboo provides CLI and MCP interfaces for Mac desktop automation. The current package builds directly against Apple's frameworks. [REA native UI investigation](https://github.com/morluto/rea/blob/57fb885602b99388366fd3a55d2c0dbf3ac12ac3/docs/guides/native/native-investigation.md) · [Peekaboo](https://github.com/openclaw/Peekaboo)

## v0.2.0 image and desktop checks

The installed Muse 16.1 app displayed a generated image in its conversation after a prompt was submitted through the website. The native composer exposed a combined accessibility button for the input and attachments. Pressing it opened the file picker, which was dismissed. The observation does not establish a usable native image submission interface.

The independent CLI image command sends one request to the documented Muse Image endpoint using a developer project key. Tests exercise the official request shape, decode a PNG, reject corrupted data and permission errors, and preserve an existing output. Live successful project-key generation was pending at publication. The web-generated image is excluded from the CLI examples. [Image endpoint](https://dev.meta.ai/docs/image-generation) · [Image tests](cli/image_test.go)

The screenshots at the top of the README show an isolated native sample window on macOS. The CLI read the window list, captured the window, wrote a draft, and read back its value. The Windows runner repeated capture, field editing and a button press against an owned WinForms window. [Windows fixture](Tests/windows_desktop.ps1)
