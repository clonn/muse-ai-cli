---
name: muse-release
description: Maintain the English and Traditional Chinese muse-ai installation site when publishing a version.
---
Read the repository README in both languages and check the current tag, supported operating systems and actual release assets. Use an existing published release for the offline fallback.
1. Edit both translations in scripts/build-site.py for changed requirements or command syntax. Render with python3 scripts/build-site.py.
2. Test the install and update commands against a staging folder on each supported OS. Exercise the examples against an owned window.
3. Publish the tag and its tested installers, archives and SHA256SUMS together. Keep installer asset names stable for releases/latest/download links.
4. The Release guide workflow renders and deploys both languages from main after the Published installers checks pass. Refresh the repository copy of docs/release.json with gh api repos/clonn/muse-ai-cli/releases/latest --jq '{tag_name, assets:[.assets[]|{name}]}'. Run python3 scripts/build-site.py again. Commit the fallback and generated pages to main.
5. Check both live Pages URLs, desktop and mobile layouts, copy buttons, each OS selection and the release-specific guide link. Verify the fallback with requests to api.github.com blocked.
