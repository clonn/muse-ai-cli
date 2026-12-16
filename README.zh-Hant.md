# muse-ai CLI

執行 `muse-ai`，貼上截圖請 Muse 解說畫面，或輸入 `muse-ai 幫我寫兩句開發者社群的歡迎詞` 直接提問。聊天沿用瀏覽器中的 Muse 登入狀態，無須 API 金鑰。發行包內含原生輔助程式，無須安裝 Muse.app。

[English](README.md) · [圖文安裝指南](https://clonn.github.io/muse-ai-cli/zh-hant.html)

![Muse CLI 吉祥物在藍色終端機旁操作鍵盤](docs/images/muse-ai-studio.webp)

## 安裝

**Mac** · 適用於 Apple Silicon、macOS 15 以上。在「終端機」貼上這一行。安裝完成後開啟新的分頁；安裝程式會在需要時將指令目錄加入 zsh 設定。

```sh
curl -fsSL https://github.com/clonn/muse-ai-cli/releases/latest/download/install.sh | /bin/sh
```

**Windows** · 適用於 Windows 11 x64。在 PowerShell 貼上這兩行。

```powershell
Invoke-WebRequest https://github.com/clonn/muse-ai-cli/releases/latest/download/install.ps1 -OutFile "$env:TEMP\muse-install.ps1" -ErrorAction Stop
& "$env:TEMP\muse-install.ps1"
```

更新時再執行一次安裝指令即可。若 Windows 限制執行腳本，可下載 ZIP，將兩個執行檔一起解壓縮。[下載發行包](https://github.com/clonn/muse-ai-cli/releases/latest)

## 在終端機對話

執行 `muse-ai login` 開啟或確認 [Muse 網頁](https://muse.ai/)。登入後選取要使用的聊天分頁，保持訊息欄空白。Mac 支援 Chrome、Safari 或 Edge，Windows 支援 Edge 或 Chrome。macOS 請在「系統設定 → 隱私權與安全性 → 輔助使用」允許終端機。Cookie 由瀏覽器保管。

```sh
muse-ai login
muse-ai
```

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

## 傳送單則訊息

選一個指令執行，在瀏覽器查看回覆。

```sh
muse-ai 幫我寫兩句開發者社群的歡迎詞
muse-ai "Write a short welcome for our developer group."
```

```text
Submitted in Muse. Read the reply in your browser.
```

## 查看設定與交辦任務

執行 `muse-ai permissions` 查看本機桌面權限，`muse-ai devices` 查看本機平台和瀏覽器登入狀態，`muse-ai files list .` 列出本機檔名和類型。這些指令不會上傳檔案或列出帳號的所有裝置。Mac 另可用 `muse-ai appointments calendar FROM_ISO TO_ISO` 讀取已授權的本機行事曆，起訖時間需含時區。

在 Mac 上啟動 Muse.app 並開啟終端機的輔助使用權限後，可用 `muse-ai permissions open`、`muse-ai devices open`、`muse-ai connectors open` 或 `muse-ai files open` 開啟對應設定頁。已在 Muse 17.1 繁中介面驗證，程式也會辨識英文標籤。這些指令不會變更設定。

下列指令透過瀏覽器中選取的 Muse 對話處理。在指令名稱後加上 `--preview` 即可離線預覽訊息，不會送出。

```sh
muse-ai connectors
muse-ai calls prepare "詢問週末營業時間"
muse-ai appointments --preview search "台北週五下午"
muse-ai video edit "剪掉開頭三秒"
```

單獨執行 `connectors`、`calls`、`appointments` 或 `video` 會送出唯讀查詢。請先在對話中分享要編輯的影片。本機合成可用 `muse-ai video assemble --output demo.avi frame.png`。送出回條只代表訊息已提交，實際可用功能、核准與結果請在 Muse 確認。

TUI 中的 `/permissions`、`/devices`、`/connectors`、`/files`、`/video`、`/calls` 和 `/appointments` 都會傳送對話提問。可輸入 `/appointments search 週五下午`。兩種介面也都可在七個指令後加上 `ask 你的問題`。

## 選用 Model API

需要將文字輸出到標準輸出或儲存 PNG 時，可另行登入 Meta Model API，費用計入你的專案。

```sh
muse-ai api login
muse-ai prompt "Write a short welcome."
muse-ai image generate --output welcome.png "一個小機器人在聚會門口歡迎開發者"
```

如果想操作桌面，先執行 `muse-ai doctor` 查看系統權限。你可以擷取指定視窗，或把草稿填進其他 App，再讀回確認。

![Mac 的草稿欄位，顯示 CLI 實際填入並讀回的內容](docs/images/mac-draft.png)

影片合成、桌面指令、MCP、plugin、原始碼建置與 CI，請見[開發與進階使用指南](guides/developer.zh-Hant.md)。

要用代理執行同一組指令，可載入 [muse-ai 技能](skills/muse-ai/SKILL.md)。安裝後可執行 `muse-ai --version`，v0.5.0 的輸出是 `muse-ai 0.5.0`。[查看發行包的雙平台測試結果](https://github.com/clonn/muse-ai-cli/actions/workflows/release-check.yml)。
