# Muse.app 16.1 的安裝包解析與 CLI 移植

對象是 `/Applications/Muse.app`，bundle ID `com.meta.endo`，Meta Platforms, Inc. 簽署，build `1137910674`。本輪直接讀取安裝包的目錄、Mach-O 連結與符號、前端程式及在地化資源。Swift package 中的 `muse-ai` 是已可建置的實作。下文的「資源中有此功能」與「可從 CLI 呼叫」各有獨立證據。

## 安裝包內到底有什麼

`muse-ai inspect` 實際列出本版 Contents 下的 307 個一般檔、8 個符號連結及 988 個前端 chunk 名稱。一般檔共 290,141,164 bytes。檔案清單完整列舉不代表每個函式均已還原或測試。底下列出能直接影響移植選擇的發現。

| 部分 | 本機證據 | 移植含義 |
| --- | --- | --- |
| 原生宿主 | `MacOS/Muse` 約 180.5 MB，包含 arm64 / x86_64；另有 Crashpad 及兩個 Locked Use helper。自帶 Frameworks 目錄只有 Sparkle | 主執行檔承載 AppKit、SwiftUI、WKWebView 和工具整合。套件中未見有穩定呼叫契約的獨立 Muse 代理 SDK |
| 本機桌面操作 | arm64 動態匯入含 `AXUIElementCopyAttributeValue`、`AXUIElementSetAttributeValue`、`AXUIElementPerformAction`、`CGEventCreateKeyboardEvent`、`CGEventPost`、`SCShareableContent` 和 `SCScreenshotManager`；本機可辨認 `EndoAXTree`、`ScreenCapture` 型別 | 可用公開 macOS API 對應重作。新 CLI 可直接選窗、擷取、讀寫及操作可及性元件。原 App 的操作策略、完整權限規則、全域鍵盤行為仍未移植 |
| 客戶端介面 | `Resources/hatch/index.html` 為 45,815,385 bytes，SHA-256 為 `a9c7430442aee045fc9ca18b11380c6bdd7920b9bc55477382e216ee46635c7a`。內嵌 988 個唯一 chunk。啟動器以 Blob URL 及 import map 載入，入口含 `rolldown-runtime` 及 `endo-initial` | 可完整列出隨版發布的 JS 段名。計數包括語法、圖示與 UI 元件，不能解讀為 988 項產品功能 |
| 文件編輯器 | `Resources/markdown-editor.html` 是另一個 482,451 bytes 的自包含網頁，提供 `setContent`、`flushAndGetContent`、`setTheme` 等原生宿主橋接；底層有 Lexical 編輯器 | 此元件已從 GUI 宿主中分離。CLI 用原版編輯器渲染本機輸入；可先從自己的安裝包匯出該檔，日後明確指定副本。此功能已測試，無須 Meta 帳號 |
| 系統服務 | 主程式連結 EventKit、Contacts、Photos、Speech、AVFoundation、Vision、UserNotifications 等。Info.plist 有行事曆、提醒事項、相機、麥克風等用途聲明 | 能定位原生整合邊界。僅連結 framework 無法證明每一個 API 用法或權限已獲准 |
| 語系與其他資源 | 46 個原生 `.lproj` 目錄；前端另有 54 個語系 JSON，英式英文 10,193 鍵、臺灣繁中 10,188 鍵。含語音音效、動畫、字體 | 可交叉核對 UI 和功能名稱，但用戶端包也含其他平台及受帳號條件控制的文案 |
| 啟動與對外介面 | Info.plist 註冊 `hatch`、`endo-window`。未找到 AppleScript dictionary 或宣告可提交 prompt、指定聊天室並回傳結果的 CLI 參數 | scheme 註冊只證明能分派 URL；尚未驗證有上述命令契約 |

## 功能與命令對照

`muse-ai features` 附 21 組此版證據索引，可用英文或繁中搜尋。每筆含功能名稱、目前狀態、代表 chunk、匯入符號或可重查的翻譯鍵。它是人工整理的功能族群，完整 chunk 與安裝檔清單由 `inspect` 產出。

| 原版能力 | 安裝包證據例 | CLI 目前可做到什麼 |
| --- | --- | --- |
| 原生桌面工具 | `EndoAXTree`、ScreenCaptureKit、Accessibility | `app list/open`、`window list/capture`、`ui tree/press/set`、`doctor`；用系統介面獨立實作 |
| Markdown 本機顯示與編輯 | `markdown-editor.html` 實際有輸入／匯出橋接 | `editor export`、`markdown render`，真正執行原編輯器的渲染。輸出 HTML 片段。互動式格式工具列、雲端文件發佈尚未移植 |
| 聊天與附件 | `HatchChatSearchContentFrame`、`HatchChatAttachmentPresentation`，繁中鍵 `20URyp` 描述對話離線後等待重連 | 已在登入的 Chrome 網頁用 CLI 送出一則訊息，從網頁讀回完整回覆，並由使用者確認 Mac App 同步。CLI 自行登入、列出歷史與串流讀取仍未驗證。 |
| 工作區與產物 | `HatchLibraryRoute`、`HatchFileEditor`、`spreadsheetWorkerClient`；有簡報、PDF/HTML 匯出、發佈文案 | 原生 Markdown 元件僅覆蓋其中一部分。雲端檔案列表、試算表運算與簡報匯出各需分別驗證 |
| 任務、核准與瀏覽器 | `useHatchScheduledTaskList`、`HatchGoalScheduledTaskDetail`、`HatchApprovalCardDeck`、`BrowserTaskSummaryText` | 可辨識控制畫面。有關任務是否已執行、核准是否生效，要由實際執行服務回報 |
| Spaces、共用代理、技能、記憶與連接器 | `ConnectionsShareSpaceSheet`、`HatchSharedAgentEditorDialogs`；en_GB 的 `2R4WcR`、`2rtblM`、`3881KD` | 介面與語意已辨識；共用對象、記憶庫與連接器狀態尚未取得 |
| 語音、通訊與其他服務 | `HatchVoiceCallEntryButton`、`HatchWhatsAppCompanionDialog`、`HatchCheckoutBillingAddressFields`、`HatchGameInviteRoute`，另有郵件、裝置與 Home Link 文案 | 其中包含 Mac 原生能力及跨平台產品介面。目前均作為盤點項目 |

**原生工具名稱。** arm64 主程式可直接找到 `computer.observe`、`computer.control`、`screen.snap`、`calendar.list`、`calendar.search`、`reminders.list`、`contacts.search`、`notes.search` 等字串，以及 `ReminderReader.swift`、`NotesWriter.swift` 等建置時檔名。已保存選定的原生證據至 `analysis/muse-16.1-native-evidence.json`。這比只看用途說明更具體，但仍不足以還原完整參數、權限與回傳契約。CLI 已用 EventKit、Contacts 實作依時間列出行事曆事件、依標題篩選、列出未完成提醒、依名字搜尋聯絡人。須先由該 CLI 獲准存取對應系統服務。本輪驗證編譯、權限查詢及輸入錯誤路徑，未查詢個人事件、提醒或聯絡人。原版的 Notes、行事曆與提醒事項寫入、刪除等能力仍待移植。

**同一個人代理的邊界。** Meta 公開架構說明將代理工作環境與持久狀態置於使用者專屬的雲端 VM。本機包有客戶端、畫面與本機動作工具。此次並未從安裝包取得可獨立部署的模型、個人 VM、既有聊天資料庫或第三方使用者登入契約。聊天和任務即使能從畫面定位，仍需合法的帳號連線及可驗證的往返結果。以開發者 Model API 新建另一個代理會改變產品語意。[Muse 架構](https://muse.ai/blog/security-and-safety-for-ai-agents-our-approach-with-muse)

若要讓 CLI 取代 Mac 客戶端而延用個人代理，**伺服器可以繼續由 Meta 執行**。要補的是受支援或可經本人授權驗證的客戶端流程。靜態掃描中，18 個 chunk 含 `sendMessage` 字面值（包括 `HatchChatActionLink` 等非主對話元件），排程詳情與狀態元件則引用 `useHatchScheduledTaskList`。前者可能只是 UI callback 名稱，後者是讀取排程清單的前端線索。兩者都無法單獨證明對外傳輸契約。驗收應以同一個測試帳號、同一個對話識別、唯一字串的訊息及對應回覆作準，並確認重連後能在原本的 Muse 介面看到同一則記錄。若是任務操作，另需驗證任務 ID、核准與最終結果。

## 建置與操作

Apple Silicon 的預編譯包可從 [GitHub Releases](https://github.com/clonn/muse-ai-cli/releases) 下載，只含獨立執行檔。解壓後可執行 `./muse-ai --help`。這是本機開發版本，未作 Developer ID 簽署與公證。

本機可分別執行 `muse-ai access status calendar` 與 `muse-ai access request calendar`；後者是使用者明確要求時才呼叫的系統授權流程。可選的服務另有 `reminders` 和 `contacts`。行事曆區間採含時區的 ISO-8601。

在此工作目錄執行 `swift build -c release`，產物為 `.build/release/muse-ai`。本輪建置主機是 Apple Silicon、macOS 15.5、Swift 6.1.2。開發套件以 macOS 15 為目標，這次只編譯本機架構。

```sh
.build/release/muse-ai features 文件
.build/release/muse-ai inspect > muse-bundle.json
.build/release/muse-ai doctor
.build/release/muse-ai app list
.build/release/muse-ai window list --pid 12345
.build/release/muse-ai window capture 1234 ./window.png
.build/release/muse-ai ui tree 12345
```

上面的 PID 和 window ID 為範例。對 `ui press PID SNAPSHOT ELEMENT_PATH` 與 `ui set PID SNAPSHOT ELEMENT_PATH TEXT`，使用最新 `ui tree` 輸出的 snapshot 與元素 path。AX 操作以該 PID 的 focused window 為範圍，畫面擷取以 window ID 為範圍。snapshot 比對程序啟動時間與已走訪的樹；它受深度與節點數上限約束，不能保證識別內容完全相同的兩個視窗。系統接受操作後回傳 `accepted_by_accessibility`，呼叫端可再次讀樹驗證效果。螢幕錄製、輔助使用的實際權限透過 `doctor` 查詢。

直接安裝時，CLI 不附 Meta 的前端程式。若要使用離線 Markdown 元件，在持有原版的機器匯出一次即可，之後可顯式指定副本。現有檔不會被覆寫。CLI 驗證版本對應的 SHA-256，以非持久 WKWebView 載入，禁止遠端資源，以 stdin 或檔案接收 UTF-8 Markdown。

```sh
.build/release/muse-ai editor export ./muse-editor-16.1.html
printf '# 本機測試\n\n**粗體**\n' | .build/release/muse-ai markdown render - ./muse-editor-16.1.html
```

## 本機驗收

- **同帳號聊天同步（2026-12-13）。** 使用者在 Chrome 登入 muse.ai。確認目前網域與空白輸入框後，以 `muse-ai ui set` 填入帶唯一編號的測試訊息，並以 `muse-ai ui press` 按下網頁的傳送鍵。終端機透過 macOS Accessibility 讀回包含該編號的獨立回覆，使用者隨後確認在 Mac Muse.app 看見同一筆紀錄。此路徑依賴已登入的瀏覽器和輔助使用權限；直接連線服務與無瀏覽器執行仍待驗證。

- 在獨立的測試 App 視窗通過 `Tests/desktop_smoke.py`。測試列舉該 PID 的視窗、擷取 PNG、讀元素、修改並讀回文字、拒絕舊 snapshot，且按鈕動作確實在測試 App 產生預期記號。
- 以從原版匯出的獨立 editor HTML，透過 stdin 成功把繁中 Markdown 標題、粗體、emoji 轉為 HTML，另驗證空白文件及拒絕覆寫。
- `inspect` 完成 307 個一般檔案的 SHA-256、8 個符號連結及 988 個 chunk 的列舉，並儲存於 `analysis/muse-16.1-inventory.json`。這些是本版觀察結果。
- 桌面驗收在本機已授權的 macOS 15.5 桌面工作階段執行。未以未安裝 Muse.app 的乾淨 Mac、其他作業系統版本、多螢幕或多使用者環境進行驗收。

## 與先前 REA 研究的關係

以上實作依據 Muse.app 本身；下列資料保留作為工程選項與比較。

## REA 7.1.0 能提供的部分

查驗以已發佈的 `rea-agents-7.1.0` 為準。原始碼觀察涵蓋工具註冊、呼叫邊界與 Swift helper。本機建置和執行結果另列於下表。[正式發行](https://github.com/morluto/rea/releases/tag/rea-agents-7.1.0) · [套件與 Node 需求](https://github.com/morluto/rea/blob/57fb885602b99388366fd3a55d2c0dbf3ac12ac3/package.json)

| REA 介面 | 操作對象 | 與本案的關係 |
| --- | --- | --- |
| `inspect_desktop_application` | 磁碟上的安裝目錄、檔頭、元資料 | 可進一步盤點 Muse.app 的組成；不能用來操作當前視窗。[安裝目錄分析](https://github.com/morluto/rea/blob/57fb885602b99388366fd3a55d2c0dbf3ac12ac3/docs/desktop-applications.md) |
| `observe_native_ui` | 已啟動 App，明確指定 PID 與 window ID | macOS 14+ 可用 ScreenCaptureKit 擷取單窗，用 Accessibility 讀取元素樹。檢查目標身分能降低操作落到錯誤視窗的風險。[選窗與識別](https://github.com/morluto/rea/blob/57fb885602b99388366fd3a55d2c0dbf3ac12ac3/docs/guides/native/native-investigation.md#L1313-L1359) |
| `capture_native_ui_scenario` | 同一視窗中的 Accessibility 元件 | 依元素路徑按下控制項、增減值、寫入可編輯值或等待。未支援一般座標點擊、拖曳或全域快捷鍵。動作完成後若觀察失敗，會保留部分結果，適合借鏡來避免重複送出。[工具語意](https://github.com/morluto/rea/blob/57fb885602b99388366fd3a55d2c0dbf3ac12ac3/docs/guides/native/native-investigation.md#L1363-L1388) |
| `start_build_computer` / `act_on_build_computer` | Linux + Docker + agentenv 建立的桌面 | 適用於隔離測試環境。在 Mac 上操作 Finder、TextEdit 等 App 應走前述原生工具或 Peekaboo。[Build computer 文件](https://github.com/morluto/rea/blob/57fb885602b99388366fd3a55d2c0dbf3ac12ac3/docs/desktop-build-computer.md) |

**本機驗證。** 在 macOS 15.5、arm64、Swift 6.1.2 上，將正式版的三個 Swift 原始檔下載至暫存目錄，用本機 `xcrun swiftc` 成功編譯 helper。傳入不存在的 PID，關閉 screenshot 與 accessibility 欄位，得到預期的 JSON 錯誤 `{"ok":false,"code":"pid-not-application"}`（節錄）。這驗證了這台 Mac 上的建置、啟動與失效目標處理。此次沒有對真實視窗讀取、輸入或截圖，也未安裝 REA。上游執行時會編譯 helper，作為終端使用者依賴時應考慮 Xcode Command Line Tools、Node 版本及權限歸屬。[Helper 原始碼](https://github.com/morluto/rea/blob/57fb885602b99388366fd3a55d2c0dbf3ac12ac3/bridge/native/ReaNativeUI.swift) · [上游編譯方式](https://github.com/morluto/rea/blob/57fb885602b99388366fd3a55d2c0dbf3ac12ac3/src/native/NativeUiHelperRuntime.ts#L51-L91)

### 相關 skills 與較短的原型路線

- **REA 的 `reverse-engineer-anything` 與 `rea-tool-design`。** 前者教既有 agent 選用已安裝的分析工具；後者適合參考工具輸入、部分成功、錯誤與重試契約。值得沿用的原則是同一個工具核心同時供 CLI、MCP 使用，並從 MCP 實際列出的 tools 判斷能力。[主 skill](https://github.com/morluto/rea/blob/57fb885602b99388366fd3a55d2c0dbf3ac12ac3/.agents/skills/reverse-engineer-anything/SKILL.md) · [工具設計 skill](https://github.com/morluto/rea/blob/57fb885602b99388366fd3a55d2c0dbf3ac12ac3/.agents/skills/rea-tool-design/SKILL.md)
- **Peekaboo 的上游 `peekaboo` skill。** 已核對 v4.9.12 的原始文件：它教 agent 如何取得視窗 ID、讀當前 snapshot、用元素 ID 操作，再重新觀察。該版本提供 macOS 15+ 的原生 CLI 及本機 stdio MCP；官方亦分開發佈 menu-bar App 和 arm64/x86_64 CLI。快速驗證可採用預編譯 CLI。發行包所附相容性 dylib 需保留。技能檔是操作指引，產品安裝流程仍需提供真正的執行檔與 macOS 權限診斷。[上游 skill](https://github.com/openclaw/Peekaboo/blob/v4.9.12/skills/peekaboo/SKILL.md) · [發行資產](https://github.com/openclaw/Peekaboo/releases/tag/v4.9.12) · [權限說明](https://github.com/openclaw/Peekaboo/blob/v4.9.12/docs/permissions.md)
- **最小整合。** 在 Muse Code 的 MCP 設定中將本機 server 的 command 指向 Peekaboo 的執行檔，args 使用 `["mcp"]`，transport 使用 stdio。由同一個 Muse Code 會話調用檔案工具、shell 和桌面工具，Peekaboo 使用確定目標的操作模式。首個驗收以 TextEdit 中可讀回的唯一文字核對結果。需分別驗證純 CLI 的權限歸屬、安裝依賴和兩端工具協商。本輪沒有啟動該整合。[上游 MCP 契約](https://github.com/openclaw/Peekaboo/blob/v4.9.12/docs/MCP.md)

## v0.2.0 產圖與桌面測試

由網頁送出的產圖要求，結果出現在 Muse 16.1 的原生對話。原生輸入列透過輔助使用介面呈現為單一按鈕，同時包含輸入和附件；測試按下時開啟檔案選擇器，隨後已取消。這次觀察不足以建立可用的原生送圖指令。

獨立 CLI 使用開發者專案金鑰向官方 Muse Image 端點送出單次請求。測試涵蓋請求格式、PNG 解碼、毀損資料、權限錯誤與避免覆寫檔案。發佈時仍待專案金鑰完成線上成功驗證。網頁產生的圖片沒有作為 CLI 產圖範例。[官方端點](https://dev.meta.ai/docs/image-generation) · [產圖測試](cli/image_test.go)

README 的實拍來自獨立 macOS 示範視窗，包含列出並擷取指定視窗、寫入草稿及讀回驗證。Windows runner 亦對測試用 WinForms 視窗完成擷取、填值和按鈕操作。[Windows 測試程式](Tests/windows_desktop.ps1)
