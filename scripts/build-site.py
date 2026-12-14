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
    install = 'curl -fsSL '+repo+'/releases/latest/download/install.sh | /bin/sh'
    windows = 'Invoke-WebRequest '+repo+'/releases/latest/download/install.ps1 -OutFile "$env:TEMP\\muse-install.ps1" -ErrorAction Stop\n& "$env:TEMP\\muse-install.ps1"'
    first_cmd = command('muse-ai prompt "Write a short welcome for our developer group."')
    video_cmd = command('muse-ai video assemble --output demo.avi --seconds 2 mac-window.png mac-draft.png')
    image_cmd = command('muse-ai image generate --output guide.png "Muse at a desktop terminal"')
    content = f'''<!doctype html>
<html lang="{lang}"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>{t('muse-ai CLI | Desktop commands and installation','muse-ai CLI | 桌面操作與安裝指南')}</title>
<link rel="alternate" hreflang="en" href="./"><link rel="alternate" hreflang="zh-Hant" href="zh-hant.html"><link rel="stylesheet" href="site.css">
<body><a class="skip" href="#install">{t('Skip to installation','跳至安裝')}</a><header><a class="brand" href="./">muse-ai / cli</a><nav aria-label="{t('Main navigation','主選單')}">
<a href="#install">{t('Install','安裝')}</a><a href="#use">{t('Usage','用法')}</a><a href="{t('zh-hant.html','./')}" lang="{t('zh-Hant','en')}">{t('繁體中文','English')}</a><a href="{repo}">GitHub</a></nav></header>
<main><div class="hero"><div><h1>{t('Use Muse from your terminal.','在終端機使用 Muse。')}</h1><p>{t('Write a draft, make an illustration, or capture one app window on Mac or Windows.','用 Mac 或 Windows 寫草稿、產生配圖，或只擷取指定的 App 視窗。')}</p>
<a href="#install">{t('Install muse-ai','安裝 muse-ai')}</a></div><figure class="hero-shot"><img src="images/mac-draft.png" width="720" height="408" alt="{t('Edited draft field and the real command receipt from a native Mac sample window','Mac 原生示範視窗中的草稿欄位、CLI 回執與讀回結果')}"></figure></div>
<div class="guide"><section id="install"><h2>{t('Install or update','安裝或更新')}</h2><p class="meta"><a id="release" href="{repo}/releases/tag/{tag}">{tag} {t('release notes and downloads','發行說明與下載')}</a></p>
<p>{t('Choose your platform. Run the installer again to update, then check the installed version.','選擇你的平台。更新時再執行一次安裝程式，然後檢查版本。')}</p>
<div class="platforms" hidden><button data-platform="mac" aria-pressed="true">macOS</button><button data-platform="win" aria-pressed="false">Windows</button></div>
<div id="mac"><h3>macOS</h3><p>{t('Apple Silicon, macOS 15 or later. Run in Terminal.','適用於 Apple Silicon、macOS 15 以上。在「終端機」執行。')}</p>{command(install)}</div>
<div id="win"><h3>Windows</h3><p id="win-state" {"hidden" if windows_ready else ""}>{t('See the release assets for the available Windows installer.','請查看發行檔案，確認此版本提供 Windows 安裝程式。')} <a href="{repo}/releases/latest">GitHub Releases</a></p><div id="win-command" {"" if windows_ready else "hidden"}><p>{t('Windows 11 x64. Open Windows PowerShell. If script execution is restricted, download the ZIP from the release and extract both executables together.','適用於 Windows 11 x64。開啟 Windows PowerShell。如果系統限制執行腳本，可從發行頁下載 ZIP 並將兩個執行檔一起解壓縮。')}</p>{command(windows)}</div></div></section>
<section id="account"><h2>{t('Connect your account','連接帳號')}</h2>{command('muse-ai login')}<p>{t('Open a new terminal tab after installation. The login command opens Meta’s API keys page. Sign in, select Create API key, copy the key, and paste it at the hidden terminal prompt. When the CLI says Connected to Meta, your key is saved for future sessions.','安裝後開啟新的終端機分頁。執行登入指令會開啟 Meta 的 API keys 頁面，登入、按 Create API key 並複製金鑰。回終端機貼上並按 Enter，看到 Connected to Meta 就完成了，下次開啟終端機可直接使用。')}</p></section>
<section id="use"><h2>{t('Ask your first question','輸入第一句 prompt')}</h2>{first_cmd}<p>{t('The answer appears in your terminal. API usage is billed to your Meta project.','回答會顯示在終端機，API 使用費計入你的 Meta 專案。')}</p></section>
<section><h2>{t('Generate an image from the terminal','在終端機產圖')}</h2><p>{t('After logging in, send a prompt and save a PNG directly. This command runs without Muse.app or a browser. Successful generations use your project billing.','登入後即可送出提示詞並儲存 PNG。此指令無須開啟 Muse.app 或瀏覽器，成功生成會使用專案計費。')}</p>{image_cmd}</section>
<section><h2>{t('Make a clip from screenshots','將截圖做成短片')}</h2><p>{t('Download both frames and run this local command to make a four-second video.','下載兩張畫面，在本機執行以下指令，即可產生四秒影片。')} <a download href="images/mac-window.png">{t('First frame','第一張')}</a> · <a download href="images/mac-draft.png">{t('Second frame','第二張')}</a> · <a download href="images/draft-review.avi">{t('Finished clip','影片成品')}</a></p>{video_cmd}</section><section><h2>{t('Version history','版本紀錄')}</h2><p>{t('Each release includes its downloads, checksums and changes. Use the guide at the same tag for version-specific commands.','每個版本的發行頁都有下載、檢查碼及變更說明。查詢特定版本的指令時，請使用相同標籤的指南。')}</p><a href="{repo}/releases">{t('All releases','所有版本')}</a> · <a id="manual" href="{repo}/blob/{tag}/{t('README.md','README.zh-Hant.md')}">{t('Command guide','指令指南')}</a></section></div></main>
<footer><span>muse-ai CLI</span><a href="{repo}/blob/main/guides/{t('developer.md','developer.zh-Hant.md')}">{t('Developer guide','開發與進階指南')}</a><a href="{repo}/issues">{t('Report an issue','回報問題')}</a></footer><script defer src="site.js"></script></body></html>'''
    (root/'docs'/t('index.html','zh-hant.html')).write_bytes(content.encode('utf-8'))
