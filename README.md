# muse-ai CLI

Welcome new members to your developer group with `muse-ai "Write a short welcome for our developer group."`. Save an illustration for the post or turn two screenshots into a four-second clip. Text and images use Meta’s Model API. Video assembly runs locally. The release includes its desktop helper and runs independently of Muse.app.

[繁體中文](README.zh-Hant.md) · [Installation guide](https://clonn.github.io/muse-ai-cli/)

![Project illustration of a blue terminal with a draft, a landscape print and film frames](docs/images/muse-ai-studio.webp)

**Version note**. The installers below download v0.3.1. In the 0.4.0 development build, `muse-ai login` connects to [Muse in your browser](https://muse.ai/). Direct questions go to the selected chat. Read replies there. For Model API access in 0.4.0, use `muse-ai api login` and `muse-ai prompt "QUESTION"`.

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
muse-ai "Write a short welcome for our developer group."
muse-ai 幫我寫兩句開發者社群的歡迎詞
```

The answer appears in your terminal. To save an illustration for the same post, choose a new filename:

```sh
muse-ai image generate --output welcome.png "A small robot welcoming developers to a meetup."
```

For desktop work, run `muse-ai doctor` to see which permissions are available. You can capture a specific window or edit a draft in another app and read back the result. Desktop commands use a separate Muse browser sign-in and guide you through it on first use.

![A Mac draft field showing the text that the CLI wrote and read back](docs/images/mac-draft.png)

For video assembly, desktop commands, MCP, plugins, building from source and CI, see the [developer and advanced usage guide](guides/developer.md).

Agents can run the same commands with the [muse-ai skill](skills/muse-ai/SKILL.md). After installation, `muse-ai --version` prints `muse-ai 0.3.1` for v0.3.1. [View both installer checks for this release](https://github.com/clonn/muse-ai-cli/actions/runs/49442008798).
