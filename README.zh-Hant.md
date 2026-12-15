# muse-ai CLI

要為開發者社群寫歡迎詞？執行 `muse-ai 幫我寫兩句開發者社群的歡迎詞`，回答就會出現在終端機。你也可以為貼文產生 PNG，或把兩張截圖合成四秒短片。文字與圖片使用 Meta Model API，短片在本機合成。發行包內含桌面輔助程式，無須安裝 Muse.app。

[English](README.md) · [圖文安裝指南](https://clonn.github.io/muse-ai-cli/zh-hant.html)

![專案插畫：藍色終端機旁的草稿、風景相片與膠卷](docs/images/muse-ai-studio.webp)

**版本差異**：下方安裝指令下載公開版 v0.3.1。若使用 0.4.0 測試版，`muse-ai login` 會連接 [Muse 網頁](https://muse.ai/)。直接提問會在選取的聊天分頁送出，請在網頁查看回覆。使用 Model API 時改執行 `muse-ai api login` 和 `muse-ai prompt "問題"`。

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

## 連接帳號，只需一次

```sh
muse-ai login
```

瀏覽器會打開 Meta 的 **API keys** 頁面。登入後，按 **Create API key** 並複製金鑰。回到終端機貼上、按 Enter；貼上時畫面會隱藏輸入。CLI 會確認金鑰有效並記在這台電腦。看到 **Connected to Meta** 就能關閉瀏覽器，之後可直接使用。文字與圖片的使用費計入你的 Meta 專案。[Meta 帳號說明](https://dev.meta.ai/help/api-keys/create-api-key)

## 試試看

```sh
muse-ai 幫我寫兩句開發者社群的歡迎詞
muse-ai "Write a short welcome for our developer group."
```

回答會直接顯示在終端機。想為這則短文配圖，可以選一個新的檔名：

```sh
muse-ai image generate --output welcome.png "一個小機器人在聚會門口歡迎開發者"
```

如果想操作桌面，先執行 `muse-ai doctor` 查看系統權限。你可以擷取指定視窗，或把草稿填進其他 App，再讀回確認。桌面操作使用獨立的 Muse 網頁登入，第一次執行時 CLI 會引導你完成。

![Mac 的草稿欄位，顯示 CLI 實際填入並讀回的內容](docs/images/mac-draft.png)

影片合成、桌面指令、MCP、plugin、原始碼建置與 CI，請見[開發與進階使用指南](guides/developer.zh-Hant.md)。

要用代理執行同一組指令，可載入 [muse-ai 技能](skills/muse-ai/SKILL.md)。安裝後可執行 `muse-ai --version`，v0.3.1 的輸出是 `muse-ai 0.3.1`。[查看發行包的雙平台測試結果](https://github.com/clonn/muse-ai-cli/actions/runs/49442008798)。
