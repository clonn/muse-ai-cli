"""Exercise muse-ai against a temporary, owned AppKit window on a logged-in Mac."""
import json
from pathlib import Path
import plistlib
import subprocess
import sys
import tempfile
import time

CLI = str(Path(sys.argv[1] if len(sys.argv) > 1 else ".build/release/muse-ai").resolve())
FIXTURE = """
import AppKit

class Target: NSObject {
    @objc func mark(_ sender: Any?) {
        FileManager.default.createFile(atPath: CommandLine.arguments[1], contents: Data("pressed".utf8))
    }
}
let app = NSApplication.shared
app.setActivationPolicy(.accessory)
let window = NSWindow(contentRect: NSRect(x: 40, y: 40, width: 340, height: 150),
                      styleMask: [.titled, .closable], backing: .buffered, defer: false)
window.title = "Muse CLI test fixture"
let field = NSTextField(string: "fixture initial value")
field.frame = NSRect(x: 16, y: 80, width: 290, height: 30)
let target = Target()
let button = NSButton(title: "Confirm fixture", target: target, action: #selector(Target.mark(_:)))
button.frame = NSRect(x: 16, y: 25, width: 160, height: 32)
window.contentView!.addSubview(field)
window.contentView!.addSubview(button)
app.finishLaunching()
window.makeKeyAndOrderFront(nil)
app.activate(ignoringOtherApps: true)
app.run()
"""

def result(*args):
    return json.loads(subprocess.check_output([CLI, *args], text=True, timeout=15))

def test():
    permissions = result("doctor")
    if not (permissions["screen_recording"] and permissions["accessibility"]):
        raise SystemExit("This test needs pre-existing Screen Recording and Accessibility permissions.")
    with tempfile.TemporaryDirectory(prefix="muse-cli-fixture-") as directory:
        root = Path(directory)
        contents = root / "Fixture.app" / "Contents"
        executable = contents / "MacOS" / "Fixture"
        executable.parent.mkdir(parents=True)
        (contents / "Info.plist").write_bytes(plistlib.dumps({
            "CFBundleIdentifier": "org.example.MuseCLITestFixture",
            "CFBundlePackageType": "APPL", "CFBundleExecutable": "Fixture",
            "CFBundleName": "Fixture", "CFBundleVersion": "1", "LSUIElement": True}))
        source = root / "main.swift"
        source.write_text(FIXTURE)
        subprocess.run(["xcrun", "swiftc", str(source), "-o", str(executable)], check=True)
        marker = root / "pressed"
        proc = subprocess.Popen([str(executable), str(marker)])
        try:
            pid = str(proc.pid)
            windows = []
            for _ in range(50):
                windows = result("window", "list", "--pid", pid)
                if windows:
                    break
                time.sleep(.1)
            window = next(w for w in windows if w["title"] == "Muse CLI test fixture")
            png = root / "fixture.png"
            result("window", "capture", str(window["id"]), str(png))
            assert png.read_bytes().startswith(b"\x89PNG\r\n\x1a\n")
            tree = result("ui", "tree", pid)
            field = next(x for x in tree["nodes"] if x["role"] == "AXTextField")
            result("ui", "set", pid, tree["snapshot"], field["path"], "fixture changed")
            after = result("ui", "tree", pid)
            assert any(x.get("value") == "fixture changed" for x in after["nodes"])
            button = next(x for x in after["nodes"] if x["title"] == "Confirm fixture")
            stale = subprocess.run([CLI, "ui", "press", pid, tree["snapshot"], button["path"]], capture_output=True)
            assert stale.returncode != 0 and not marker.exists()
            # The test application may settle after its value changes. Re-observe only
            # when the CLI explicitly rejected the action before dispatch.
            for _ in range(4):
                fresh = result("ui", "tree", pid)
                button = next(x for x in fresh["nodes"] if x["title"] == "Confirm fixture")
                press = subprocess.run([CLI, "ui", "press", pid, fresh["snapshot"], button["path"]],
                                       capture_output=True, text=True, timeout=15)
                if press.returncode == 0:
                    break
                if "Window or element tree changed" not in press.stderr or marker.exists():
                    raise RuntimeError(press.stderr)
            else:
                raise RuntimeError("Could not obtain a stable test window.")
            for _ in range(30):
                if marker.exists():
                    break
                time.sleep(.1)
            assert marker.read_text() == "pressed"
            print("PASS: owned window enumeration, PNG capture, AX tree, read/write, stale snapshot, button press")
        finally:
            proc.terminate()
            proc.wait(timeout=10)

if __name__ == "__main__":
    test()
