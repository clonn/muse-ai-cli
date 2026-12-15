using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Runtime.InteropServices;
using System.Windows.Forms;
using System.IO;
using System.Linq;
using System.Windows.Automation;
using System.Web.Script.Serialization;
using Microsoft.Win32;

internal static class Program {
    internal static readonly JavaScriptSerializer Json = new JavaScriptSerializer { MaxJsonLength = 16000000 };
    internal static int Pid(string value) {
        int pid;
        if (!int.TryParse(value,out pid) || pid < 1) throw new ArgumentException("Expected a positive PID.");
        return pid;
    }
    static string BrowserPath(string id) {
        foreach (var hive in new[]{Registry.CurrentUser, Registry.LocalMachine})
            using (var key = hive.OpenSubKey(@"SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths\" + id + ".exe")) {
                var path = key == null ? null : key.GetValue(null) as string;
                if (File.Exists(path)) return path;
            }
        foreach (var dir in new[]{Environment.SpecialFolder.ProgramFilesX86,Environment.SpecialFolder.ProgramFiles,Environment.SpecialFolder.LocalApplicationData}) {
            var path = Path.Combine(Environment.GetFolderPath(dir),id=="msedge"?@"Microsoft\Edge\Application\msedge.exe":@"Google\Chrome\Application\chrome.exe");
            if (File.Exists(path)) return path;
        }
        return null;
    }
    static bool Official(string address) {
        Uri url;
        return Uri.TryCreate(address, UriKind.Absolute, out url) && url.Scheme=="https" && url.Host=="muse.ai" && url.Port==443 && url.UserInfo=="";
    }
    static readonly string[] ComposerNames = {"send a message","send message","message muse","message your muse","type a message","傳送訊息","输入消息","发送消息","輸入訊息"};
    static readonly string[] SendNames = {"send","send message","send a message","傳送","送出","傳送訊息","发送","发送消息"};

    sealed class Chat {
        public ValuePattern Document;
        public string Address;
        public ValuePattern Editor;
        public InvokePattern Send;
        public int Buttons;
        public bool Invalid;
        public AutomationElement Field;
        public int Previews;
        public string Match;
        public readonly List<string> Text = new List<string>();
    }

    static string Inspect(AutomationElement root, Chat chat = null) {
        var stack = new Stack<Tuple<AutomationElement,bool>>();
        stack.Push(Tuple.Create(root,false));
        string state="no_visible_muse_tab";
        for (int count=0;stack.Count>0 && count<12000;count++) {
            var item=stack.Pop(); var e=item.Item1; bool inside=item.Item2;
            var type=e.Current.ControlType;
            if (type==ControlType.Document) {
                object pattern;
                if (inside || !e.TryGetCurrentPattern(ValuePattern.Pattern,out pattern) || !Official(((ValuePattern)pattern).Current.Value)) continue;
                if (chat != null) {
                    if (chat.Document != null) { chat.Invalid = true; break; }
                    chat.Document = (ValuePattern)pattern;
                    chat.Address = chat.Document.Current.Value;
                    if (!Official(chat.Address)) { chat.Invalid = true; break; }
                }
                inside=true;
                if(state=="no_visible_muse_tab") state="unverified_muse_page";
            }
            if (inside) {
                var name=(e.Current.Name??"").Trim().ToLowerInvariant();
                if (type==ControlType.Edit && ComposerNames.Contains(name)) {
                    if (chat == null) return "signed_in";
                    object editor;
                    if (chat.Editor != null || !e.TryGetCurrentPattern(ValuePattern.Pattern, out editor)) {
                        chat.Invalid = true;
                        break;
                    }
                    chat.Editor = (ValuePattern)editor;
                    chat.Field = e;
                }
                // The stack visits the editor first, then prior text in reverse document order.
                if (chat != null && chat.Match != null && chat.Editor != null && type == ControlType.Text)
                    chat.Text.Add(e.Current.Name ?? "");
                if (chat != null && (type == ControlType.Image || (type == ControlType.Button &&
                    new[]{"remove", "移除", "刪除", "删除"}.Any(prefix => name.StartsWith(prefix))))) chat.Previews++;
                if (chat != null && type==ControlType.Button && SendNames.Contains(name) && e.Current.IsEnabled) {
                    chat.Buttons++;
                    object button;
                    if (e.TryGetCurrentPattern(InvokePattern.Pattern, out button)) chat.Send = (InvokePattern)button;
                }
                if ((type==ControlType.Button || type==ControlType.Hyperlink) && new[]{"log in","sign in","登入","登录"}.Contains(name)) state="signed_out";
            }
            if (!inside && (type==ControlType.ToolBar || type==ControlType.MenuBar)) continue;
            for (var child=TreeWalker.ControlViewWalker.GetFirstChild(e);child!=null;child=TreeWalker.ControlViewWalker.GetNextSibling(child))
                stack.Push(Tuple.Create(child,inside));
        }
        if (chat != null && stack.Count > 0) chat.Invalid = true;
        return state;
    }
    [DllImport("user32.dll")] static extern uint GetClipboardSequenceNumber();
    [DllImport("user32.dll")] static extern bool SetForegroundWindow(IntPtr handle);
    [DllImport("user32.dll")] static extern IntPtr GetForegroundWindow();

    static object ClipboardData() {
        var token = GetClipboardSequenceNumber().ToString();
        if (Clipboard.ContainsImage()) {
            using (var image = Clipboard.GetImage()) {
                if (image != null) return new {token, width=image.Width, height=image.Height};
            }
        }
        return new {text=Clipboard.GetText()};
    }

    static bool PasteImage(AutomationElement root, IntPtr window, Chat chat, string token) {
        var previous = GetForegroundWindow();
        if (!Clipboard.ContainsImage() || !SetForegroundWindow(window)) return false;
        try {
            chat.Field.SetFocus();
            System.Threading.Thread.Sleep(200);
            if (GetForegroundWindow()!=window || !chat.Field.Current.HasKeyboardFocus ||
                chat.Document.Current.Value!=chat.Address || chat.Editor.Current.Value!="" ||
                token!=GetClipboardSequenceNumber().ToString()) return false;
            SendKeys.SendWait("^v");
            for (int i=0; i<24; i++) {
                System.Threading.Thread.Sleep(250);
                var current=new Chat();
                Inspect(root,current);
                if (current.Invalid || current.Address!=chat.Address || current.Editor==null ||
                    current.Editor.Current.Value!="") return false;
                if (current.Previews>chat.Previews) return true;
            }
            return false;
        } finally {
            if (GetForegroundWindow()==window) SetForegroundWindow(previous);
        }
    }

    static object ChatAction(string browser, bool read, string imageToken) {
        if (browser != "msedge" && browser != "chrome") return new {state="unavailable"};
        Console.InputEncoding = new System.Text.UTF8Encoding(false);
        string message = Console.In.ReadToEnd();
        if (String.IsNullOrWhiteSpace(message)) return new {state="unavailable"};
        var windows = new List<IntPtr>();
        foreach (var process in Process.GetProcessesByName(browser)) using (process) {
            if (process.MainWindowHandle != IntPtr.Zero) windows.Add(process.MainWindowHandle);
        }
        if (windows.Count != 1) return new {state="unavailable"};
        var root = AutomationElement.FromHandle(windows[0]);
        var chat = new Chat { Match = read ? message : null };
        Inspect(root, chat);
        if (chat.Invalid || chat.Editor == null || chat.Editor.Current.IsReadOnly ||
            chat.Document.Current.Value != chat.Address) return new {state="unavailable"};
        if (read) {
            chat.Text.Reverse();
            var separators = new[] {'\r', '\n'};
            var lines = message.Split(separators, StringSplitOptions.RemoveEmptyEntries);
            var transcript = chat.Text.SelectMany(text => text.Split(separators, StringSplitOptions.RemoveEmptyEntries)).ToList();
            int count = 0, end = 0;
            for (int i = 0; i + lines.Length <= transcript.Count; i++) {
                if (transcript[i] != lines[0] || !transcript.Skip(i).Take(lines.Length).SequenceEqual(lines)) continue;
                count++;
                end = i + lines.Length;
                i = end - 1;
            }
            string reply = count == 0 ? "" : string.Join("\n", transcript.Skip(end));
            return new {page=chat.Address, count, reply};
        }
        if (chat.Editor.Current.Value != "") return new {state="draft"};
        if (imageToken != null && !PasteImage(root, windows[0], chat, imageToken))
            return new {state="image_unconfirmed"};
        chat.Editor.SetValue(message);
        for (int i = 0; i < 12; i++) {
            System.Threading.Thread.Sleep(150);
            var current = new Chat();
            Inspect(root, current);
            if (current.Invalid || current.Address != chat.Address || current.Editor == null ||
                current.Editor.Current.Value != message || chat.Editor.Current.Value != message ||
                chat.Document.Current.Value != chat.Address) return new {state="unconfirmed"};
            if (imageToken != null && current.Previews <= chat.Previews) return new {state="image_unconfirmed"};
            if (current.Buttons != 1 || current.Send == null) continue;
            current.Send.Invoke();
            for (int j = 0; j < 30; j++) {
                System.Threading.Thread.Sleep(100);
                if (chat.Document.Current.Value == chat.Address && chat.Editor.Current.Value == "") return new {state="submitted"};
            }
            break;
        }
        return new {state="unconfirmed"};
    }
    static object Browser(string action,string pref) {
        var ids = new[]{pref,"msedge","chrome"}.Where(id=>id=="msedge"||id=="chrome").Distinct().Where(id=>BrowserPath(id)!=null).ToList();
        if (ids.Count==0) return new {state="browser_unavailable",browser=""};
        if (action=="open") {
            Process.Start(new ProcessStartInfo(BrowserPath(ids[0]),"https://muse.ai/") {UseShellExecute=false});
            return new {browser=ids[0]};
        }
        string state="no_visible_muse_tab",browser=ids[0];
        foreach (var id in ids) foreach (var p in Process.GetProcessesByName(id)) using(p) {
            if (p.MainWindowHandle==IntPtr.Zero) continue;
            try {
                var found=Inspect(AutomationElement.FromHandle(p.MainWindowHandle));
                if(found=="signed_in") return new {state=found,browser=id};
                if(state=="no_visible_muse_tab" && found!=state) {state=found;browser=id;}
            } catch(ElementNotAvailableException) {}
        }
        return new {state,browser};
    }
    [STAThread] static int Main(string[] a) {
        try {
            Desktop.SetDpiAware();
            object result;
            if (a.SequenceEqual(new[]{"--version"})) {Console.WriteLine("muse-ai 0.4.0");return 0;}
            if (a.SequenceEqual(new[]{"doctor"})) result=new {ui_automation=true,interactive_desktop=Environment.UserInteractive,requires_muse_app_for_desktop_commands=false};
            else if (a.Length==3 && a[0]=="browser" && a[1]=="clipboard") result=ClipboardData();
            else if (a.Length==3 && a[0]=="browser" && (a[1]=="send" || a[1]=="read")) result=ChatAction(a[2], a[1]=="read", null);
            else if (a.Length==4 && a[0]=="browser" && a[1]=="send-image") result=ChatAction(a[2], false, a[3]);
            else if (a.Length==3 && a[0]=="browser" && (a[1]=="probe" || a[1]=="open")) result=Browser(a[1],a[2]);
            else if (a.SequenceEqual(new[]{"app","list"})) result=Desktop.Apps();
            else if (a.SequenceEqual(new[]{"window","list"})) result=Desktop.Windows();
            else if (a.Length==4 && a[0]=="window" && a[1]=="list" && a[2]=="--pid") result=Desktop.Windows(Pid(a[3]));
            else if (a.Length==4 && a[0]=="window" && a[1]=="capture") result=Desktop.Capture(long.Parse(a[2]),a[3]);
            else if (a.Length>=3 && a[0]=="ui" && ((a[1]=="tree" && a.Length==3)||(a[1]=="press" && a.Length==5)||(a[1]=="set" && a.Length==6))) result=Desktop.UI(a);
            else throw new ArgumentException("Unsupported Windows command. Run muse-ai --help.");
            Console.OutputEncoding=new System.Text.UTF8Encoding(false);
            Console.WriteLine(Json.Serialize(result));
            return 0;
        } catch(Exception ex) {Console.Error.WriteLine("muse-ai: "+ex.Message);return 1;}
    }
}
