# 開發與進階使用指南

[回到專案與快速開始](../README.zh-Hant.md) · [English](developer.md)

![Muse CLI 吉祥物在藍色終端機旁操作鍵盤](../docs/images/muse-ai-studio.webp)

執行 `muse-ai login` 開啟或確認 [Muse 網頁](https://muse.ai/)。登入後選取要使用的聊天分頁，保持訊息欄空白。Mac 支援 Chrome、Safari 或 Edge，Windows 支援 Edge 或 Chrome。macOS 請在「系統設定 → 隱私權與安全性 → 輔助使用」允許終端機。Cookie 由瀏覽器保管。

執行 `muse-ai` 進入終端機對話介面。按 Enter 直接送出。輸入框固定在底部，回覆會在上方逐步更新。等待時可先打下一句。若等候逾時，請先查看網頁對話再重試。

| 操作 | 快捷鍵 |
| --- | --- |
| 貼上文字或一張圖片 | Ctrl+V、Mac 的 Option+V 或 `/paste` |
| 換行 | Ctrl+J |
| 上下捲動對話 | Page Up / Page Down |
| 回到最新回覆 | End |
| 移除待送圖片或停止等待回覆 | Esc |
| 切換送出前確認 | `/yolo` |
| 離開 | `/exit` |

貼上圖片後輸入訊息，送出前請保留剪貼簿中的圖片。若希望送出前先確認，輸入 `/yolo`，Muse 的任務核准由網頁處理。

## 模型授權與自動化

使用 Model API 時執行 `muse-ai api login`。CLI 在官方模型清單端點驗證金鑰，再把它存入使用者設定目錄的 `muse-ai-cli/model-login.json`。執行 `muse-ai api logout` 移除這份金鑰，撤銷專案金鑰則到 Meta 後台。自動化仍可傳入 `--key-file FILE` 或設定 `MODEL_API_KEY`。查找順序為明確指定的檔案、環境變數、CLI 儲存的金鑰，最後是舊版的 `~/.config/muse-ai-cli/model-api-key`。

在 `muse-ai` 後直接輸入問題會傳送至選取的網頁聊天。如果第一個單字剛好是 `doctor` 等內建指令，CLI 會執行該指令。想問「doctor」這個詞時可用 `muse-ai prompt "doctor"`；此指令使用 Model API。指定金鑰檔或從管線讀取文字時，也可以使用原本的 `prompt` 寫法。

```sh
muse-ai "Write a short welcome for our developer group."
muse-ai 幫我寫兩句開發者社群的歡迎詞
```

### 將兩張截圖做成短片

準備兩張尺寸相同的截圖，或下載下方範例。這個指令會在本機輸出一段四秒的無聲 MJPEG AVI，每張圖停留兩秒。輸出時請選用新的檔名。需要分鏡時可先執行 `muse-ai "替桌面操作示範寫兩個鏡頭的分鏡"`。本版可將提供的畫面合成影片，尚無文字直接生成動態影像的模型指令。

```sh
muse-ai video assemble --output demo.avi --seconds 2 mac-window.png mac-draft.png
```

[第一張畫面](../docs/images/mac-window.png) · [第二張畫面](../docs/images/mac-draft.png) · [實際輸出的四秒短片](../docs/images/draft-review.avi)

### 在 LINE 社群發一則短文

執行 `muse-ai "幫我寫一段 80 字以內的 LINE 社群短文，邀請大家分享第一個 CLI 作品。"`。打開目標社群，以 `muse-ai ui tree PID` 找到輸入欄，照下方範例用 `ui set` 放入已檢查過的短文。重新讀取畫面，確認社群名稱與草稿。如果該版本的 LINE 有提供可操作的傳送按鈕，準備好時執行 `muse-ai ui press PID FRESH_SNAPSHOT SEND_PATH`，再確認短文已出現在對話裡。單獨執行 prompt 只會產生文字。

### 回報問題時只擷取一個視窗

1. 執行 `muse-ai doctor`。擷取視窗需要在「系統設定 → 隱私權與安全性」中，為要求權限的程序開啟「螢幕錄製」。讀取和操作介面元素需要「輔助使用」。若 macOS 提示，請重新開啟終端機。
2. 執行 `muse-ai app list`，找到已有視窗的 App 並複製其 PID。
3. 列出該 App 的視窗，再擷取其中一個。請將以下 PID 和視窗 ID 換成你的查詢結果，並選擇尚未存在的輸出檔名。

```sh
muse-ai window list --pid 12345
muse-ai window capture 67890 ./window.png
```

![實際擷取的 Mac 示範視窗，列出指定程式的視窗 ID](../docs/images/mac-window.png)

### 在 App 填入草稿並確認結果

`ui tree` 以 JSON 傳回目標 App 中具有焦點的視窗。若要填寫文字欄位，請將同一次回應頂層的 `snapshot` 及欄位的 `path` 傳給 `ui set`。每次操作後可重新讀取元素樹。若畫面在執行前已改變，CLI 會拒絕使用過期快照。

```sh
muse-ai ui tree 12345
muse-ai ui set 12345 SNAPSHOT ELEMENT_PATH "請校閱這份草稿"
muse-ai ui tree 12345
```

`ui press PID SNAPSHOT ELEMENT_PATH` 會請指定元件執行原生按下動作。這些命令直接操作輔助使用元素，其他 App 在前景時也可能執行。部分 App 會在回應操作時自行切到前景。收到成功回應代表 macOS 已接受要求，可再次讀取畫面核對結果。

![實際寫入後的草稿欄位，以及 CLI 回執和讀回的值](../docs/images/mac-draft.png)

### 在終端機查看未來一週的會議

以下命令會搜尋未來七天內標題包含「review」的行事曆事件。若查詢權限傳回 `read_access: false`，先執行一次 `muse-ai access request calendar` 並回應 macOS 的權限提示。

```sh
muse-ai access status calendar
muse-ai calendar search "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$(date -u -v+7d +%Y-%m-%dT%H:%M:%SZ)" "review"
```

![測試 Mac 的行事曆權限檢查，當時尚未開放讀取](../docs/images/mac-calendar-access.png)

上述截圖使用獨立的 macOS 原生示範視窗，畫面中的指令輸出來自實際執行。每次執行的 PID、視窗 ID 與元件路徑可能不同。

## 什麼時候用 CLI，什麼時候用 Muse.app？

| 使用情境 | muse-ai CLI | Mac 版 Muse.app |
| --- | --- | --- |
| 重複相同的視窗操作 | 指令可以寫入腳本、指定 PID，並以 JSON 驗證每一步。 | 在對話中描述目的，再檢查代理完成的結果。 |
| 在其他 App 填草稿 | 定位可寫入欄位、填值後讀回確認，可保留滑鼠位置。 | 想和代理一起決定操作步驟時，可以直接對話。 |
| 產生圖片 | 指定提示詞與輸出檔名，透過 Model API 取得 PNG；同一指令可在 Mac、Windows 重用。 | 在個人對話裡生成和查看圖片。 |
| 接續聊天、審核雲端工作 | 用 `muse-ai` 接續對話，在瀏覽器審核工作。 | 原生 App 可接續對話、查看代辦的雲端工作與核准事項。 |

![本次分析的 Mac 版 Muse 關於視窗](../docs/images/muse-about.png)

![Mac 版 Muse 原生對話輸入列的局部實拍](../docs/images/muse-composer.png)

## 安裝與更新

**Apple Silicon、macOS 15 以上**。在終端機執行以下指令。更新時再執行一次。將 PATH 那一行加入 shell 設定檔，即可套用至之後開啟的終端機。

```sh
installer=$(mktemp)
curl -fsSL https://github.com/clonn/muse-ai-cli/releases/latest/download/install.sh -o "$installer" && /bin/sh "$installer"
rm -f "$installer"
export PATH="$HOME/.local/bin:$PATH"
muse-ai --version
```

使用 Homebrew 時先執行 `brew tap clonn/muse-ai-cli https://github.com/clonn/muse-ai-cli`，再執行 `brew install clonn/muse-ai-cli/muse-ai`。升級用 `brew update && brew upgrade clonn/muse-ai-cli/muse-ai`。

**Windows 11 x64**。在 Windows PowerShell 執行。安裝程式會更新使用者 PATH，其他已開啟的終端機需要重新開啟。

```powershell
$installer = Join-Path $env:TEMP 'muse-ai-install.ps1'
Invoke-WebRequest https://github.com/clonn/muse-ai-cli/releases/latest/download/install.ps1 -OutFile $installer
& $installer
muse-ai --version
```

若電腦限制執行 PowerShell 腳本，下載 ZIP，用 `Get-FileHash .\muse-ai-windows-x64.zip` 比對 SHA256SUMS，將兩個執行檔解壓至同一個資料夾，在該處執行 `.\muse-ai.exe doctor`。升級時關閉執行中的 CLI，再將新版 ZIP 解壓至相同位置。macOS 可用 `shasum -a 256` 檢查壓縮檔。兩個安裝腳本均內含指定版本的檢查碼。[下載發行檔](https://github.com/clonn/muse-ai-cli/releases/latest)

執行時使用已登入的桌面、支援的瀏覽器和系統內建框架。macOS 支援 Safari、Chrome 或 Edge，讀取瀏覽器需要「輔助使用」權限；Windows 支援 Edge 或 Chrome，原生輔助程式使用系統內建的 .NET Framework。使用發行包無須另裝 Go、Swift、.NET SDK 或 Muse.app。

## 首次使用與帳號設定

執行 `muse-ai` 或桌面指令，CLI 會先檢查官方網站是否顯示已登入的聊天輸入框；需要時會開啟瀏覽器。請在瀏覽器完成登入，保持聊天分頁可見。CLI 只記錄瀏覽器識別碼與確認時間，密碼和 Cookie 由瀏覽器保管。產圖可使用上面的專案金鑰指令。

| 指令 | 用途 |
| --- | --- |
| `muse-ai auth status` | 檢查目前可見的登入狀態。 |
| `muse-ai --timeout 60 auth login` | 需要時開啟網站，最多等 60 秒；預設等 180 秒。 |
| `muse-ai auth logout` | 在官方網站選擇登出，CLI 偵測到登入按鈕後清除本機紀錄。若發生重新導向或按鈕文字不受支援，確認可能逾時。 |
| `muse-ai auth forget` | 僅刪除本機登入紀錄。 |
| `muse-ai data clear` | 清除 CLI 儲存的模型金鑰、登入、錯誤與回報紀錄。瀏覽器可另外登出。 |
| `muse-ai doctor` | 顯示平台、原生輔助程式、權限、登入狀態和最近的錯誤代碼。 |
| `muse-ai doctor --report` | 提交一次診斷問題回報。 |
| `muse-ai --report-errors app list` | 這次操作失敗時回報。 |
| `muse-ai --help` | 查看通用指令；平台專屬指令可執行 `muse-ai help native`。 |

GitHub Issue 僅附 CLI 版本、平台、架構與預先定義的錯誤代碼。提供具備 Issue 權限的 GH_TOKEN、GITHUB_TOKEN，或電腦已有 GitHub CLI 登入時，可直接送出；否則會開啟預填草稿，由你檢查後送出。結果會顯示在終端機。本機紀錄位於 `~/Library/Application Support/muse-ai-cli` 或 `%APPDATA%\muse-ai-cli`。

## 串接開發工具

安裝 CLI 後，可將它註冊成 stdio MCP 伺服器。如果使用端讀不到終端機的 PATH，請指定執行檔的完整路徑。

```sh
codex mcp add muse-ai -- muse-ai mcp
claude mcp add --transport stdio muse-ai -- muse-ai mcp
```

提供 `doctor`、`auth_status`、`app_list`、`window_list` 四種 MCP 工具。請先在終端機完成瀏覽器登入，再查詢桌面資訊。專案另附 Codex 與 Claude plugin manifest、MCP 設定及[桌面操作 skill](../skills/muse-ai/SKILL.md)。Claude Code 可用 `claude --plugin-dir /path/to/muse-ai-cli` 載入。手動註冊 MCP 與安裝 plugin 擇一即可。

## 其他命令

| 用途 | 命令 |
| --- | --- |
| 查詢行事曆權限 | `muse-ai access status calendar` |
| 向 macOS 要求權限 | `muse-ai access request calendar`（也支援 `reminders` 和 `contacts`） |
| 依時間區間列出行事曆事件 | `muse-ai calendar list 2026-12-01T00:00:00Z 2027-01-01T00:00:00Z` |
| 讀取未完成提醒或搜尋聯絡人 | `muse-ai reminders list`、`muse-ai contacts search NAME` |
| 搜尋雙語功能索引 | `muse-ai features 螢幕` |
| 盤點已安裝的 Muse 安裝包 | `muse-ai inspect /Applications/Muse.app` |
| 查看所有命令格式 | `muse-ai --help` |

選用的 Markdown 功能使用 **Muse 16.1 build 1137910674** 隨附的編輯器。從自己的安裝包匯出一次後，即可指定該檔案在本機渲染 Markdown。

```sh
muse-ai editor export ./muse-editor.html
printf '# 你好\n' | muse-ai markdown render - ./muse-editor.html
```


[macOS 安裝包分析](../ANALYSIS.zh-Hant.md)

## 從原始碼建置

CLI 使用 Go 1.23 以上。macOS 另需 Swift 工具鏈與 macOS 15 SDK，Windows 另需 .NET SDK 與 .NET Framework 4.8 參考組件。同版本的輔助程式與 CLI 須放在相同目錄。

```sh
swift build -c release
go build -o .build/muse-ai ./cli
cp .build/release/muse-ai .build/muse-ai-native-0.4.1
.build/muse-ai doctor
```

```powershell
dotnet build Windows/MuseCli.csproj -c Release
go build -o muse-ai.exe ./cli
Copy-Item Windows/bin/Release/net48/muse-ai.exe muse-ai-native-0.4.1.exe
.\muse-ai.exe doctor
```

## 重新執行測試

推送或開啟 PR 時，GitHub 會測試 macOS 和 Windows 的原始碼建置。要連同最新公開版一起下載、重複安裝及測試，在 **Actions → Platform checks → Run workflow** 選 `main`，或執行 `gh workflow run test.yml --ref main`。預設測試無須 Meta 金鑰。勾選 `live_models` 才會使用儲存庫的 `MODEL_API_KEY` Actions secret，送出一次計費文字請求和一次計費產圖請求。[查看測試紀錄](https://github.com/clonn/muse-ai-cli/actions/workflows/test.yml)

下載 v0.4.1 的使用者可在儲存庫根目錄對已安裝的 CLI 執行下列測試。需要 Python 3。它使用暫存設定目錄，確認輔助程式、MCP 回應、缺少金鑰時的行為，也會讀取 AVI 檔裡的兩個影格。

macOS

```sh
python3 Tests/cli_smoke.py "$(command -v muse-ai)" --expected-version 0.4.1
```

Windows PowerShell

```powershell
python Tests/cli_smoke.py (Get-Command muse-ai.exe).Source --expected-version 0.4.1
```

執行 `go test -run TestExplicitModelPrompts -v ./cli` 可驗證上述英、中提示詞的請求內容與模擬回覆。桌面操作由原生測試視窗驗證；macOS 需要輔助使用與螢幕錄製權限。
