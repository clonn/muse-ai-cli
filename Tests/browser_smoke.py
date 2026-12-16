"""Run a real macOS CLI against a local stand-in for its browser helper."""
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile


HELPER = """#!/usr/bin/env python3
import json
from pathlib import Path
import sys

action = sys.argv[2]
opened = Path("opened")
if action == "open":
    opened.touch()
    print('{}')
elif action == "probe":
    state = "signed_in" if opened.exists() else "no_visible_muse_tab"
    print(json.dumps(dict(browser="fixture", state=state)))
elif action == "send" and sys.argv[3:] == ["fixture"]:
    with open("messages", "a") as file:
        file.write(json.dumps(sys.stdin.read()) + "\\n")
    print(json.dumps(dict(state=Path("result").read_text())))
else:
    sys.exit(1)
"""


def check_browser(executable, root):
    cli = root / "muse-ai"
    shutil.copy2(executable, cli)
    version = subprocess.check_output([cli, "--version"], text=True).split()[1]
    helper = root / ("muse-ai-native-" + version)
    helper.write_text(HELPER)
    helper.chmod(0o700)
    env = dict(os.environ, HOME=str(root), MODEL_API_KEY="")

    def run(*args, success=True):
        result = subprocess.run([cli, *args], cwd=root, env=env, capture_output=True,
                                timeout=10, text=True)
        assert (result.returncode == 0) == success, (args, result.stderr)
        return result.stdout

    assert json.loads(run("login"))["verified_now"]
    assert (root / "opened").exists()
    saved = root / "Library/Application Support/muse-ai-cli/session.json"
    assert set(json.loads(saved.read_text())) == {"browser", "last_verified_at"}
    assert not saved.with_name("model-login.json").exists()
    result = root / "result"
    result.write_text("submitted")
    english = "Write a short welcome for our developer group."
    chinese = "幫我寫兩句開發者社群的歡迎詞"
    for message in (english, chinese):
        assert "Submitted" in run(message)
    run("Write", "a", "short", "welcome.")
    for state in ("draft", "unconfirmed"):
        result.write_text(state)
        run(state, success=False)
    run("prompt", "fixture", success=False)
    messages = (root / "messages").read_text().splitlines()
    assert list(map(json.loads, messages)) == [english, chinese, "Write a short welcome.", "draft", "unconfirmed"]
    result.write_text("submitted")
    for args in [("connectors",), ("calls",), ("appointments",), ("video",),
                 ("appointments", "search", "台北 週五"), ("calls", "prepare", "check hours"),
                 ("video", "edit", "trim 3 seconds"), ("permissions", "ask", "what changed?"),
                 ("devices", "ask", "which ones?"), ("files", "ask", "list attachments")]:
        before = (root / "messages").read_text()
        preview = json.loads(run(args[0], "--preview", *args[1:]))
        assert not preview["submitted"] and before == (root / "messages").read_text()
        assert "Submitted" in run(*args)
        assert json.loads((root / "messages").read_text().splitlines()[-1]) == preview["prompt"]
    result.write_text("draft")
    run("calls", success=False)
    print("PASS: mock browser login, receipt, direct prompts, draft and uncertain submission")


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as directory:
        check_browser(Path(sys.argv[1]).resolve(), Path(directory))
