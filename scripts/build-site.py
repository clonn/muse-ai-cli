"""Render both languages as static, accessible HTML. Release assets are enhanced live."""
from pathlib import Path
from html import escape
import json
import re

root = Path(__file__).resolve().parents[1]
repo = 'https://github.com/clonn/muse-ai-cli'
published = json.loads((root/'docs/release.json').read_text(encoding='utf-8'))
tag = published['tag_name']
if not re.fullmatch(r'v[0-9]+[.][0-9]+[.][0-9]+', tag):
    raise ValueError('Unexpected release tag')
windows_ready = any(asset['name'] == 'install.ps1' for asset in published['assets'])
for zh in (False, True):
    def t(en, tw):
        return tw if zh else en
    lang = t('en', 'zh-Hant')
    def command(s):
        return '<div class="command"><pre><code>' + escape(s) + '</code></pre></div>'
    install = 'installer=$(mktemp)\ncurl -fsSL '+repo+'/releases/latest/download/install.sh -o "$installer" && /bin/sh "$installer"\nrm -f "$installer"\nexport PATH="$HOME/.local/bin:$PATH"\nmuse-ai --version'
    windows = '$installer = Join-Path $env:TEMP "muse-ai-install.ps1"\nInvoke-WebRequest '+repo+'/releases/latest/download/install.ps1 -OutFile $installer\n& $installer'
    example_0 = command('muse-ai doctor\nmuse-ai app list\nmuse-ai window list --pid 412\nmuse-ai window capture 821 draft.png')
    example_1 = command('muse-ai ui tree 412\nmuse-ai ui set 412 SNAPSHOT ELEMENT_PATH "Review this draft"\nmuse-ai ui tree 412')
    first_cmd = command('muse-ai prompt "Write a short welcome for our developer group."')
    video_cmd = command('muse-ai video assemble --output demo.avi --seconds 2 mac-window.png mac-draft.png')
    image_cmd = command('muse-ai image generate --output guide.png "Muse at a desktop terminal"')
    account = command("muse-ai auth login\nmuse-ai auth status\nmuse-ai doctor")
    content = f'''<!doctype html>
<html lang="{lang}"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>{t('muse-ai CLI | Desktop commands and installation','muse-ai CLI | 桌面操作與安裝指南')}</title>
<link rel="alternate" hreflang="en" href="./"><link rel="alternate" hreflang="zh-Hant" href="zh-hant.html"><link rel="stylesheet" href="site.css">
<body><a class="skip" href="#install">{t('Skip to installation','跳至安裝')}</a><header><a class="brand" href="./">muse-ai / cli</a><nav aria-label="{t('Main navigation','主選單')}">
<a href="#install">{t('Install','安裝')}</a><a href="#use">{t('Usage','用法')}</a><a href="{t('zh-hant.html','./')}" lang="{t('zh-Hant','en')}">{t('繁體中文','English')}</a><a href="{repo}">GitHub</a></nav></header>
<main><div class="hero"><div><h1>{t('Work with windows from your terminal.','在終端機操作桌面視窗。')}</h1><p>{t('Find a window, inspect its controls, and fill a draft using the accessibility tools built into your desktop.','用系統內建的輔助使用介面找到視窗、查看控制項，再將草稿填入指定欄位。')}</p>
<a href="#install">{t('Install muse-ai','安裝 muse-ai')}</a></div><figure class="hero-shot"><img src="images/mac-draft.png" width="720" height="408" alt="{t('Edited draft field and the real command receipt from a native Mac sample window','Mac 原生示範視窗中的草稿欄位、CLI 回執與讀回結果')}"></figure></div>
<div class="guide"><section id="install"><h2>{t('Install or update','安裝或更新')}</h2><p class="meta"><a id="release" href="{repo}/releases/tag/{tag}">{tag} {t('release notes and downloads','發行說明與下載')}</a></p>
<p>{t('Choose your platform. Run the installer again to update, then check the installed version.','選擇你的平台。更新時再執行一次安裝程式，然後檢查版本。')}</p>
<div class="platforms" hidden><button data-platform="mac" aria-pressed="true">macOS</button><button data-platform="win" aria-pressed="false">Windows</button></div>
<div id="mac"><h3>macOS</h3><p>{t('Apple Silicon, macOS 15 or later. Run in Terminal.','適用於 Apple Silicon、macOS 15 以上。在「終端機」執行。')}</p>{command(install)}</div>
<div id="win"><h3>Windows</h3><p id="win-state" {"hidden" if windows_ready else ""}>{t('See the release assets for the available Windows installer.','請查看發行檔案，確認此版本提供 Windows 安裝程式。')} <a href="{repo}/releases/latest">GitHub Releases</a></p><div id="win-command" {"" if windows_ready else "hidden"}><p>{t('Windows 11 x64. Open Windows PowerShell. If script execution is restricted, download the ZIP from the release and extract both executables together.','適用於 Windows 11 x64。開啟 Windows PowerShell。如果系統限制執行腳本，可從發行頁下載 ZIP 並將兩個執行檔一起解壓縮。')}</p>{command(windows)}</div></div></section>
<section><h2>{t('Ask your first question','輸入第一句 prompt')}</h2><p>{t('Set a Meta project key in MODEL_API_KEY, enter a question in quotes, and read the answer in your terminal. You can also ask for a short LINE post, review the draft, then send it in the intended chat.','將 Meta 專案金鑰設到 MODEL_API_KEY，在引號內輸入問題，就能在終端機讀到回答。也可以請它寫一則 LINE 短文，檢查草稿後再到指定社群傳送。')} <a href="https://dev.meta.ai/docs/authentication">{t('Get a project key','取得專案金鑰')}</a></p>{first_cmd}</section><section id="account"><h2>{t('First run and sign-in','首次登入')}</h2><p>{t('Starting with v0.2.0, run muse-ai auth login and complete sign-in in your browser. Keep the Muse chat visible. Use doctor to check permissions or auth status to check the browser session.','從 v0.2.0 起，執行 muse-ai auth login 後，在瀏覽器完成登入並保持聊天分頁可見。可用 doctor 檢查權限、用 auth status 查看瀏覽器狀態。')}</p>{account}</section>
<section id="use"><h2>{t('Capture a window','擷取指定視窗')}</h2><p>{t('Check permissions and find the target app. Replace 412 with its PID, then replace 821 with the window ID returned by the list command. Choose a new filename.','先檢查權限並找到目標程式。將 412 換成它的 PID，再將 821 換成查詢傳回的視窗 ID。請選用新的檔名。')}</p>{example_0}</section>
<section><h2>{t('Fill a draft in the background','在背景填入草稿')}</h2><p>{t('Read the tree and copy the snapshot and path of a writable field. Inspect the tree again after the edit to verify it. Some apps bring their own windows forward.','讀取元件樹，複製當次 snapshot 與可寫入欄位的 path。填入後再讀一次以確認結果。部分 App 會自行將視窗帶到前景。')}</p>{example_1}</section>
<section><h2>{t('Generate an image from the terminal','在終端機產圖')}</h2><p>{t('With v0.2.0 and a Meta Model API project key in MODEL_API_KEY, you can send a prompt and save a PNG directly. This command runs without Muse.app or a browser. Successful generations use your project billing.','使用 v0.2.0，將 Meta Model API 專案金鑰放在 MODEL_API_KEY，即可直接送出提示詞並儲存 PNG。此指令無須開啟 Muse.app 或瀏覽器，成功生成會使用專案計費。')}</p>{image_cmd}</section>
<section><h2>{t('Make a clip from screenshots','將截圖做成短片')}</h2><p>{t('Download both frames and run this local command to make a four-second video.','下載兩張畫面，在本機執行以下指令，即可產生四秒影片。')} <a download href="images/mac-window.png">{t('First frame','第一張')}</a> · <a download href="images/mac-draft.png">{t('Second frame','第二張')}</a> · <a download href="images/draft-review.avi">{t('Finished clip','影片成品')}</a></p>{video_cmd}</section><section><h2>{t('Version history','版本紀錄')}</h2><p>{t('Each release includes its downloads, checksums and changes. Use the guide at the same tag for version-specific commands.','每個版本的發行頁都有下載、檢查碼及變更說明。查詢特定版本的指令時，請使用相同標籤的指南。')}</p><a href="{repo}/releases">{t('All releases','所有版本')}</a> · <a id="manual" href="{repo}/blob/{tag}/{t('README.md','README.zh-Hant.md')}">{t('Command guide','指令指南')}</a></section></div></main>
<footer><span>muse-ai CLI</span><a href="{repo}/issues">{t('Report an issue','回報問題')}</a></footer><script defer src="site.js"></script></body></html>'''
    (root/'docs'/t('index.html','zh-hant.html')).write_bytes(content.encode('utf-8'))
