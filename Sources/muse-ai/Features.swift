import Foundation

/// Evidence is from Muse 16.1 (1137910674). UI strings identify product surfaces, not callable APIs.
func printFeatures(_ search: String) throws {
    let surfaces: [(id: String, english: String, traditionalChinese: String, status: String, evidence: String)] = [
        ("desktop", "Apps, windows, screen capture and accessibility elements", "App、視窗、螢幕擷取、輔助使用元素", "local-cli", "ScreenCapture; EndoAXTree; AXUIElementPerformAction"),
        ("document", "Markdown document editing and rendering", "Markdown 文件編輯與顯示", "bundled-editor-render", "Resources/markdown-editor.html: setContent"),
        ("chat", "Main chat, side chats, search and attachments", "主對話、側邊對話、搜尋、附件", "client-surface", "HatchChatSearchContentFrame; HatchChatAttachmentPresentation"),
        ("library", "Workspace files, uploads and library", "工作區檔案、上傳與 Library", "client-surface", "HatchLibraryRoute; en_GB:1DPHkN"),
        ("artifact", "Presentations, spreadsheets, export and publication", "簡報、試算表、匯出、發佈", "client-surface", "spreadsheetWorkerClient; en_GB:2CONH1"),
        ("spaces", "Spaces and shared links", "建立空間、共用連結", "client-surface", "ConnectionsShareSpaceSheet; en_GB:1RMj5K"),
        ("tasks", "Goals, scheduled tasks, run and stop", "目標、排程、立即執行、停止", "client-surface", "HatchGoalScheduledTaskDetail; en_GB:49Ks2W"),
        ("approvals", "Approval history and one-time authorization", "核准歷史與單次授權", "client-surface", "en_GB:1Ehuiz; en_GB:1xHLDS"),
        ("browser", "Browser tasks and browser takeover", "瀏覽器任務、接管畫面", "client-surface", "BrowserTaskSummaryText; en_GB:3L27gC"),
        ("connectors", "Custom connectors and services", "自訂連接器與服務", "client-surface", "en_GB:3881KD"),
        ("skills", "Skill management", "管理技能", "client-surface", "en_GB:2R4WcR"),
        ("memory", "Memory search", "搜尋記憶", "client-surface", "en_GB:2rtblM"),
        ("agents", "Shared agents and agent definitions", "建立共用代理與編輯定義", "client-surface", "HatchSharedAgentEditorDialogs; en_GB:4lC0IJ"),
        ("voice", "Voice, dictation and call transcripts", "語音、聽寫、通話逐字稿", "client-and-native", "HatchVoiceCallEntryButton; Speech; en_GB:3G6k8Y"),
        ("mail", "Inbox and messaging", "收件匣與通訊", "client-surface", "en_GB:1Ohe2u"),
        ("whatsapp", "WhatsApp pairing", "WhatsApp 配對", "client-surface", "HatchWhatsAppCompanionDialog"),
        ("mac-services", "Contacts, calendars, reminders, photos and notifications", "聯絡人、行事曆、提醒事項、照片、通知", "partial-local-cli", "calendar.list; calendar.search; reminders.list; contacts.search; EventKit; Contacts; Photos; UserNotifications"),
        ("dictation", "Quick chat and system-wide dictation", "快速聊天、全域聽寫", "native-evidence", "Resources/en-GB.lproj/Localizable.strings; Speech"),
        ("devices", "Devices and Home Link", "裝置、Home Link", "client-surface", "en_GB:2FD6AG; en_GB:3Rrbtu"),
        ("checkout", "Checkout and payment methods", "結帳與付款方式", "client-surface", "HatchCheckoutBillingAddressFields; en_GB:1HwPjC"),
        ("games", "Game invitations", "遊戲邀請", "client-surface", "HatchGameInviteRoute")
    ]
    let rows = surfaces.map { ["feature": $0.id, "description": $0.english, "description_zh_hant": $0.traditionalChinese,
                            "status": $0.status, "evidence": $0.evidence] }
    try json(["source_build": "1137910674", "features": rows.filter { row in
        search.isEmpty || row.values.contains { $0.localizedCaseInsensitiveContains(search) }
    }])
}
