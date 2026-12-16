---
name: muse-ai
description: Use the installed muse-ai CLI to draft text, diagnose desktop access, find an app window or fill a draft through native accessibility controls.
---
Check `muse-ai --version` first. In 0.5.0, direct questions send a message to the selected Muse browser chat. Confirm the intended conversation and message with the user before sending. Run `muse-ai login` to verify the browser session. For example:

```sh
muse-ai "Write a short welcome for our developer group."
muse-ai 幫我寫兩句開發者社群的歡迎詞
```

Report the submission status and direct the user to the browser for the reply. Check the draft and conversation before retrying an uncertain submission. Version 0.3.1 uses the Model API for direct prompts and `login`. For explicit API requests in 0.5.0, use `muse-ai api login` and `muse-ai prompt "QUESTION"`. The MCP server exposes desktop tools. Use the CLI executable for text prompts.

For interactive use, run `muse-ai` in a TTY. Paste one image or text with Ctrl+V, Option+V on macOS, or `/paste`. Keep the image on the clipboard until submission. Enter sends immediately. Use `/yolo` to toggle local send confirmation, `/exit` to quit.

For desktop work, run muse-ai doctor and muse-ai auth status. If sign-in is required, ask the desktop owner to complete muse-ai auth login in a terminal. The CLI uses their visible browser session.
Use app list and window list --pid PID to identify the specific target. Read ui tree PID immediately before using ui set or ui press and supply its snapshot and element path. Read the tree again to verify the intended effect. Confirm the intended destination and text before publishing externally. The app may move itself to the front. Use a new pathname for window capture.
For MCP use the muse-ai stdio server. It exposes doctor, auth_status, app_list and window_list. Use the terminal for field edits and button actions. Only request issue submission when the user asks to report a problem.

In 0.5.0, `permissions`, `devices` and `files list DIR` inspect the local computer. On Mac, add `open` to permissions, devices, files or connectors to open the corresponding settings page in running Muse.app. This requires Accessibility. The seven TUI shortcuts and bare CLI commands `connectors`, `calls`, `appointments` and `video` send browser messages. Use `muse-ai appointments --preview search "Friday afternoon"` to inspect a request offline. Report a submission separately from the outcome. Check the browser for any required approval.
