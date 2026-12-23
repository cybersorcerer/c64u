# Types into the video window with SendInput and reads the result from the C64's
# memory. Started by start.ps1. ASCII only: PowerShell 5.1 reads this as ANSI.
param([string]$Device, [Parameter(ValueFromRemainingArguments)][string[]]$Tests)
$ErrorActionPreference = 'Stop'
$d = $PSScriptRoot
Add-Type -AssemblyName System.Net.Http
Add-Type -TypeDefinition @'
using System; using System.Text; using System.Runtime.InteropServices;
public static class W {
  [StructLayout(LayoutKind.Explicit, Size=40)] struct INPUT {
    [FieldOffset(0)] public uint type; [FieldOffset(10)] public ushort scan; [FieldOffset(12)] public uint flags; }
  [DllImport("user32.dll")] static extern uint SendInput(uint n, INPUT[] i, int size);
  [DllImport("user32.dll")] public static extern void mouse_event(uint f, int x, int y, uint d, IntPtr e);
  [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
  [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
  [DllImport("user32.dll")] static extern uint GetWindowThreadProcessId(IntPtr h, out uint pid);
  [DllImport("user32.dll")] static extern bool AttachThreadInput(uint a, uint b, bool on);
  [DllImport("kernel32.dll")] static extern uint GetCurrentThreadId();
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] static extern int GetWindowText(IntPtr h, StringBuilder s, int n);
  [DllImport("user32.dll")] public static extern int GetKeyboardLayoutList(int n, IntPtr[] l);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern IntPtr LoadKeyboardLayout(string id, uint f);
  [DllImport("user32.dll")] public static extern bool UnloadKeyboardLayout(IntPtr h);
  [DllImport("user32.dll")] public static extern bool PostMessage(IntPtr h, uint m, IntPtr w, IntPtr l);
  public static string Title(IntPtr h) { var s = new StringBuilder(300); GetWindowText(h, s, 300); return s.ToString(); }
  public static void Key(int sc, bool ext, bool up) {
    var i = new INPUT[1]; i[0].type = 1; i[0].scan = (ushort)sc; i[0].flags = 8u | (ext ? 1u : 0u) | (up ? 2u : 0u);
    SendInput(1, i, 40); }
  public static void Focus(IntPtr h) {
    uint pid, me = GetCurrentThreadId(), fg = GetWindowThreadProcessId(GetForegroundWindow(), out pid);
    AttachThreadInput(me, fg, true); SetForegroundWindow(h); AttachThreadInput(me, fg, false); }
}
'@
$http = New-Object System.Net.Http.HttpClient; $http.Timeout = [TimeSpan]::FromSeconds(5)
$fails = 0
function Log($s) { Add-Content "$d\log.txt" $s -Encoding UTF8 }
function Check($name, $got, $want) {
  if ("$got" -ceq "$want") { Log "PASS ${name}: $got" } else { $script:fails++; Log "FAIL ${name}: $got (want $want)" } }

# --- the C64 ---
function Bytes($a, $n) { ,$http.GetByteArrayAsync("http://$Device/v1/machine:readmem?address=$a&length=$n").Result }
function Peek($a) { [int](Bytes $a 1)[0] }
function Poke($a, $hex) { $http.PutAsync("http://$Device/v1/machine:writemem?address=$a&data=$hex", $null).Result | Out-Null }
# The KERNAL's keyboard scan clears $CB and $DC00 for a moment: take the value seen most.
function Steady($a) { '{0:X2}' -f [int](1..7 | % { Peek $a } | group | sort Count | select -Last 1).Name }
function Pos { "$(Peek '00D6'),$(Peek '00D3')" }
function Text($a, $n) { -join ((Bytes $a $n) | % { $c = $_ -band 0x7F; if ($c -eq 0) {'@'} elseif ($c -lt 27) {[char](64 + $c)} elseif ($c -lt 64) {[char]$c} else {'~'} }) }

# --- the window ---
# Scan codes, named after the German labels; $ext has the E0 keys.
$sc = @{ Esc=1; Sz=12; BS=14; Plus=27; Enter=28; LCtrl=29; OUml=39; Quote=40; LShift=42; Dot=52; LAlt=56; RAlt=56
  Home=71; Up=72; PgUp=73; Left=75; Right=77; Down=80 }
$i = 2; foreach ($c in '1234567890'.ToCharArray()) { $sc["$c"] = $i++ }
$i = 16; foreach ($c in 'QWERTZUIOP'.ToCharArray()) { $sc["$c"] = $i++ }
$i = 30; foreach ($c in 'ASDFGHJKL'.ToCharArray()) { $sc["$c"] = $i++ }
$i = 44; foreach ($c in 'YXCVBNM'.ToCharArray()) { $sc["$c"] = $i++ }
1..8 | % { $sc["F$_"] = 58 + $_ }
$ext = 'RAlt', 'Home', 'Up', 'PgUp', 'Left', 'Right', 'Down'
function Guard { if ([W]::GetForegroundWindow() -ne $h) { throw 'the video window lost the focus' } }
function Dn($k) { Guard; [W]::Key($sc[$k], ($ext -contains $k), $false) }
function Up($k) { [W]::Key($sc[$k], ($ext -contains $k), $true) }
function Press([string[]]$ks) { foreach ($k in $ks) { Dn $k; sleep -m 25 } }
function Release([string[]]$ks) { for ($i = $ks.Count - 1; $i -ge 0; $i--) { Up $ks[$i]; sleep -m 15 } }
function Tap([string[]]$ks) { Press $ks; sleep -m 60; Release $ks; sleep -m 90 }
function Keystrokes([string]$s) { foreach ($c in $s.ToCharArray()) { Tap "$c" } }
function Hold([string[]]$ks, [string[]]$addr) { Press $ks; sleep -m 200; $v = ($addr | % { Steady $_ }) -join ' '; Release $ks; sleep -m 150; $v }
function Mod($k) { Tap LCtrl, LShift, $k; sleep -m 250 }
# Quote mode would type the clear key instead of obeying it.
function Clr { Poke '00D4' '00'; Poke '00D8' '00'; Tap LShift, Home; sleep -m 200 }
function Title { [W]::Title($h) }
function Loaded { $n = [W]::GetKeyboardLayoutList(0, $null); $l = New-Object IntPtr[] $n; [W]::GetKeyboardLayoutList($n, $l) | Out-Null; $l }
function Layout($id) { $script:hkl = [W]::LoadKeyboardLayout($id, 0x80); [W]::PostMessage($h, 0x50, [IntPtr]::Zero, $hkl) | Out-Null; sleep -m 500 }

# --- the tests ---
function rate {
  foreach ($t in @('00000407', 'German Shift+2', @('LShift', '2')), @('00000409', 'US Shift+quote', @('LShift', 'Quote')), @('0000040C', 'French 3', @('3'))) {
    Layout $t[0]; Clr
    for ($i = 0; $i -lt 30; $i++) { Tap $t[2]; sleep -m 50 }
    sleep -m 300; Check "$($t[1]), 30 times" (Text '0400' 30) ('"' * 30) }
  Layout '00000407' }
function keys {
  Keystrokes AB; Tap LShift, '2'; Tap RAlt, Q; Tap LShift, Dot; Tap LShift, Plus; Keystrokes YZ; sleep -m 300
  Check 'typed ab"@:*yz' (Text '0400' 9) 'AB"@:*YZ '
  Clr; Check 'Shift+Home clears' (Pos) '0,0'
  Tap Down; Tap Down; Tap Right; Tap Right; Tap Right; sleep -m 200; Check 'cursor down, right' (Pos) '2,3'
  Tap Up; Tap Left; sleep -m 200; Check 'cursor up, left' (Pos) '1,2'
  Tap Home; sleep -m 200; Check 'Home' (Pos) '0,0'
  Clr; Keystrokes AB; Tap BS; Tap OUml; Keystrokes C; sleep -m 200; Check 'Backspace, umlaut ignored' (Text '0400' 5) 'AC   '
  Clr; Tap LShift, Sz; Keystrokes 1; Tap Plus; Keystrokes 2; Tap Enter; sleep -m 400; Check 'Return: ?1+2' (Text '0428' 3) ' 3 '
  # A running program keeps the function keys from doing anything at the prompt.
  Clr; Keystrokes 10GOTO10; Tap Enter; sleep -m 300; Keystrokes RUN; Tap Enter; sleep -m 400
  $want = '04 00', '04 01', '05 00', '05 01', '06 00', '06 01', '03 00', '03 01'
  1..8 | % { Check "F$_ (matrix, shift)" (Hold "F$_" '00CB', '028D') $want[$_ - 1] }
  Check 'left Alt = C=' (Hold LAlt '028D') '02'; Check 'Ctrl' (Hold LCtrl '028D') '04'
  Poke '00C6' '00'
  Check 'Esc (matrix)' (Hold Esc '00CB') '3F'; sleep -m 400
  Check 'Esc = RUN/STOP breaks a program' ((Text '0400' 400) -match 'BREAK IN 10') 'True'
  Dn Esc; sleep -m 150; Tap PgUp; Up Esc; sleep -m 600; $t = Text '0400' 400
  Check 'Esc+Page Up: break gone, READY there' "$($t -match 'BREAK') $($t -match 'READY')" 'False True' }
$lines = [ordered]@{ Up=1; Down=2; Left=4; Right=8; LCtrl=16 }
function modes {
  Mod K; Check 'Mod+K' ((Title) -match 'Keys: position') 'True'
  Check 'position mode: A stays pressed' (Hold A '00CB', '00CB', '00CB') '0A 0A 0A'
  Check 'and is released' (Steady '00CB') '40'
  Clr; Keystrokes YZ; sleep -m 200; Check 'position mode: Y and Z follow the place' (Text '0400' 3) 'ZY '
  Clr; Mod K; Check 'Mod+K again' ((Title) -match 'Keys: character') 'True'
  Mod J
  foreach ($k in $lines.Keys) { Check "keyboard joystick, port 2, $k" (Hold $k 'DC00') ('{0:X2}' -f (0x7F - $lines[$k])) }
  Check 'up, right and fire' (Hold Up, Right, LCtrl 'DC00') '66'
  Mod P
  foreach ($k in $lines.Keys) { Check "keyboard joystick, port 1, $k" (Hold $k 'DC01') ('{0:X2}' -f (0xFF - $lines[$k])) }
  Mod P; Mod J; Check 'Mod+J again' ((Title) -match 'keys off') 'True' }
function menu {
  Keystrokes HI; Mod R; sleep -m 1300; Check 'one Mod+R does not reset' (Text '0400' 2) 'HI'
  Mod U; sleep -m 700; Keystrokes S; Mod U; sleep -m 700; Keystrokes A; sleep -m 300
  Check 'the menu takes the keys while it is open' (Text '0400' 4) 'HIA '
  Tap LCtrl, LShift, R; Tap LCtrl, LShift, R; sleep -m 3500; $t = Text '0400' 240
  Check 'two Mod+R reset' "$($t -match 'HIA') $($t -match 'BYTES FREE')" 'False True' }
function Motion($x, $y) { for ($i = 0; $i -lt 5; $i++) { [W]::mouse_event(1, $x, $y, 0, [IntPtr]::Zero); sleep -m 30 }; sleep -m 300; Steady 'D419'; Steady 'D41A' }
function Click($down, $up) { Guard; [W]::mouse_event($down, 0, 0, 0, [IntPtr]::Zero); sleep -m 200; $v = Steady 'DC01'; [W]::mouse_event($up, 0, 0, 0, [IntPtr]::Zero); sleep -m 200; $v }
function mouse {
  Mod L; Check 'Mod+L' ((Title) -match 'Mouse: captured') 'True'
  $a = Motion 2 2; $b = Motion 4 0; $c = Motion 0 4   # the first motion only sets the start
  Check 'mouse right moves x only' "$($a[0] -ne $b[0]) $($a[1] -eq $b[1])" 'True True'
  Check 'mouse down moves y only' "$($b[0] -eq $c[0]) $($b[1] -ne $c[1])" 'True True'
  Check 'left button = fire' (Click 2 4) 'EF'; Check 'right button = up' (Click 8 16) 'FE'
  Mod L; Check 'Mod+L again' ((Title) -match 'Mouse: free') 'True' }

$cli = $null; $window = $null; $h = [IntPtr]::Zero; $before = @(Loaded)
try {
  $cli = Start-Process "$d\c64u.exe" -ArgumentList "--host $Device --no-color streams listen video" -NoNewWindow -PassThru -RedirectStandardOutput "$d\out.txt" -RedirectStandardError "$d\err.txt"
  for ($i = 0; $i -lt 40 -and -not $window; $i++) { sleep -m 250; $window = Get-Process c64u-video -ErrorAction SilentlyContinue | ? { $_.MainWindowHandle -ne 0 } | select -First 1 }
  if (-not $window) { throw "no video window: $(Get-Content "$d\err.txt" -Raw)" }
  $h = $window.MainWindowHandle; sleep -m 700; [W]::Focus($h); sleep -m 300
  Guard; Layout '00000407'
  Clr; Keystrokes A; sleep -m 200; if ((Text '0400' 1) -ne 'A') { throw 'a typed A does not arrive: is the C64 at the BASIC prompt?' }
  foreach ($t in $Tests) { Clr; & $t }
  Clr
} catch { $fails++; Log "FAIL $_" } finally {
  $sc.Keys | % { Up $_ }
  if ($window -and -not $window.HasExited) { $window.CloseMainWindow() | Out-Null; if (-not $window.WaitForExit(5000)) { $window.Kill(); $fails++; Log 'FAIL the window did not close' } }
  if ($cli -and -not $cli.WaitForExit(5000)) { $cli.Kill(); $fails++; Log 'FAIL c64u did not end with its window' }
  Loaded | ? { $before -notcontains $_ } | % { [W]::UnloadKeyboardLayout($_) | Out-Null }
  Log "$fails failed"; Set-Content "$d\done.txt" $fails
}
