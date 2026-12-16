"""Check the public executable in a temporary user profile, without external accounts."""
import argparse
import json
import os
from pathlib import Path
import re
import struct
import subprocess
import sys
import tempfile

IMAGES = Path(__file__).resolve().parents[1] / "docs" / "images"


def check_cli(executable, expected_version, root):
    env = dict(os.environ, HOME=str(root), USERPROFILE=str(root), APPDATA=str(root),
               XDG_CONFIG_HOME=str(root), MODEL_API_KEY="")
    state = root / ("Library/Application Support" if sys.platform == "darwin" else "") / "muse-ai-cli"
    state.mkdir(parents=True)
    sentinel = state / "unrelated.txt"
    sentinel.write_text("keep")

    def run(*args, stdin="", success=True):
        result = subprocess.run([executable, *args], input=stdin, text=True, encoding="utf-8",
                                capture_output=True, timeout=45, env=env, cwd=root)
        if (result.returncode == 0) != success:
            raise RuntimeError(f"Unexpected exit {result.returncode} for {args[0]}: {result.stderr}")
        return result.stdout

    version_line = run("--version").strip()
    assert re.fullmatch(r"muse-ai [0-9]+\.[0-9]+\.[0-9]+", version_line), version_line
    version = version_line.split()[1]
    if expected_version:
        assert version == expected_version, (version, expected_version)
    browser_login = tuple(map(int, version.split("."))) >= (0, 4, 0)
    if tuple(map(int, version.split("."))) >= (0, 3, 0):
        # With redirected stdin, login must fail promptly instead of opening a
        # browser, consuming a piped secret or replacing an existing key.
        login_file = state / "model-login.json"
        prefix = ["api"] if browser_login else []
        run(*prefix, "login", stdin="fixture-key\n", success=False)
        assert not login_file.exists()
        login_file.write_text(json.dumps("fixture-key"))
        run(*prefix, "logout")
        assert not login_file.exists()
    doctor = json.loads(run("doctor"))
    assert doctor["version"] == version and doctor["native_helper"] == "ready"
    status = json.loads(run("auth", "status"))
    assert status["state"] in {"signed_in", "signed_out", "no_visible_muse_tab", "unverified_muse_page",
                               "browser_unavailable", "accessibility_required"}
    assert status["verified_now"] == (status["state"] == "signed_in")

    if "appointments" in run("--help"):
        assert json.loads(run("permissions"))["scope"] == "local_desktop"
        assert json.loads(run("devices"))["state"] == status["state"]
        folder = root / "test folder"
        folder.mkdir()
        (folder / "草稿.txt").write_text("unshared")
        assert json.loads(run("files", "list", str(folder)))["entries"] == [
            {"name": "草稿.txt", "type": "file"}]
        for name in ("connectors", "video", "calls", "appointments"):
            preview = json.loads(run(name, "--preview"))
            assert preview["submitted"] is False and "Read only" in preview["prompt"]
        run("calls", "dial", "fixture", success=False)
        run("appointments", "search", success=False)
        run("files", "list", "missing-folder", success=False)

    requests = [
        {"id": 1, "method": "initialize", "params": {"protocolVersion": "2025-11-25"}},
        {"method": "notifications/initialized"},
        {"id": 2, "method": "tools/list"},
        {"id": 3, "method": "tools/call", "params": {"name": "doctor", "arguments": {}}},
    ]
    stream = "".join(json.dumps(dict(item, jsonrpc="2.0")) + "\n" for item in requests)
    replies = [json.loads(line) for line in run("mcp", stdin=stream).splitlines()]
    assert [reply["id"] for reply in replies] == [1, 2, 3]
    assert replies[0]["result"]["serverInfo"]["version"] == version
    assert {"auth_status", "doctor", "app_list", "window_list"} <= {
        t["name"] for t in replies[1]["result"]["tools"]}
    call = replies[2]["result"]
    assert not call["isError"] and json.loads(call["content"][0]["text"])["native_helper"] == "ready"

    out = root / "test.avi"
    args = ("video", "assemble", "--output", str(out),
            str(IMAGES / "mac-window.png"), str(IMAGES / "mac-draft.png"))
    clip = json.loads(run(*args))
    raw = out.read_bytes()
    assert clip["frames"] == 2 and clip["seconds"] == 4
    assert raw[:4] == b"RIFF" and raw[8:12] == b"AVI "
    assert struct.unpack_from("<I", raw, 4)[0] == len(raw) - 8
    # Read the actual MJPEG frame chunks independently of the CLI's JSON receipt.
    pos = raw.index(b"movi") + 4
    for _ in range(2):
        assert raw[pos:pos + 4] == b"00dc"
        length = struct.unpack_from("<I", raw, pos + 4)[0]
        frame = raw[pos + 8:pos + 8 + length]
        assert frame.startswith(b"\xff\xd8") and frame.endswith(b"\xff\xd9")
        pos += 8 + length + length % 2
    assert raw[pos:pos + 4] == b"idx1"
    run(*args, success=False)
    assert out.read_bytes() == raw

    run("prompt", "fixture", success=False)
    assert (state / "error.json").is_file()
    if not browser_login and tuple(map(int, version.split("."))) >= (0, 3, 1):
        for args in [("Write a short welcome for our developer group.",), ("幫我寫兩句開發者社群的歡迎詞",), ("Write", "a", "short", "welcome")]:
            run(*args, success=False)
            assert json.loads((state / "error.json").read_text())["code"] == "image_auth_required"
    png = root / "missing-key.png"
    run("image", "generate", "--output", str(png), "fixture", success=False)
    assert not png.exists()
    assert json.loads((state / "error.json").read_text())["code"] == "image_auth_required"
    assert json.loads(run("data", "clear"))["local_data_cleared"]
    assert not (state / "error.json").exists() and sentinel.read_text() == "keep"
    print(f"{version_line} passed CLI, native helper, auth status, MCP, AVI, missing-key and data-clear checks.")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("executable", type=Path)
    parser.add_argument("--expected-version")
    options = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="muse-cli-smoke-") as folder:
        check_cli(options.executable.resolve(), options.expected_version, Path(folder))
