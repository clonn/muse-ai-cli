using System;
using System.Collections.Generic;
using System.Diagnostics;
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
    static string Inspect(AutomationElement root) {
        var stack = new Stack<Tuple<AutomationElement,bool>>();
        stack.Push(Tuple.Create(root,false));
        string state="no_visible_muse_tab";
        for (int count=0;stack.Count>0 && count<12000;count++) {
            var item=stack.Pop(); var e=item.Item1; bool inside=item.Item2;
            var type=e.Current.ControlType;
            if (type==ControlType.Document) {
                object pattern;
                if (inside || !e.TryGetCurrentPattern(ValuePattern.Pattern,out pattern) || !Official(((ValuePattern)pattern).Current.Value)) continue;
                inside=true;
                if(state=="no_visible_muse_tab") state="unverified_muse_page";
            }
            if (inside) {
                var name=(e.Current.Name??"").Trim().ToLowerInvariant();
                if (type==ControlType.Edit && new[]{"send a message","send message","message muse","message your muse","type a message","傳送訊息","输入消息","发送消息","輸入訊息"}.Contains(name)) return "signed_in";
                if ((type==ControlType.Button || type==ControlType.Hyperlink) && new[]{"log in","sign in","登入","登录"}.Contains(name)) state="signed_out";
            }
            if (!inside && (type==ControlType.ToolBar || type==ControlType.MenuBar)) continue;
            for (var child=TreeWalker.ControlViewWalker.GetFirstChild(e);child!=null;child=TreeWalker.ControlViewWalker.GetNextSibling(child))
                stack.Push(Tuple.Create(child,inside));
        }
        return state;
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
            if (a.SequenceEqual(new[]{"--version"})) {Console.WriteLine("muse-ai 0.3.1");return 0;}
            if (a.SequenceEqual(new[]{"doctor"})) result=new {ui_automation=true,interactive_desktop=Environment.UserInteractive,requires_muse_app_for_desktop_commands=false};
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
