# muse-ai-cli

[繁體中文](README.zh-Hant.md)

`muse-ai` is an independent macOS command-line tool for working with app windows and accessibility controls. Find a running app, capture one window, read its UI tree, and set a text field or press an accessible button. Most commands return JSON for use in scripts. Desktop operations run locally without Muse.app or a Meta account.

## Install

The prebuilt release supports **Apple Silicon Macs running macOS 15 or later**.

```sh
brew tap clonn/muse-ai-cli https://github.com/clonn/muse-ai-cli
brew install clonn/muse-ai-cli/muse-ai
muse-ai --version
muse-ai doctor
```

### Install without Homebrew

Download the archive and its checksum from the same release. This example installs v0.1.0 under your user account. [Release files](https://github.com/clonn/muse-ai-cli/releases/tag/v0.1.0)

```sh
(
  set -eu
  work=$(mktemp -d)
  trap 'rm -rf "$work"' EXIT
  cd "$work"
  release=https://github.com/clonn/muse-ai-cli/releases/download/v0.1.0
  curl -fL -O "$release/muse-ai-macos-arm64.tar.gz"
  curl -fL -O "$release/SHA256SUMS"
  shasum -a 256 -c SHA256SUMS
  tar -xzf muse-ai-macos-arm64.tar.gz
  mkdir -p "$HOME/.local/bin"
  install -m 755 muse-ai "$HOME/.local/bin/muse-ai"
)
"$HOME/.local/bin/muse-ai" --version
```

To use the short command in zsh, add `export PATH="$HOME/.local/bin:$PATH"` to `~/.zshrc` and open a new terminal. The binary is ad-hoc signed. Building from source is also available for environments that require a locally built executable.

### Build from source

With the macOS SDK and a Swift toolchain installed (tested with Swift 6.1.2):

```sh
git clone https://github.com/clonn/muse-ai-cli.git
cd muse-ai-cli
git checkout v0.1.0
swift build -c release
.build/release/muse-ai --version
```

## First window capture

1. Run `muse-ai doctor`. For window capture, enable **Screen Recording** for the requesting process under **System Settings → Privacy & Security**. For UI inspection and interaction, enable **Accessibility**. Reopen the terminal if macOS asks.
2. Run `muse-ai app list` and copy the PID of an app with an open window.
3. List that app's windows and capture just one. Replace the example IDs with the ones returned on your Mac. Choose a new output filename.

```sh
muse-ai window list --pid 12345
muse-ai window capture 67890 ./window.png
```

## Interact with an app

`ui tree` returns the target app's focused window as a JSON tree. For a writable field, pass its `path` and the top-level `snapshot` from that same response to `ui set`. Read the tree again after each action. If the tree changes before an action, the CLI rejects the stale snapshot.

```sh
muse-ai ui tree 12345
muse-ai ui set 12345 SNAPSHOT ELEMENT_PATH "Review this draft"
muse-ai ui tree 12345
```

`ui press PID SNAPSHOT ELEMENT_PATH` requests the control's native press action. These commands address accessibility elements directly, so they can work while another app is in front. An app can still bring itself forward in response. A successful action receipt means macOS accepted the request. Inspect the resulting UI to confirm the effect.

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

## Scope

This release provides desktop and local-service commands. Chat synchronization was tested by operating the signed-in Muse website through Chrome's accessibility interface. Direct Muse account login, a standalone chat command, and model inference are outside this release. The feature catalog also describes capabilities observed in Muse.app, with a status field for each entry. [Technical findings](ANALYSIS.md)

For Homebrew installs, upgrade with `brew update && brew upgrade clonn/muse-ai-cli/muse-ai` and uninstall with `brew uninstall clonn/muse-ai-cli/muse-ai`. For a manual install, remove `~/.local/bin/muse-ai`.
