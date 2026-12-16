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
    examples = [
        (t('Write a welcome','寫歡迎詞'), 'muse-ai', t('Welcome new members to our developer group in two lines.', '幫我寫兩句開發者社群的歡迎詞'), t('Welcome to the group! What are you building?\nShare a project or a question and we’ll dig in together.', '歡迎加入開發者社群！你最近在做什麼專案？\n帶著作品或問題來，讓我們一起找答案。'), t('Chat in the terminal using your signed-in browser.', '沿用瀏覽器的登入狀態，直接在終端機對話。')),
        (t('Check a folder','查看資料夾'), 'muse-ai files list .', '', '{"scope":"local_directory",\n "entries":[{"name":"demo.png","type":"file"}]}', t('List names and types on your computer. No files are uploaded.', '只列出本機的檔名和類型，不會上傳檔案。')),
        (t('Preview a request','預覽預約查詢'), t('muse-ai appointments --preview search "Friday in Taipei"', 'muse-ai appointments --preview search "台北週五下午"'), '', t('Friday in Taipei','台北週五下午') + '\n"submitted": false', t('Review the message offline. Remove --preview to ask about available times. A search does not book a slot.', '先在本機查看訊息。移除 --preview 後才會詢問可用時段，查詢不代表預約成功。')),
        (t('Make a video','合成短片'), 'muse-ai video assemble --output demo.avi --seconds 2 mac-window.png mac-draft.png', '', t('demo.avi  ·  2 frames  ·  4 seconds','demo.avi  ·  2 張畫面  ·  4 秒'), t('Combine two screenshots locally. Download both sample images below to try it.', '在本機合併兩張截圖。可在下方下載兩張範例圖片試做。'))
    ]
    def demo(i, item):
        label, cmd, question, reply, note = item
        return f'<button data-example="{i}" aria-pressed="{str(i==0).lower()}" data-cmd="{escape(cmd)}" data-question="{escape(question)}" data-reply="{escape(reply)}" data-note="{escape(note)}">{label}</button>'
    content = f'''<!doctype html>
<html lang="{lang}"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>{t('muse-ai CLI | Desktop commands and installation','muse-ai CLI | 桌面操作與安裝指南')}</title>
<meta name="description" content="{t('Draft text, generate images and assemble clips with muse-ai CLI on macOS and Windows.','在 macOS 和 Windows 使用 muse-ai CLI 寫草稿、產圖與合成短片。')}">
<meta property="og:title" content="muse-ai CLI"><meta property="og:image" content="https://clonn.github.io/muse-ai-cli/images/muse-ai-studio.webp">
<link rel="alternate" hreflang="en" href="./"><link rel="alternate" hreflang="zh-Hant" href="zh-hant.html"><link rel="stylesheet" href="site.css"></head>
<body><a class="skip" href="#install">{t('Skip to installation','跳至安裝')}</a>
<header><div class="wrap bar"><a class="brand" href="{t('./','zh-hant.html')}"><svg viewBox="0 0 56 40" width="44" aria-hidden="true"><path d="M4 21Q24 -7 16 18T28 18Q41 -5 35 20T52 21" fill="none" stroke="#154af5" stroke-width="7" stroke-linecap="round"/></svg>muse-ai CLI</a>
<nav><a href="#use">{t('Examples','操作示範')}</a><a href="#install">{t('Install','安裝')}</a><a href="#more">{t('Guides','進階指南')}</a></nav>
<div class="tools"><a href="{t('zh-hant.html','./')}" lang="{t('zh-Hant','en')}"><svg width="18" viewBox="0 0 24 24" aria-hidden="true"><g stroke="currentColor" fill="none" stroke-width="1.7"><circle cx="12" cy="12" r="10"/><ellipse cx="12" cy="12" rx="4.5" ry="10"/><path d="M2 12h20"/></g></svg>{t('繁體中文','English')}</a><a class="github" href="{repo}">GitHub ↗</a></div></div></header>
<main><div class="hero"><div class="wrap stage">
<div class="intro"><a id="release" href="{repo}/releases/tag/{tag}">{tag} · {t('Release notes','更新紀錄')} ↗</a>
<h1>{t('Chat with Muse<br>in your terminal.', '在終端機裡<br>和 Muse 對話。')}</h1>
<p>{t('Draft a message, ask about a screenshot, or turn images into a video. Sign in with your browser to chat. No API key needed.', '寫歡迎詞、貼截圖問問題，或把圖片做成短片。用瀏覽器登入就能聊天，不需要 API 金鑰。')}</p>
<div class="actions"><a class="primary" href="#install"><svg width="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><path d="M12 3v13m-6-6 6 6 6-6M4 16v5h16v-5"/></svg>{t('Install Muse CLI','安裝 Muse CLI')}</a><a href="#use"><span aria-hidden="true">▷</span>{t('See it in action','看操作示範')}</a></div>
<small>macOS 15+ (Apple Silicon)　/　Windows 11 x64</small></div>
<div class="art"><img class="project-art" width="1536" height="1024" src="images/muse-ai-studio.webp" alt="{art_alt}" fetchpriority="high"><i></i><i></i><i></i></div></div></div>
<section class="wrap playground" id="use"><div><h2>{t('What can you do?', '想用 Muse 做什麼？')}</h2>
<p>{t('Pick a demo. Nothing is sent or run on your computer.', '選一個示範看看。網頁不會執行指令或傳送訊息。')}</p>
<div class="choices" role="group" aria-label="{t('Demos','操作示範')}" hidden>{''.join(demo(i,x) for i,x in enumerate(examples))}</div></div>
<div><div class="terminal"><div class="titlebar"><span aria-hidden="true"></span>muse-ai　—　{t('Demo','模擬示範')}<button id="replay" hidden>{t('↻ Replay','↻ 重播')}</button></div>
<div class="screen"><div id="cmd">muse-ai</div><div id="question">{examples[0][2]}</div><div id="answer">{examples[0][3]}</div></div></div><p id="note" aria-live="polite">{examples[0][4]}</p></div></section>
<div class="setup"><div class="wrap"><h2 id="install">{t('Your first chat in three steps','三步驟開始對話')}</h2>
<section><h3>{t('Install or update','安裝或更新')}</h3><div>
<p>{t('Choose your system and run the installer below. Run it again to update.', '選好作業系統後，複製並執行下方指令。更新時再執行一次即可。')}</p>
<div class="platforms" hidden><button data-platform="mac" aria-pressed="true">macOS</button><button data-platform="win" aria-pressed="false">Windows</button></div>
<div id="mac"><h3>macOS</h3><p>{t('Apple Silicon, macOS 15 or later. Run in Terminal.','適用於 Apple Silicon、macOS 15 以上。在「終端機」執行。')}</p>{command(install)}</div>
<div id="win"><h3>Windows</h3><p id="win-state" {"hidden" if windows_ready else ""}>{t('See the release assets for the available Windows installer.','請查看發行檔案，確認此版本提供 Windows 安裝程式。')} <a href="{repo}/releases/latest">GitHub Releases</a></p><div id="win-command" {"" if windows_ready else "hidden"}><p>{t('Windows 11 x64. Open Windows PowerShell. If script execution is restricted, download the ZIP from the release and extract both executables together.','適用於 Windows 11 x64。開啟 Windows PowerShell。如果系統限制執行腳本，可從發行頁下載 ZIP 並將兩個執行檔一起解壓縮。')}</p>{command(windows)}</div></div><p>{t('Open a new terminal and check the installed version.','開啟新的終端機，確認已安裝的版本。')}</p>{command('muse-ai --version')}</div></section>
<section id="account"><h3>{t('Sign in','登入帳號')}</h3><div>{command('muse-ai login')}
<p>{t('Sign in at muse.ai in Chrome or Edge. Safari also works on Mac. Keep the chat you want open and leave its message box empty.', '在 Chrome 或 Edge 登入 muse.ai，Mac 也可使用 Safari。開啟要使用的對話，並清空訊息輸入框。')}</p>
<p>{t('On Mac, allow your terminal in System Settings → Privacy & Security → Accessibility.', 'Mac 使用者請在「系統設定 → 隱私權與安全性 → 輔助使用」允許終端機。')}</p></div></section>
<section><h3>{t('Start chatting','開始聊天')}</h3><div>{command('muse-ai')}
<p>{t('Type at the bottom and press Enter to send. Replies appear above. Type /exit to leave.', '在下方輸入訊息，按 Enter 送出。回覆會出現在上方。輸入 /exit 離開。')}</p>
<details><summary>{t('Keyboard shortcuts and image paste','快捷鍵與圖片貼上')}</summary>
<p>{t('Use Ctrl+V, Option+V on Mac or /paste for text or an image. Keep the image on the clipboard until you send your message. Esc removes the image. Ctrl+J adds a line.','按 Ctrl+V、Mac 的 Option+V 或輸入 /paste 貼上文字或一張圖片。送出訊息前請保留剪貼簿中的圖片。按 Esc 移除待送圖片，按 Ctrl+J 換行。')}</p>
{command('muse-ai --yolo')}<p>{t('Enter sends by default. Toggle confirmation with /yolo and leave with /exit. Muse handles task approvals in the browser.','預設按 Enter 直接送出。輸入 /yolo 切換送出前確認，/exit 離開。任務核准由 Muse 網頁處理。')}</p>
</details><h3>{t('Send a single message','傳送單則訊息')}</h3><p>{t('Run either command and read the reply in your browser.','執行其中一個指令，在瀏覽器查看回覆。')}</p>{first_cmd}{chinese_cmd}
<h3>{t('Preview a task before sending','送出前先預覽任務')}</h3>
{command(t('muse-ai appointments --preview search "Friday afternoon in Taipei"', 'muse-ai appointments --preview search "台北週五下午"'))}
<p>{t('This prints the message locally. Remove --preview to ask Muse for available times. Check the reply in your browser. Searching does not confirm a booking.', '這個指令只在本機顯示訊息。移除 --preview 後，會請 Muse 查詢可用時段。請在瀏覽器查看回覆，查詢時段不代表預約成功。')}</p>
<p>{t('Use permissions, devices and files to inspect this computer. In terminal chat, /permissions, /devices, /files, /connectors, /calls, /appointments and /video send questions to Muse.', '用 permissions、devices 和 files 查看本機資訊。在終端機對話中，/permissions、/devices、/files、/connectors、/calls、/appointments 和 /video 都會向 Muse 提問。')}</p></div></section></div></div>
<div class="wrap more" id="more"><h2>{t('More ways to use Muse','更多用法')}</h2>
<details id="image"><summary>{t('Generate a PNG with the Model API','使用 Model API 產生 PNG')}</summary>
<p>{t('Connect a Meta project key for image generation or scripted text with muse-ai prompt. These requests use project billing.','產圖或以 muse-ai prompt 取得文字輸出，需另行連接 Meta 專案金鑰，費用計入專案。')}</p>{command('muse-ai api login')}{image_cmd}</details>
<details id="clip"><summary>{t('Make a clip from screenshots','將截圖做成短片')}</summary><p>{t('Download both frames and run this local command to make a four-second video.','下載兩張畫面，在本機執行以下指令，即可產生四秒影片。')} <a download href="images/mac-window.png">{t('First frame','第一張')}</a> · <a download href="images/mac-draft.png">{t('Second frame','第二張')}</a> · <a download href="images/draft-review.avi">{t('Finished clip','影片成品')}</a></p>{video_cmd}</details>
<details id="desktop"><summary>{t('Check a draft in its window','讀回視窗中的草稿')}</summary><p>{t('Run muse-ai doctor to check permissions. This Mac test window shows the field after the CLI edited it and read it back.','執行 muse-ai doctor 可檢查權限。下圖是 Mac 測試視窗，顯示 CLI 寫入欄位後讀回的草稿。')}</p>
<img class="fixture" src="images/mac-draft.png" width="720" height="408" loading="lazy" alt="{t('Release review field and the CLI receipt from the owned Mac test window','自建 Mac 測試視窗中的審閱欄位與 CLI 操作回執')}"></details>
<details id="testing"><summary>{t('Testing and agent skills','測試與代理技能')}</summary><p>{t('Platform checks exercise the public CLI on macOS and Windows. The default suite uses mock model responses. Live Model API checks require a Meta project key.','平台測試在 macOS 與 Windows 執行公開 CLI 指令。預設測試使用模擬模型回應。實際 Model API 測試需要 Meta 專案金鑰。')}</p><p><a href="{repo}/actions/workflows/test.yml">{t('Platform checks','平台測試紀錄')}</a> · <a href="{repo}/actions/workflows/release-check.yml">{t('Published installer checks','發行包測試紀錄')}</a></p>
<p>{t('Use the muse-ai skill in a local agent to draft text and inspect a window.','本機代理可搭配 muse-ai 技能撰寫草稿與檢查視窗。')} <a href="{repo}/blob/main/skills/muse-ai/SKILL.md">{t('Usage skill','使用技能')}</a> · <a href="{guide}">{t('Agent setup and test commands','代理設定與測試指令')}</a></p></details><details><summary>{t('Version history','版本紀錄')}</summary><p>{t('Each release includes its downloads, checksums and changes. Use the guide at the same tag for version-specific commands.','每個版本的發行頁都有下載、檢查碼及變更說明。查詢特定版本的指令時，請使用相同標籤的指南。')}</p><a href="{repo}/releases">{t('All releases','所有版本')}</a> · <a id="manual" href="{repo}/blob/{tag}/{t('README.md','README.zh-Hant.md')}">{t('Command guide','指令指南')}</a></details></div></main>
<footer class="wrap"><span>muse-ai CLI</span><a href="{repo}/blob/main/guides/{t('developer.md','developer.zh-Hant.md')}">{t('Developer guide','開發與進階指南')}</a><a href="{repo}/issues">{t('Report an issue','回報問題')}</a></footer><script defer src="site.js"></script></body></html>'''
    (root/'docs'/t('index.html','zh-hant.html')).write_bytes(content.encode('utf-8'))
