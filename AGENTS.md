# Project conventions

Build features around the public `muse-ai` command. Prefer a release that works on a clean OS without Muse.app, compilers, package managers or separately installed runtimes. Bundle any native helper that the OS requires.

Use REA's behavior-first approach to study the installed Mac app. Record the app build, a concrete observable result, and the matching public OS or documented service API. Keep observed app behavior separate from implemented CLI behavior. Optional adapters that need Muse.app or its resources must name that dependency.

Test the distributed CLI through its normal entry point. Check the result of each action, including the resulting file or visible UI state. Test supported releases on macOS and Windows. Identify mock, platform and live-service coverage separately. Keep account credentials and private desktop content out of examples, screenshots and issue reports.

Start the English and Traditional Chinese READMEs with concrete usage scenarios. Show actual CLI output or an owned test window. Keep install, update and platform requirements in sync with the release guide.
