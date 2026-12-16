# Muse for Mac 17.1 相較 16.1 的變化

2026-12-15（台北）在 Apple Silicon Mac 檢查。已安裝的 Muse 17.1（1140073630）與當日 [production 更新來源](https://www.facebook.com/endo/release/appcast.xml?channel=production) 相符。更新摘要未逐項列出功能。比較基準為唯讀掛載的 Muse 16.1（1137910674），主程式雜湊與[前次盤點](muse-16.1-inventory.json)相符。

## 在 17.1 實際看到的介面

用 [REA 7.0.0](https://github.com/morluto/rea) 的原生 UI 工具，指定 Muse 程序、執行檔雜湊和視窗，透過 macOS Accessibility 的 `AXUIElementCopyAttributeValue` 讀取控制項、`AXUIElementPerformAction` 操作按鈕。未截圖，未記錄帳號、對話或個人路徑。

- 主視窗有文字輸入區、搜尋及分享按鈕。
- 從 Muse 選單開啟「設定」，點選「裝置」後頁面標題變成「裝置」。切到「權限」後出現「連接器預設設定」、「網路存取預設設定」和「管理權限」。
- 點「檔案和資料夾」後出現同名頁面及「返回」按鈕。未在該頁讀到「允許的資料夾」、「唯讀」或「訊息附件存取權限」。關閉設定後再次讀到聊天輸入區。未更動設定或授權。

舊版僅比對安裝包，因此不能把上述入口都算成 17.1 新增功能。

## 兩版安裝包的差異

以下為 17.1 新增的文字或模組。這些證據可說明產品方向，無法判定帳號、地區或伺服器是否已開放。未測試線上交易、預約、通話或上傳。

| 項目 | 新版呈現的使用情境 | 可追查的資源鍵或模組 |
|---|---|---|
| Mac 存取範圍 | 加入允許的資料夾、移除授權、顯示唯讀狀態。允許父資料夾後，明確封鎖的子資料夾仍受保護。另有單獨存取「訊息」附件的說明，列出的 App 和資料夾可不授予完整磁碟存取權限。 | 原生繁中 `1xSNl`、`dpHwY`、`3KSJtl`、`3PUhJu`、`3FEiC1`、`1j57DT` |
| 連接器 | 分開列出可讀、可寫項目，顯示開發者、隱私政策、範例和地區限制。 | `1v3imp`、`3qDXoB`、`2zUHqo` |
| 影片 | 左右鍵選影格，按 Enter 或直接輸入評論，另有延長、調整尺寸和裁剪影片的操作。16.1 已有媒體編輯器。 | `2q8PBS`、`1gCwq7`、`2Z6Mvn`、`3Qo2XR`、`hatchMediaEditShortcuts` |
| 預約 | 在地圖或清單找服務提供者、看評價與可約時段，將預約請求送回聊天。送出請求不代表預約成功。 | `3qK0Ve`、`4Cbqh8`、`2p80eM` |
| 通話與分享 | 通話後的待辦事項、選取建議並以本人身分送回原對話、開啟分享回覆的錯誤處理。16.1 已有通話側欄。 | `rdWst`、`mmQuz`、`HatchPhoneCallCard.react`、`sealedReplyShare` |
| 購物與付款 | Walmart 購物籃讀取授權、付款確認，以及 Muse Wallet 跨裝置卡片異動提示。 | `2OL9r2`、`DBZei`、`222hon`、`HatchPaymentVerificationDialog.react` |
| 隱私與移轉 | 檢視非機密連接器、選擇保留或重設權限、檢查含自訂程式碼的作品。 | `19nqBD`、`4l3fTh`、`3dL1Vu`、`cvmMigrationReview` |
| 小型企業 | 新增行銷企劃、產品圖、客戶回覆等使用指南。指南提到的服務未逐一驗證。 | `2m9A10`、`3ZUmtO`、`3pPNU3` |

原生 `zh-Hant.lproj/Localizable.strings` 從 606 增至 637 個鍵，新增 31 個。內嵌網頁 `hatch/i18n/zh_TW.json` 從 10,188 增至 10,410 個鍵，新增 288、移除 66、修改 19。表中網頁文案另參照 `en_GB.json`。內嵌前端分塊從 988 增至 989，名稱比對已忽略建置雜湊。

## 對 muse-ai CLI v0.4.1 的意義

可優先測試只授權一個測試資料夾，再用無私人內容的檔案驗證讀取、寫入及封鎖子目錄。macOS 選取資料夾可參考 Apple 的 [NSOpenPanel](https://developer.apple.com/documentation/appkit/nsopenpanel)，這是 CLI 可採用的公開 API，尚未證實 Muse 內部用哪種方式實作。這次沒有找到可據以新增預約或付款指令的公開服務 API。

兩版的 `markdown-editor.html` SHA-256 均為 `73039b8d8595151b4668e959a49c79e4a00a35c95af0635a77faa4c13e3f666e`，符合 [Editor.swift](../Sources/muse-ai/Editor.swift) 的檢查值。該選用介面仍依賴 Muse.app，且匯出資訊固定標示舊 build。這次只確認資源相同，未做 CLI 端到端相容性測試。
