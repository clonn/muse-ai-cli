# Developer and advanced usage guide

[Project overview and quick start](../README.md) · [繁體中文](developer.zh-Hant.md)

![The Muse CLI mascot at a keyboard beside a blue terminal](../docs/images/muse-ai-studio.webp)

Run `muse-ai login` to open or verify [Muse](https://muse.ai/). Keep the intended conversation selected, with an empty message field. Use Chrome, Safari or Edge on Mac and Edge or Chrome on Windows. On macOS, enable your terminal under **System Settings → Privacy & Security → Accessibility**. Cookies stay in the browser.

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

## Model access and automation

Run `muse-ai api login` for Model API access. The CLI verifies the key against the official model catalog and saves it in `muse-ai-cli/model-login.json` in your user configuration directory. Use `muse-ai api logout` to remove the saved key, or the Meta dashboard to revoke the project key. Automation can supply `--key-file FILE` or `MODEL_API_KEY`. Lookup order is explicit key file, environment, CLI-saved key, then the legacy `~/.config/muse-ai-cli/model-api-key` file.

Direct questions use the selected browser chat. An unquoted first word such as `doctor` selects the built-in command. To ask about that exact word, use `muse-ai prompt "doctor"`. This uses the Model API and also supports `--key-file` and piped input with `muse-ai prompt -`.

```sh
muse-ai "Write a short welcome for our developer group."
muse-ai 幫我寫兩句開發者社群的歡迎詞
```

### Turn screenshots into a short video

Capture two equal-size windows or download the two example PNGs below. This local command turns them into a silent, four-second MJPEG AVI. Use a new filename each time. For a video idea, first use `muse-ai "Write a two-shot storyboard for a desktop demo."` This version assembles supplied frames and has no text-to-video model command.

```sh
muse-ai video assemble --output demo.avi --seconds 2 mac-window.png mac-draft.png
```

[First frame](../docs/images/mac-window.png) · [Second frame](../docs/images/mac-draft.png) · [Actual four-second video](../docs/images/draft-review.avi)

### Draft a LINE community post

Run `muse-ai "Draft a 50-word LINE community post inviting developers to share their first CLI demo."` Open the intended chat, use `muse-ai ui tree PID` to find its editor, and put the reviewed text into it with `ui set` as shown below. Read the tree again to verify the group and draft. If the app exposes its Send button, use `muse-ai ui press PID FRESH_SNAPSHOT SEND_PATH` when ready and verify the posted message in the conversation. Control availability varies by LINE version. The prompt by itself only produces text.

### Capture one window for a bug report

1. Run `muse-ai doctor`. For window capture, enable **Screen Recording** for the requesting process under **System Settings → Privacy & Security**. For UI inspection and interaction, enable **Accessibility**. Reopen the terminal if macOS asks.
2. Run `muse-ai app list` and copy the PID of an app with an open window.
3. List that app's windows and capture just one. Replace the example IDs with the ones returned on your Mac. Choose a new output filename.

```sh
muse-ai window list --pid 12345
muse-ai window capture 67890 ./window.png
```

![A captured Mac sample window showing the window-list result](../docs/images/mac-window.png)

### Fill a draft in an app and verify the result

`ui tree` returns the target app's focused window as a JSON tree. For a writable field, pass its `path` and the top-level `snapshot` from that same response to `ui set`. Read the tree again after each action. If the tree changes before an action, the CLI rejects the stale snapshot.

```sh
muse-ai ui tree 12345
muse-ai ui set 12345 SNAPSHOT ELEMENT_PATH "Review this draft"
muse-ai ui tree 12345
```

`ui press PID SNAPSHOT ELEMENT_PATH` requests the control's native press action. These commands address accessibility elements directly, so they can work while another app is in front. An app can still bring itself forward in response. A successful action receipt means macOS accepted the request. Inspect the resulting UI to confirm the effect.

![Release review field after the edit, with the actual CLI receipt and read-back below](../docs/images/mac-draft.png)

### Find upcoming meetings from the terminal

To see the next seven days of events with “review” in the title, check calendar access and run the search. If `read_access` is false, run `muse-ai access request calendar` once and respond to the macOS prompt.

```sh
muse-ai access status calendar
muse-ai calendar search "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$(date -u -v+7d +%Y-%m-%dT%H:%M:%SZ)" "review"
```

![Checking Calendar access before searching, with read access disabled on the test Mac](../docs/images/mac-calendar-access.png)

The screenshots use an isolated native Mac sample window that displays the real command output. PID, window ID and element paths vary between runs.

## When to use the CLI or Muse.app

| You want to… | Working with muse-ai CLI | Working with Muse.app for Mac |
| --- | --- | --- |
| Repeat an exact window operation | Save the command in a script, select a PID and verify the JSON result. | Describe the task in the conversation and review its result. |
| Work on a draft in another app | Write to an accessible field while your pointer stays where it is. Check the new value before sending. | Use the chat interface when you want the agent to decide the steps with you. |
| Generate an image | Supply one prompt and output filename to the Model API. Reuse the command on macOS or Windows. | Generate and review the image in your personal conversation. |
| Continue a conversation or review hosted work | Open the selected chat with `muse-ai` and review approvals in the browser. | Use the native app for conversation history, hosted tasks and approvals. |

![About panel on the Mac app examined for this guide](../docs/images/muse-about.png)

![Cropped message composer in the native Muse Mac app](../docs/images/muse-composer.png)

## Install and update

**macOS 15+ on Apple Silicon**. In Terminal, download and run the installer. Rerun the same commands to update. Add the PATH line to your shell profile for future terminals.

```sh
installer=$(mktemp)
curl -fsSL https://github.com/clonn/muse-ai-cli/releases/latest/download/install.sh -o "$installer" && /bin/sh "$installer"
rm -f "$installer"
export PATH="$HOME/.local/bin:$PATH"
muse-ai --version
```

Homebrew users can run `brew tap clonn/muse-ai-cli https://github.com/clonn/muse-ai-cli`, then `brew install clonn/muse-ai-cli/muse-ai`. To update, run `brew update && brew upgrade clonn/muse-ai-cli/muse-ai`.

**Windows 11 x64**. Run in Windows PowerShell. The installer adds its folder to the user PATH. Reopen other terminals to pick up the change.

```powershell
$installer = Join-Path $env:TEMP 'muse-ai-install.ps1'
Invoke-WebRequest https://github.com/clonn/muse-ai-cli/releases/latest/download/install.ps1 -OutFile $installer
& $installer
muse-ai --version
```

If PowerShell script execution is restricted, download the ZIP, compare `Get-FileHash .\muse-ai-windows-x64.zip` with SHA256SUMS and extract both executables into one folder. Run `.\muse-ai.exe doctor` there. To update, extract the new ZIP into the same folder while the CLI is closed. macOS users can verify the tarball with `shasum -a 256`. Both installers pin the archive hash. [Release downloads](https://github.com/clonn/muse-ai-cli/releases/latest)

Runtime requirements are the built-in OS frameworks, a logged-in desktop and a supported browser. macOS uses Safari, Chrome or Edge and requires Accessibility permission to inspect the browser. Windows uses Edge or Chrome and the built-in .NET Framework. The archives include everything else. Go, Swift and the .NET SDK are build tools only. The executable uses the official browser session for first use.

## First run and account settings

Run `muse-ai` or a desktop command. If a signed-in Muse chat is visible, the CLI continues. Otherwise it opens the official site when needed. Complete sign-in in your browser and leave the chat tab selected. The CLI recognizes the chat field on an HTTPS muse.ai document. The local receipt contains the browser identifier and the time of verification. Credentials and cookies stay with the browser. For images, use the project-key command above.

| Command | Behavior |
| --- | --- |
| `muse-ai auth status` | Observe the current browser state, including when the site or chat is unavailable. |
| `muse-ai --timeout 60 auth login` | Open the site if needed and wait up to 60 seconds for the chat. The default is 180 seconds. |
| `muse-ai auth logout` | Choose Log out on the official site. Wait for its sign-in control to appear before forgetting the receipt. If the site redirects or uses an unrecognized label, verification can time out. |
| `muse-ai auth forget` | Remove the local browser receipt. |
| `muse-ai data clear` | Remove the CLI-saved model key, session, error and report receipts. Browser sign-out is separate. |
| `muse-ai doctor` | Show the OS, helper, permissions, visible sign-in state and latest CLI error code. |
| `muse-ai doctor --report` | Submit a diagnostic issue. |
| `muse-ai --report-errors app list` | Report a failure of this invocation. |
| `muse-ai --help` | List common commands. Use `muse-ai help native` for platform commands. |

Issue reports contain only the CLI version, OS/architecture and a predefined diagnostic code. With an issue-capable GH_TOKEN, GITHUB_TOKEN or an existing GitHub CLI login, the CLI submits to this repository. Otherwise it opens a prefilled GitHub draft for you to review and submit. The CLI prints the resulting status. Local data lives in `~/Library/Application Support/muse-ai-cli` or `%APPDATA%\muse-ai-cli`.

## Agent integrations

Register the stdio MCP server after installing the CLI. Use the full executable path if your host does not inherit the terminal PATH.

```sh
codex mcp add muse-ai -- muse-ai mcp
claude mcp add --transport stdio muse-ai -- muse-ai mcp
```

The MCP tools are `doctor`, `auth_status`, `app_list` and `window_list`. Complete the browser login from Terminal before requesting desktop data. The repository also ships Codex and Claude plugin manifests, a project MCP configuration and a [desktop usage skill](../skills/muse-ai/SKILL.md). To load it as a local Claude Code plugin, run `claude --plugin-dir /path/to/muse-ai-cli`. Use either plugin loading or manual MCP registration to avoid duplicate entries.

## Other commands

| Task | Command |
| --- | --- |
| Check calendar access | `muse-ai access status calendar` |
| Ask macOS for access | `muse-ai access request calendar` (also accepts `reminders` and `contacts`) |
| List calendar events | `muse-ai calendar list 2026-12-01T00:00:00Z 2027-01-01T00:00:00Z` |
| Read incomplete reminders or search contact names | `muse-ai reminders list`, `muse-ai contacts search NAME` |
| Browse the bilingual feature catalog | `muse-ai features desktop` |
| Inventory an installed Muse bundle | `muse-ai inspect /Applications/Muse.app` |
| Display all command forms | `muse-ai --help` |

The optional Markdown adapter loads the editor supplied with **Muse 16.1 build 1137910674**. Export it from your own installation once and pass the saved file to render Markdown locally.

```sh
muse-ai editor export ./muse-editor.html
printf '# Hello\n' | muse-ai markdown render - ./muse-editor.html
```


[macOS bundle analysis](../ANALYSIS.md)

## Build from source

Install Go 1.23+ for the CLI. On macOS, build the helper with the Swift toolchain and macOS 15 SDK. On Windows, use the .NET SDK with .NET Framework 4.8 reference assemblies. Keep the matching helper next to the Go executable.

```sh
swift build -c release
go build -o .build/muse-ai ./cli
cp .build/release/muse-ai .build/muse-ai-native-0.5.0
.build/muse-ai doctor
```

```powershell
dotnet build Windows/MuseCli.csproj -c Release
go build -o muse-ai.exe ./cli
Copy-Item Windows/bin/Release/net48/muse-ai.exe muse-ai-native-0.5.0.exe
.\muse-ai.exe doctor
```

## Run the checks

Pushes and pull requests run the macOS and Windows source checks. For one run that also downloads, reinstalls and tests the latest published CLI on both platforms, open **Actions → Platform checks → Run workflow** on `main`, or run `gh workflow run test.yml --ref main`. The default suite runs without a Meta key. Select `live_models` only to make one billable text request and one image request using the repository's `MODEL_API_KEY` Actions secret. [Platform checks](https://github.com/clonn/muse-ai-cli/actions/workflows/test.yml)

To test your installed v0.5.0 binary, run the command for your OS from the repository root with Python 3. It uses a temporary profile, checks the native helper, MCP replies and missing-key behavior, and reads both frames from the generated AVI.

macOS

```sh
python3 Tests/cli_smoke.py "$(command -v muse-ai)" --expected-version 0.5.0
```

Windows PowerShell

```powershell
python Tests/cli_smoke.py (Get-Command muse-ai.exe).Source --expected-version 0.5.0
```

Run `go test -run TestExplicitModelPrompts -v ./cli` to check the English and Chinese prompt payloads with mock replies. Native desktop checks use an owned window. The macOS fixture requires Accessibility and Screen Recording permissions.
