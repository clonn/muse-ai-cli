# muse-ai CLI

Paste a screenshot into `muse-ai` and ask Muse to explain it. Or send a welcome message request with `muse-ai "Write a short welcome for our developer group."` Browser chat uses your signed-in Muse tab. The download includes the native helper and works without Muse.app or an API key.

[繁體中文](README.zh-Hant.md) · [Installation guide](https://clonn.github.io/muse-ai-cli/)

![The Muse CLI mascot at a keyboard beside a blue terminal](docs/images/muse-ai-studio.webp)

## Install

**Mac** · Apple Silicon, macOS 15 or later. Paste this into Terminal, then open a new tab. The installer adds its command folder to your zsh profile if needed.

```sh
curl -fsSL https://github.com/clonn/muse-ai-cli/releases/latest/download/install.sh | /bin/sh
```

**Windows** · Windows 11 x64. Paste these lines into PowerShell.

```powershell
Invoke-WebRequest https://github.com/clonn/muse-ai-cli/releases/latest/download/install.ps1 -OutFile "$env:TEMP\muse-install.ps1" -ErrorAction Stop
& "$env:TEMP\muse-install.ps1"
```

Run the same installer to update. If Windows restricts scripts, download the ZIP and extract both executables together. [Release downloads](https://github.com/clonn/muse-ai-cli/releases/latest)

## Chat in your terminal

Run `muse-ai login` to open or verify [Muse](https://muse.ai/). Keep the intended conversation selected, with an empty message field. Use Chrome, Safari or Edge on Mac and Edge or Chrome on Windows. On macOS, enable your terminal under **System Settings → Privacy & Security → Accessibility**. Cookies stay in the browser.

```sh
muse-ai login
muse-ai
```

Run `muse-ai` to chat in the terminal. Press Enter to send. The input stays at the bottom. Watch the reply update above it while you draft your next message. If it times out, check the conversation before retrying.

| Action | Shortcut |
| --- | --- |
| Paste text or one image | Ctrl+V, Option+V on Mac, or `/paste` |
| Add a line | Ctrl+J |
| Scroll back or forward | Page Up / Page Down |
| Follow the latest output | End |
| Remove a pending image or stop waiting for a reply | Esc |
| Toggle send confirmation | `/yolo` |
| Leave the TUI | `/exit` |

Keep the image on the clipboard until you send it with a message. Use `/yolo` to require confirmation before sending. Muse handles task approvals in the browser.

## Send one message

Choose one command and read the reply in the browser.

```sh
muse-ai "Write a short welcome for our developer group."
muse-ai 幫我寫兩句開發者社群的歡迎詞
```

```text
Submitted in Muse. Read the reply in your browser.
```

## Review settings and ask Muse about tasks

Run `muse-ai permissions` for local desktop access, `muse-ai devices` for this computer and its browser sign-in state, or `muse-ai files list .` for local names and types. These commands do not upload files or enumerate account devices. On Mac, `muse-ai appointments calendar FROM_ISO TO_ISO` reads the authorized local calendar. Include time zones.

With Muse.app running on Mac and Accessibility enabled, use `muse-ai permissions open`, `devices open`, `connectors open` or `files open` to navigate to the corresponding Muse settings page. Tested with Muse 17.1 in Traditional Chinese. English labels are also recognized. No settings are changed.

The following commands send requests to the selected browser chat. Use `--preview` immediately after the command name to see the message offline.

```sh
muse-ai connectors
muse-ai calls prepare "Ask about weekend hours"
muse-ai appointments --preview search "Friday afternoon in Taipei"
muse-ai video edit "Trim the first three seconds"
```

Bare `connectors`, `calls`, `appointments` and `video` ask for a read-only summary. Share a video in the chat first for editing. Use `muse-ai video assemble --output demo.avi frame.png` for local assembly. A submission receipt only confirms message delivery. Check Muse for capabilities, approvals and results.

In the TUI, `/permissions`, `/devices`, `/connectors`, `/files`, `/video`, `/calls` and `/appointments` all send chat questions. Use `/appointments search Friday afternoon` or add `ask TEXT` to any of the seven commands in either interface.

## Optional Model API

For scripts that need text on stdout or a PNG file, connect a Meta project key. These requests use project billing.

```sh
muse-ai api login
muse-ai prompt "Write a short welcome."
muse-ai image generate --output welcome.png "A small robot welcoming developers to a meetup."
```

For desktop work, run `muse-ai doctor` to see which permissions are available. You can capture a specific window or edit a draft in another app and read back the result.

![A Mac draft field showing the text that the CLI wrote and read back](docs/images/mac-draft.png)

For video assembly, desktop commands, MCP, plugins, building from source and CI, see the [developer and advanced usage guide](guides/developer.md).

Agents can run the same commands with the [muse-ai skill](skills/muse-ai/SKILL.md). After installation, `muse-ai --version` prints `muse-ai 0.5.0` for v0.5.0. [View both installer checks for this release](https://github.com/clonn/muse-ai-cli/actions/workflows/release-check.yml).
