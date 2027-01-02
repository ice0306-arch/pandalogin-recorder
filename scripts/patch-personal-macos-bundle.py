#!/usr/bin/env python3
"""Apply the reviewed source changes to the pinned upstream macOS bundle.

Usage: patch-personal-macos-bundle.py APP_PATH BUN_BINARY
Native WebKit/Bun libraries are reused from official v0.0.44 without changes.
This script refuses other versions or an unexpected compiled login module.
Sign the resulting bundle again after copying the backend and native launcher.
"""
import json
import pathlib
import plistlib
import subprocess
import sys

app = pathlib.Path(sys.argv[1]).resolve()
bun = sys.argv[2]
root = pathlib.Path(__file__).resolve().parent.parent
revision = 10
display_name = f"PandaLogin Recorder v{revision}"
resources = app / "Contents/Resources"
version_path = resources / "version.json"
version = json.loads(version_path.read_text())
assert version["version"] == "0.0.44", "only upstream v0.0.44 is supported"
bundle_path = resources / "app/bun/index.js"
bundle = bundle_path.read_text()

def replace_once(old, new):
    global bundle
    assert bundle.count(old) == 1, f"unexpected bundle shape: {old[:80]}"
    bundle = bundle.replace(old, new)

# Transpile the actual helper source, binding to the existing bundle's proxy
# singleton rather than bundling a second independent proxy gate.
helper = (root / "desktop/src/bun/pandalive-login.ts").read_text()
helper = helper.replace('import { proxiedFetch } from "./proxy-gate";', "")
helper = helper.replace("export async function", "async function")
compiled = subprocess.run([
    bun, "-e", "let s=await Bun.stdin.text();console.log(new Bun.Transpiler({loader:'ts',target:'bun'}).transformSync(s));"
], input=helper, text=True, capture_output=True, check=True).stdout
replace_once("var LOGIN_WINDOW2 = { width: 480, height: 760 };", compiled + "\nvar LOGIN_WINDOW2 = { width: 480, height: 760 };")
replace_once(
    "const frame = { x: 0, y: 0, width: LOGIN_WINDOW2.width, height: LOGIN_WINDOW2.height };",
    'const size = platform === "pandalive" ? {width:1360,height:850} : LOGIN_WINDOW2;\n    const frame = {x:0,y:0,...size};',
)
old = """          if (!fresh) {
            capturePending = false;
            return;
          }
          try {"""
replace_once(old, """          if (!fresh) {
            capturePending = false;
            return;
          }
          if (platform === "pandalive" && (await checkPandaLiveLogin(fresh)) !== true) {
            capturePending = false;
            return;
          }
          if (settled) return;
          try {""")
replace_once("const cookies = captureCookies(login, held);", """let cookies = captureCookies(login, held);
      if (platform === "pandalive" && cookies) {
        const signedIn = await checkPandaLiveLogin(cookies);
        if (signedIn === null) return "failed";
        if (!signedIn) cookies = null;
        if (!(await daemonHasLogin(session, platform))) return "skipped";
      }""")
# Compile the menu helper from the same source covered by desktop tests.
backup = (root / "desktop/src/bun/streamer-backup.ts").read_text().replace("export ", "")
compiled_backup = subprocess.run([
    bun, "-e", "let s=await Bun.stdin.text();console.log(new Bun.Transpiler({loader:'ts',target:'bun'}).transformSync(s));"
], input=backup, text=True, capture_output=True, check=True).stdout
replace_once('setApplicationMenu([',
    'var {runStreamerBackup,streamerBackupMenu}=(()=>{\n' + compiled_backup +
    '\nreturn {runStreamerBackup,streamerBackupMenu};})();\nsetApplicationMenu([')
replace_once('    label: "Edit",', '    ...streamerBackupMenu,\n  },\n  {\n    label: "Edit",')
replace_once('  const action = event.data?.action ?? "";\n  if (action === "quit")',
    '  const action = event.data?.action ?? "";\n  if (action.startsWith("streamer-backup-"))\n    void runStreamerBackup(session, {home: paths.home, openFileDialog, showMessageBox}, action);\n  if (action === "quit")')
replace_once('avatarUrl: avatars && doc.avatar_url || undefined,',
    'avatarUrl: avatars && doc.avatar_url || undefined,\n        stoppedByUser: doc.stopped_by_user ?? false,')
replace_once('finishRecording: (ref) => mutate(Subjects.streamerFinishRecording, refPayload(ref)),',
    'stopCurrentRecording: (ref) => mutate("streamer.stop_current", refPayload(ref)),\n      resumeCurrentRecording: (ref) => mutate("streamer.resume_current", refPayload(ref)),\n      finishRecording: (ref) => mutate(Subjects.streamerFinishRecording, refPayload(ref)),')
bundle = bundle.replace("VodLabs Recorder", display_name)
bundle_path.write_text(bundle)

version.update(channel="dev", name="PandaLoginRecorder", displayName=display_name,
               identifier="local.pandalogin.recorder", baseUrl="", personalRevision=revision)
version_path.write_text(json.dumps(version))
plist_path = app / "Contents/Info.plist"
with plist_path.open("rb") as f:
    info = plistlib.load(f)
info.update(CFBundleExecutable="PandaLoginLauncher", CFBundleIdentifier="local.pandalogin.recorder",
            CFBundleName="PandaLogin Recorder", CFBundleDisplayName=display_name,
            CFBundleVersion=f"44.{revision}", LSMinimumSystemVersion="14.0")
# Original personal-build artwork, independent of upstream branding.
info["CFBundleIconFile"] = "AppIcon.icns"
with plist_path.open("wb") as f:
    plistlib.dump(info, f)
(resources / "AppIcon.icns").write_bytes((root / "desktop/assets/pandalogin-icon.icns").read_bytes())
html_path = resources / "app/views/mainview/index.html"
html_path.write_text(html_path.read_text().replace("VodLabs Recorder", "PandaLogin Recorder"))
for name in ["PANDA-LOGIN-README.ko.md", "PANDA-LOGIN-VALIDATION.md"]:
    (resources / "app" / name).write_bytes((root / name).read_bytes())
print("Applied verified PandaLive login changes to", app)

subprocess.run([sys.executable, str(root / "scripts/patch-personal-dashboard.py"), str(app), bun], check=True)
