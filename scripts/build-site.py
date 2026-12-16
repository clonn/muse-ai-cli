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
    first_cmd = command('muse-ai "Write a short welcome for our developer group."')
    chinese_cmd = command('muse-ai 幫我寫兩句開發者社群的歡迎詞')
    guide = repo + '/blob/main/guides/' + t('developer.md', 'developer.zh-Hant.md')
    art_alt = t('The Muse CLI mascot at a keyboard beside a blue terminal', 'Muse CLI 吉祥物在藍色終端機旁操作鍵盤')
    video_cmd = command('muse-ai video assemble --output demo.avi --seconds 2 mac-window.png mac-draft.png')
    image_cmd = command('muse-ai image generate --output guide.png "Muse at a desktop terminal"')
    content = f'''<!doctype html>
<html lang="{lang}"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>{t('muse-ai CLI | Desktop commands and installation','muse-ai CLI | 桌面操作與安裝指南')}</title>
<meta name="description" content="{t('Draft text, generate images and assemble clips with muse-ai CLI on macOS and Windows.','在 macOS 和 Windows 使用 muse-ai CLI 寫草稿、產圖與合成短片。')}">
<meta property="og:title" content="muse-ai CLI"><meta property="og:image" content="https://clonn.github.io/muse-ai-cli/images/muse-ai-studio.webp">
<link rel="alternate" hreflang="en" href="./"><link rel="alternate" hreflang="zh-Hant" href="zh-hant.html"><link rel="stylesheet" href="site.css"></head>
<body><a class="skip" href="#install">{t('Skip to installation','跳至安裝')}</a><header><a class="brand" href="{t('./','zh-hant.html')}"><span class="mark" aria-hidden="true">›_</span> muse-ai CLI</a><nav aria-label="{t('Main navigation','主選單')}">
<a href="#install">{t('Install','安裝')}</a><a href="#use">{t('Usage','用法')}</a><a href="{t('zh-hant.html','./')}" lang="{t('zh-Hant','en')}">{t('繁體中文','English')}</a><a href="{repo}">GitHub</a></nav></header>
<main><div class="hero"><div class="intro"><h1>{t('Chat with Muse in your terminal.','在終端機與 Muse 對話。')}</h1>
<p>{t('Sign in through your browser, paste a screenshot and ask Muse to explain it.','用瀏覽器登入，貼上截圖，請 Muse 一步步解說畫面。')}</p>
<div class="actions"><a class="primary" href="#install">{t('Install muse-ai','安裝 muse-ai')}</a><a href="#use">{t('Try a prompt','試用提示詞')}</a></div></div>
<img class="project-art" src="images/muse-ai-studio.webp" width="1536" height="1024" alt="{art_alt}"></div>
<div class="guide-layout"><aside><nav aria-label="{t('On this page','本頁目錄')}"><a href="#install">{t('Installation','安裝與更新')}</a><a href="#account">{t('Account setup','連接帳號')}</a><a href="#use">{t('Terminal chat','終端機對話')}</a><a href="#image">{t('Image generation','產生配圖')}</a><a href="#clip">{t('Video assembly','合成短片')}</a><a href="#desktop">{t('Desktop tools','桌面操作')}</a><a href="#testing">{t('Testing and skills','測試與技能')}</a></nav></aside><div class="guide"><section id="install"><h2>{t('Install or update','安裝或更新')}</h2><p class="meta"><a id="release" href="{repo}/releases/tag/{tag}">{tag} {t('release notes and downloads','發行說明與下載')}</a></p>
<p>{t('Choose your platform. Run the installer again to update, then check the installed version.','選擇你的平台。更新時再執行一次安裝程式，然後檢查版本。')}</p>
<div class="platforms" hidden><button data-platform="mac" aria-pressed="true">macOS</button><button data-platform="win" aria-pressed="false">Windows</button></div>
<div id="mac"><h3>macOS</h3><p>{t('Apple Silicon, macOS 15 or later. Run in Terminal.','適用於 Apple Silicon、macOS 15 以上。在「終端機」執行。')}</p>{command(install)}</div>
<div id="win"><h3>Windows</h3><p id="win-state" {"hidden" if windows_ready else ""}>{t('See the release assets for the available Windows installer.','請查看發行檔案，確認此版本提供 Windows 安裝程式。')} <a href="{repo}/releases/latest">GitHub Releases</a></p><div id="win-command" {"" if windows_ready else "hidden"}><p>{t('Windows 11 x64. Open Windows PowerShell. If script execution is restricted, download the ZIP from the release and extract both executables together.','適用於 Windows 11 x64。開啟 Windows PowerShell。如果系統限制執行腳本，可從發行頁下載 ZIP 並將兩個執行檔一起解壓縮。')}</p>{command(windows)}</div></div><p>{t('Open a new terminal and check the installed version.','開啟新的終端機，確認已安裝的版本。')}</p>{command('muse-ai --version')}</section>
<section id="account"><h2>{t('Sign in through your browser','用瀏覽器登入')}</h2>{command('muse-ai login')}
<p>{t('Sign in at muse.ai and keep the intended chat selected with an empty message box. On Mac, use Safari, Chrome or Edge and allow your terminal under System Settings → Privacy & Security → Accessibility. On Windows, use Edge or Chrome. Browser chat works without an API key.','在 muse.ai 登入，選取想使用的對話並保持訊息欄空白。Mac 支援 Safari、Chrome 或 Edge，請在「系統設定 → 隱私權與安全性 → 輔助使用」允許終端機。Windows 支援 Edge 或 Chrome。網頁聊天無須 API 金鑰。')}</p></section>
<section id="use"><h2>{t('Start a terminal chat','開啟終端機對話')}</h2>{command('muse-ai')}
<p>{t('Type a message, press Enter to send. Responses update above the fixed input. Draft your next message while you wait. Scroll with Page Up or Page Down and return to the latest output with End. If it times out, check the browser before retrying.','輸入訊息，按 Enter 直接送出。輸入框固定在底部，回覆在上方逐步更新。等待時可以先打下一句。按 Page Up 或 Page Down 捲動，按 End 回到最新回覆。若等候逾時，請先在網頁確認再重試。')}</p>
<p>{t('Use Ctrl+V, Option+V on Mac or /paste for text or an image. Keep the image on the clipboard until you send your message. Esc removes the image. Ctrl+J adds a line.','按 Ctrl+V、Mac 的 Option+V 或輸入 /paste 貼上文字或一張圖片。送出訊息前請保留剪貼簿中的圖片。按 Esc 移除待送圖片，按 Ctrl+J 換行。')}</p>
{command('muse-ai --yolo')}<p>{t('Enter sends by default. Toggle confirmation with /yolo and leave with /exit. Muse handles task approvals in the browser.','預設按 Enter 直接送出。輸入 /yolo 切換送出前確認，/exit 離開。任務核准由 Muse 網頁處理。')}</p>
<h3>{t('Send a single message','傳送單則訊息')}</h3><p>{t('Run either command and read the reply in your browser.','執行其中一個指令，在瀏覽器查看回覆。')}</p>{first_cmd}{chinese_cmd}
<h3>{t('Preview a task before sending','送出前先預覽任務')}</h3>
{command(t('muse-ai appointments --preview search "Friday afternoon in Taipei"', 'muse-ai appointments --preview search "台北週五下午"'))}
<p>{t('This prints the message locally. Remove --preview to ask Muse for available times. Check the reply in your browser. Searching does not confirm a booking.', '這個指令只在本機顯示訊息。移除 --preview 後，會請 Muse 查詢可用時段。請在瀏覽器查看回覆，查詢時段不代表預約成功。')}</p>
<p>{t('Use permissions, devices and files to inspect this computer. In terminal chat, /permissions, /devices, /files, /connectors, /calls, /appointments and /video send questions to Muse.', '用 permissions、devices 和 files 查看本機資訊。在終端機對話中，/permissions、/devices、/files、/connectors、/calls、/appointments 和 /video 都會向 Muse 提問。')}</p></section>
<section id="image"><h2>{t('Generate a PNG with the Model API','使用 Model API 產生 PNG')}</h2>
<p>{t('Connect a Meta project key for image generation or scripted text with muse-ai prompt. These requests use project billing.','產圖或以 muse-ai prompt 取得文字輸出，需另行連接 Meta 專案金鑰，費用計入專案。')}</p>{command('muse-ai api login')}{image_cmd}</section>
<section id="clip"><h2>{t('Make a clip from screenshots','將截圖做成短片')}</h2><p>{t('Download both frames and run this local command to make a four-second video.','下載兩張畫面，在本機執行以下指令，即可產生四秒影片。')} <a download href="images/mac-window.png">{t('First frame','第一張')}</a> · <a download href="images/mac-draft.png">{t('Second frame','第二張')}</a> · <a download href="images/draft-review.avi">{t('Finished clip','影片成品')}</a></p>{video_cmd}</section>
<section id="desktop"><h2>{t('Check a draft in its window','讀回視窗中的草稿')}</h2><p>{t('Run muse-ai doctor to check permissions. This Mac test window shows the field after the CLI edited it and read it back.','執行 muse-ai doctor 可檢查權限。下圖是 Mac 測試視窗，顯示 CLI 寫入欄位後讀回的草稿。')}</p>
<img class="fixture" src="images/mac-draft.png" width="720" height="408" loading="lazy" alt="{t('Release review field and the CLI receipt from the owned Mac test window','自建 Mac 測試視窗中的審閱欄位與 CLI 操作回執')}"></section>
<section id="testing"><h2>{t('Testing and agent skills','測試與代理技能')}</h2><p>{t('Platform checks exercise the public CLI on macOS and Windows. The default suite uses mock model responses. Live Model API checks require a Meta project key.','平台測試在 macOS 與 Windows 執行公開 CLI 指令。預設測試使用模擬模型回應。實際 Model API 測試需要 Meta 專案金鑰。')}</p><p><a href="{repo}/actions/workflows/test.yml">{t('Platform checks','平台測試紀錄')}</a> · <a href="{repo}/actions/workflows/release-check.yml">{t('Published installer checks','發行包測試紀錄')}</a></p>
<p>{t('Use the muse-ai skill in a local agent to draft text and inspect a window.','本機代理可搭配 muse-ai 技能撰寫草稿與檢查視窗。')} <a href="{repo}/blob/main/skills/muse-ai/SKILL.md">{t('Usage skill','使用技能')}</a> · <a href="{guide}">{t('Agent setup and test commands','代理設定與測試指令')}</a></p></section><section><h2>{t('Version history','版本紀錄')}</h2><p>{t('Each release includes its downloads, checksums and changes. Use the guide at the same tag for version-specific commands.','每個版本的發行頁都有下載、檢查碼及變更說明。查詢特定版本的指令時，請使用相同標籤的指南。')}</p><a href="{repo}/releases">{t('All releases','所有版本')}</a> · <a id="manual" href="{repo}/blob/{tag}/{t('README.md','README.zh-Hant.md')}">{t('Command guide','指令指南')}</a></section></div></div></main>
<footer><span>muse-ai CLI</span><a href="{repo}/blob/main/guides/{t('developer.md','developer.zh-Hant.md')}">{t('Developer guide','開發與進階指南')}</a><a href="{repo}/issues">{t('Report an issue','回報問題')}</a></footer><script defer src="site.js"></script></body></html>'''
    (root/'docs'/t('index.html','zh-hant.html')).write_bytes(content.encode('utf-8'))
