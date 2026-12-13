using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Drawing;
using System.Drawing.Imaging;
using System.IO;
using System.Linq;
using System.Runtime.InteropServices;
using System.Security.Cryptography;
using System.Text;
using System.Windows.Automation;

internal static class Desktop {
    private delegate bool Visitor(IntPtr handle, IntPtr param);
    [DllImport("user32.dll")] private static extern bool EnumWindows(Visitor visitor, IntPtr param);
    [DllImport("user32.dll")] private static extern bool IsWindowVisible(IntPtr handle);
    [DllImport("user32.dll")] private static extern uint GetWindowThreadProcessId(IntPtr handle, out int pid);
    [DllImport("user32.dll", CharSet=CharSet.Unicode)] private static extern int GetWindowText(IntPtr handle, StringBuilder title, int length);
    [StructLayout(LayoutKind.Sequential)] private struct Rect { public int left, top, right, bottom; }
    [DllImport("user32.dll")] private static extern bool GetWindowRect(IntPtr handle, out Rect rect);
    [DllImport("user32.dll")] private static extern bool PrintWindow(IntPtr handle, IntPtr dc, uint flags);
    [DllImport("user32.dll", EntryPoint="SetProcessDPIAware")] internal static extern bool SetDpiAware();

    internal sealed class Window {
        public long id { get; set; }
        public int pid { get; set; }
        public string title { get; set; }
    }
    internal static List<Window> Windows(int? target=null) {
        var rows=new List<Window>();
        if (!EnumWindows(delegate(IntPtr h,IntPtr unused) {
            int pid; GetWindowThreadProcessId(h,out pid);
            if (!IsWindowVisible(h) || (target.HasValue && pid!=target.Value)) return true;
            var text=new StringBuilder(1024); if(GetWindowText(h,text,text.Capacity)>0)
                rows.Add(new Window{id=h.ToInt64(),pid=pid,title=text.ToString()});
            return true;
        }, IntPtr.Zero)) throw new InvalidOperationException("Window enumeration failed.");
        return rows;
    }
    internal static object Apps() {
        return Windows().GroupBy(w=>w.pid).Select(g=>{
            string name; try { using(var p=Process.GetProcessById(g.Key)) name=p.ProcessName; }
            catch(ArgumentException) { name=""; }
            return new {pid=g.Key,name=name};
        }).ToList();
    }
    internal static object Capture(long id,string path) {
        if(!Windows().Any(w=>w.id==id)) throw new ArgumentException("Window unavailable.");
        var handle=new IntPtr(id);
        Rect r; if(!GetWindowRect(handle,out r) || r.right<=r.left || r.bottom<=r.top) throw new InvalidOperationException("Window has no drawable bounds.");
        using(var bmp=new Bitmap(r.right-r.left,r.bottom-r.top)) {
            using(var g=Graphics.FromImage(bmp)) {
                var dc=g.GetHdc();
                try { if(!PrintWindow(handle,dc,2)) throw new InvalidOperationException("The app declined window capture."); }
                finally {g.ReleaseHdc(dc);}
            }
            using(var encoded=new MemoryStream()) {
                bmp.Save(encoded,ImageFormat.Png); encoded.Position=0;
                using(var file=new FileStream(path,FileMode.CreateNew,FileAccess.Write)) encoded.CopyTo(file);
            }
        }
        return new {id=id,path=path};
    }
    internal static object UI(string[] a) {
        int pid=Program.Pid(a[2]);
        var w=Windows(pid).FirstOrDefault();
        if(w==null) throw new ArgumentException("No visible window for this PID.");
        var nodes=new List<object>(); var elements=new Dictionary<string,AutomationElement>(); bool limited=false;
        Action<AutomationElement,string,int> visit=null;
        visit=(e,path,depth)=>{
            if(depth>=20 || nodes.Count>=500) {limited=true;return;}
            var c=e.Current;
            object pattern;
            string value=null;
            if(!c.IsPassword && e.TryGetCurrentPattern(ValuePattern.Pattern,out pattern)) {
                var text=((ValuePattern)pattern).Current.Value ?? ""; value=text.Substring(0,Math.Min(1024,text.Length));
            }
            nodes.Add(new {path=path,role=c.ControlType.ProgrammaticName,title=c.IsPassword?"":c.Name,
                identifier=c.AutomationId,can_press=e.TryGetCurrentPattern(InvokePattern.Pattern,out pattern),value=value});
            elements.Add(path,e);
            var walker=TreeWalker.ControlViewWalker;
            var child=walker.GetFirstChild(e); int i=0;
            while(child!=null) {
                if(nodes.Count>=500) {limited=true;break;}
                visit(child,path+"."+i++,depth+1); child=walker.GetNextSibling(child);
            }
        };
        visit(AutomationElement.FromHandle(new IntPtr(w.id)),"0",0);
        long start; using(var process=Process.GetProcessById(pid)) start=process.StartTime.ToUniversalTime().Ticks;
        string hash;
        using(var sha=SHA256.Create()) hash=BitConverter.ToString(sha.ComputeHash(Encoding.UTF8.GetBytes(Program.Json.Serialize(new {w.id,pid,start,nodes,limited})))).Replace("-","").ToLowerInvariant();
        if(a[1]=="tree") return new {pid=pid,window_id=w.id,snapshot=hash,nodes=nodes,limit_reached=limited};
        AutomationElement target;
        if(hash!=a[3] || !elements.TryGetValue(a[4],out target)) throw new ArgumentException("Window or element tree changed. Read ui tree again.");
        object action;
        if(a[1]=="press" && target.TryGetCurrentPattern(InvokePattern.Pattern,out action)) ((InvokePattern)action).Invoke();
        else if(a[1]=="set" && !target.Current.IsPassword && target.TryGetCurrentPattern(ValuePattern.Pattern,out action) && !((ValuePattern)action).Current.IsReadOnly)
            ((ValuePattern)action).SetValue(a[5]);
        else throw new ArgumentException("Unsupported action for this element.");
        return new {status="accepted_by_ui_automation",pid=pid,path=a[4]};
    }
}
