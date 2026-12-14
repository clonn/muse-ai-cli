# muse-ai-cli

[安裝與更新首頁](https://clonn.github.io/muse-ai-cli/zh-hant.html) · [English](README.md) · [版本紀錄](https://github.com/clonn/muse-ai-cli/releases)

在終端機找出桌面視窗、擷取畫面，或透過系統輔助使用介面將草稿寫入指定欄位。每個發行包都內含 CLI 和同版本的原生輔助程式。只有盤點 Muse.app、匯出其編輯器等特定命令需要原本的 App。

## 使用情境

### 從第一句 prompt 開始

依下方說明安裝 CLI。要請 Muse 回答問題或產圖，先建立 Meta Model API 專案金鑰，在目前的終端機設定。出現提示時貼上金鑰，畫面會隱藏輸入；使用費由該專案負擔。本機合成影片可直接使用，無須帳號。[取得專案金鑰](https://dev.meta.ai/docs/authentication)

macOS 終端機（zsh）：

```sh
read -rs 'MODEL_API_KEY?Meta project key: '; export MODEL_API_KEY; echo
```

Windows PowerShell：

```powershell
$env:MODEL_API_KEY = [Net.NetworkCredential]::new('', (Read-Host 'Meta project key' -AsSecureString)).Password
```

```sh
muse-ai prompt "用繁體中文寫兩句歡迎詞，給剛加入開發者社群的朋友。"
```

回答會顯示在終端機。每次執行都是獨立請求。想把草稿存起來，可用新的檔名，例如 `muse-ai prompt "寫一則聚會邀請" > invitation.txt`；`muse-ai prompt -` 可從標準輸入讀取。[官方文字 API](https://dev.meta.ai/docs/cookbook/quickstart-chat-completions)

### 從終端機請 Muse 產生 PNG

先將 Meta Model API 專案金鑰設在 `MODEL_API_KEY`，再於任一平台執行以下指令。CLI 直接呼叫官方服務，驗證回傳的 PNG 後才寫入。這個命令可獨立運作，無須瀏覽器、Muse.app 或原生輔助程式。也可以用 `--key-file` 指定私人金鑰檔或放在 `~/.config/muse-ai-cli/model-api-key`（macOS 權限 600）。網頁登入與專案 API 金鑰是兩套憑證。Meta 對成功產生的圖片計費。[官方產圖文件](https://dev.meta.ai/docs/image-generation)

```sh
muse-ai image generate --output guide.png --size 1792x1024 "Muse 吉祥物正在終端機操作桌面視窗"
```

### 將兩張截圖做成短片

準備兩張尺寸相同的截圖，或下載下方範例。這個指令會在本機輸出一段四秒的無聲 MJPEG AVI，每張圖停留兩秒。輸出時請選用新的檔名。需要分鏡時可先執行 `muse-ai prompt "替桌面操作示範寫兩個鏡頭的分鏡"`。本版可將提供的畫面合成影片，尚無文字直接生成動態影像的模型指令。

```sh
muse-ai video assemble --output demo.avi --seconds 2 mac-window.png mac-draft.png
```

[第一張畫面](docs/images/mac-window.png) · [第二張畫面](docs/images/mac-draft.png) · [實際輸出的四秒短片](docs/images/draft-review.avi)

### 在 LINE 社群發一則短文

執行 `muse-ai prompt "幫我寫一段 80 字以內的 LINE 社群短文，邀請大家分享第一個 CLI 作品。"`。打開目標社群，以 `muse-ai ui tree PID` 找到輸入欄，照下方範例用 `ui set` 放入已檢查過的短文。重新讀取畫面，確認社群名稱與草稿。如果該版本的 LINE 有提供可操作的傳送按鈕，準備好時執行 `muse-ai ui press PID FRESH_SNAPSHOT SEND_PATH`，再確認短文已出現在對話裡。單獨執行 prompt 只會產生文字。

### 回報問題時只擷取一個視窗

1. 執行 `muse-ai doctor`。擷取視窗需要在「系統設定 → 隱私權與安全性」中，為要求權限的程序開啟「螢幕錄製」。讀取和操作介面元素需要「輔助使用」。若 macOS 提示，請重新開啟終端機。
2. 執行 `muse-ai app list`，找到已有視窗的 App 並複製其 PID。
3. 列出該 App 的視窗，再擷取其中一個。請將以下 PID 和視窗 ID 換成你的查詢結果，並選擇尚未存在的輸出檔名。

```sh
muse-ai window list --pid 12345
muse-ai window capture 67890 ./window.png
```

![實際擷取的 Mac 示範視窗，列出指定程式的視窗 ID](docs/images/mac-window.png)

### 在 App 填入草稿並確認結果

`ui tree` 以 JSON 傳回目標 App 中具有焦點的視窗。若要填寫文字欄位，請將同一次回應頂層的 `snapshot` 及欄位的 `path` 傳給 `ui set`。每次操作後可重新讀取元素樹。若畫面在執行前已改變，CLI 會拒絕使用過期快照。

```sh
muse-ai ui tree 12345
muse-ai ui set 12345 SNAPSHOT ELEMENT_PATH "請校閱這份草稿"
muse-ai ui tree 12345
```

`ui press PID SNAPSHOT ELEMENT_PATH` 會請指定元件執行原生按下動作。這些命令直接操作輔助使用元素，其他 App 在前景時也可能執行。部分 App 會在回應操作時自行切到前景。收到成功回應代表 macOS 已接受要求，可再次讀取畫面核對結果。

![實際寫入後的草稿欄位，以及 CLI 回執和讀回的值](docs/images/mac-draft.png)

### 在終端機查看未來一週的會議

以下命令會搜尋未來七天內標題包含「review」的行事曆事件。若查詢權限傳回 `read_access: false`，先執行一次 `muse-ai access request calendar` 並回應 macOS 的權限提示。

```sh
muse-ai access status calendar
muse-ai calendar search "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$(date -u -v+7d +%Y-%m-%dT%H:%M:%SZ)" "review"
```

![測試 Mac 的行事曆權限檢查，當時尚未開放讀取](docs/images/mac-calendar-access.png)

上述截圖使用獨立的 macOS 原生示範視窗，畫面中的指令輸出來自實際執行。每次執行的 PID、視窗 ID 與元件路徑可能不同。

## 什麼時候用 CLI，什麼時候用 Muse.app？

| 使用情境 | muse-ai CLI | Mac 版 Muse.app |
| --- | --- | --- |
| 重複相同的視窗操作 | 指令可以寫入腳本、指定 PID，並以 JSON 驗證每一步。 | 在對話中描述目的，再檢查代理完成的結果。 |
| 在其他 App 填草稿 | 定位可寫入欄位、填值後讀回確認，可保留滑鼠位置。 | 想和代理一起決定操作步驟時，可以直接對話。 |
| 產生圖片 | 指定提示詞與輸出檔名，透過 Model API 取得 PNG；同一指令可在 Mac、Windows 重用。 | 在個人對話裡生成和查看圖片。 |
| 接續聊天、審核雲端工作 | 本版提供本機操作與產圖端點。 | 原生 App 可接續對話、查看代辦的雲端工作與核准事項。 |

![本次分析的 Mac 版 Muse 關於視窗](docs/images/muse-about.png)

![Mac 版 Muse 原生對話輸入列的局部實拍](docs/images/muse-composer.png)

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

執行 `muse-ai` 或桌面指令，CLI 會先檢查官方網站是否顯示已登入的聊天輸入框；需要時會開啟瀏覽器。請在瀏覽器完成登入，保持聊天分頁可見。CLI 只記錄瀏覽器識別碼與確認時間，密碼和 Cookie 由瀏覽器保管。產圖可使用上面的專案金鑰指令。個人文字對話目前仍需使用 Muse 用戶端。

| 指令 | 用途 |
| --- | --- |
| `muse-ai auth status` | 檢查目前可見的登入狀態。 |
| `muse-ai --timeout 60 auth login` | 需要時開啟網站，最多等 60 秒；預設等 180 秒。 |
| `muse-ai auth logout` | 在官方網站選擇登出，CLI 偵測到登入按鈕後清除本機紀錄。若發生重新導向或按鈕文字不受支援，確認可能逾時。 |
| `muse-ai auth forget` | 僅刪除本機登入紀錄。 |
| `muse-ai data clear` | 清除 CLI 的登入、錯誤與回報紀錄。瀏覽器可另外登出。 |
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

提供 `doctor`、`auth_status`、`app_list`、`window_list` 四種 MCP 工具。請先在終端機完成瀏覽器登入，再查詢桌面資訊。專案另附 Codex 與 Claude plugin manifest、MCP 設定及[桌面操作 skill](skills/muse-ai/SKILL.md)。Claude Code 可用 `claude --plugin-dir /path/to/muse-ai-cli` 載入。手動註冊 MCP 與安裝 plugin 擇一即可。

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


[macOS 安裝包分析](ANALYSIS.zh-Hant.md)

## 從原始碼建置

CLI 使用 Go 1.23 以上。macOS 另需 Swift 工具鏈與 macOS 15 SDK，Windows 另需 .NET SDK 與 .NET Framework 4.8 參考組件。同版本的輔助程式與 CLI 須放在相同目錄。

```sh
swift build -c release
go build -o .build/muse-ai ./cli
cp .build/release/muse-ai .build/muse-ai-native-0.2.0
.build/muse-ai doctor
```

```powershell
dotnet build Windows/MuseCli.csproj -c Release
go build -o muse-ai.exe ./cli
Copy-Item Windows/bin/Release/net48/muse-ai.exe muse-ai-native-0.2.0.exe
.\muse-ai.exe doctor
```

## 重新執行測試

推送或開啟 PR 時，GitHub 會測試 macOS 和 Windows 的原始碼建置。要連同最新公開版一起下載、重複安裝及測試，在 **Actions → Platform checks → Run workflow** 選 `main`，或執行 `gh workflow run test.yml --ref main`。預設測試無須 Meta 金鑰。勾選 `live_models` 才會使用儲存庫的 `MODEL_API_KEY` Actions secret，送出一次計費文字請求和一次計費產圖請求。[查看測試紀錄](https://github.com/clonn/muse-ai-cli/actions/workflows/test.yml)
