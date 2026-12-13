# muse-ai-cli

[English](README.md)

`muse-ai` 是獨立開發的 macOS 命令列工具。你可以列出正在執行的 App、擷取指定視窗、讀取輔助使用元素樹，以及填入文字或操作按鈕。多數命令輸出 JSON，方便串接腳本。桌面操作直接在本機執行，無須安裝 Muse.app 或登入 Meta 帳號。

## 安裝

預編譯版本適用於 **Apple Silicon Mac，需 macOS 15 或更新版本**。

```sh
brew tap clonn/muse-ai-cli https://github.com/clonn/muse-ai-cli
brew install clonn/muse-ai-cli/muse-ai
muse-ai --version
muse-ai doctor
```

### 手動安裝

從同一個版本下載壓縮包和校驗碼。以下指令會將 v0.1.0 安裝到目前使用者的目錄。[下載發行檔](https://github.com/clonn/muse-ai-cli/releases/tag/v0.1.0)

```sh
(
  set -eu
  work=$(mktemp -d)
  trap 'rm -rf "$work"' EXIT
  cd "$work"
  release=https://github.com/clonn/muse-ai-cli/releases/download/v0.1.0
  curl -fL -O "$release/muse-ai-macos-arm64.tar.gz"
  curl -fL -O "$release/SHA256SUMS"
  shasum -a 256 -c SHA256SUMS
  tar -xzf muse-ai-macos-arm64.tar.gz
  mkdir -p "$HOME/.local/bin"
  install -m 755 muse-ai "$HOME/.local/bin/muse-ai"
)
"$HOME/.local/bin/muse-ai" --version
```

若想在 zsh 直接輸入 `muse-ai`，請把 `export PATH="$HOME/.local/bin:$PATH"` 加入 `~/.zshrc`，再開啟新的終端機。預編譯執行檔採用 ad-hoc 簽署；若環境要求在本機編譯，可使用以下方式。

### 從原始碼編譯

先安裝 macOS SDK 與 Swift 工具鏈。已在 Swift 6.1.2 驗證。

```sh
git clone https://github.com/clonn/muse-ai-cli.git
cd muse-ai-cli
git checkout v0.1.0
swift build -c release
.build/release/muse-ai --version
```

## 第一次擷取視窗

1. 執行 `muse-ai doctor`。擷取視窗需要在「系統設定 → 隱私權與安全性」中，為要求權限的程序開啟「螢幕錄製」。讀取和操作介面元素需要「輔助使用」。若 macOS 提示，請重新開啟終端機。
2. 執行 `muse-ai app list`，找到已有視窗的 App 並複製其 PID。
3. 列出該 App 的視窗，再擷取其中一個。請將以下 PID 和視窗 ID 換成你的查詢結果，並選擇尚未存在的輸出檔名。

```sh
muse-ai window list --pid 12345
muse-ai window capture 67890 ./window.png
```

## 操作 App

`ui tree` 以 JSON 傳回目標 App 中具有焦點的視窗。若要填寫文字欄位，請將同一次回應頂層的 `snapshot` 及欄位的 `path` 傳給 `ui set`。每次操作後可重新讀取元素樹。若畫面在執行前已改變，CLI 會拒絕使用過期快照。

```sh
muse-ai ui tree 12345
muse-ai ui set 12345 SNAPSHOT ELEMENT_PATH "請校閱這份草稿"
muse-ai ui tree 12345
```

`ui press PID SNAPSHOT ELEMENT_PATH` 會請指定元件執行原生按下動作。這些命令直接操作輔助使用元素，其他 App 在前景時也可能執行。部分 App 會在回應操作時自行切到前景。收到成功回應代表 macOS 已接受要求，可再次讀取畫面核對結果。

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

## 目前範圍

本版提供桌面及本機系統服務命令。聊天同步測試透過 Chrome 的輔助使用介面操作已登入的 Muse 網頁。直接登入 Muse 帳號、獨立聊天指令及模型推論仍待實作。功能索引也包含在 Muse.app 中觀察到的功能，各項目皆有狀態欄位。[技術分析](ANALYSIS.zh-Hant.md)

透過 Homebrew 安裝後，可執行 `brew update && brew upgrade clonn/muse-ai-cli/muse-ai` 更新，或以 `brew uninstall clonn/muse-ai-cli/muse-ai` 移除。手動安裝者可移除 `~/.local/bin/muse-ai`。
