# muse-ai CLI

Use Muse from your terminal on Mac or Windows. Ask for a draft, save an image, or capture an app window for a bug report. This independent CLI uses Meta’s Model API for text and images and your operating system for desktop tasks. You can use it without installing Muse.app.

[繁體中文](README.zh-Hant.md) · [Installation guide](https://clonn.github.io/muse-ai-cli/)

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

## Connect once

```sh
muse-ai login
```

Your browser opens Meta’s **API keys** page. Sign in, choose **Create API key**, and copy the key. Return to the terminal, paste it at the hidden prompt and press Enter. The CLI checks the key and remembers it on this computer. When you see **Connected to Meta**, you can close the browser. Text and image requests use your Meta project’s billing. [Meta’s account guide](https://dev.meta.ai/help/api-keys/create-api-key)

## Try it

```sh
muse-ai prompt "Write two friendly sentences welcoming new members to our developers group."
```

The answer appears in your terminal. To save an illustration for the same post, choose a new filename:

```sh
muse-ai image generate --output welcome.png "A small robot welcoming developers to a meetup."
```

For desktop work, run `muse-ai doctor` to see which permissions are available. You can capture a specific window or edit a draft in another app and read back the result. Desktop commands use a separate Muse browser sign-in and guide you through it on first use.

![A Mac draft field showing the text that the CLI wrote and read back](docs/images/mac-draft.png)

For video assembly, desktop commands, MCP, plugins, building from source and CI, see the [developer and advanced usage guide](guides/developer.md).
