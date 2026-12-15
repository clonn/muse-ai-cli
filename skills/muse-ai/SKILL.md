---
name: muse-ai
description: Use the installed muse-ai CLI to draft text, diagnose desktop access, find an app window or fill a draft through native accessibility controls.
---
For a writing request, run the installed CLI directly with the user's text as a single argument. For example:

```sh
muse-ai "Write a short welcome for our developer group."
muse-ai 幫我寫兩句開發者社群的歡迎詞
```

Return the answer printed by the CLI. If the model key is missing, have the user run `muse-ai login` in their terminal. The MCP server exposes desktop tools. Use the CLI executable for text prompts.

For desktop work, run muse-ai doctor and muse-ai auth status. If sign-in is required, ask the desktop owner to complete muse-ai auth login in a terminal. The CLI uses their visible browser session.
Use app list and window list --pid PID to identify the specific target. Read ui tree PID immediately before using ui set or ui press and supply its snapshot and element path. Read the tree again to verify the intended effect. Confirm the intended destination and text before publishing externally. The app may move itself to the front. Use a new pathname for window capture.
For MCP use the muse-ai stdio server. It exposes doctor, auth_status, app_list and window_list. Use the terminal for field edits and button actions. Only request issue submission when the user asks to report a problem.
