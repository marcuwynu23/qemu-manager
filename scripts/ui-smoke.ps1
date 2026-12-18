# UI smoke check for QEMU Manager (Windows only).
# Launches the built exe, verifies the main window controls, opens the
# Add VM dialog, verifies its options, cancels, and exits nonzero on
# any failure. Run via: make ui-check

$ErrorActionPreference = "Stop"

$exe = Join-Path $PSScriptRoot "..\build\bin\qemu-manager.exe"
if (-not (Test-Path -LiteralPath $exe)) {
    throw "exe not found at $exe - run 'make build' first"
}

$code = @"
using System;
using System.Runtime.InteropServices;
using System.Text;

public static class UISmoke
{
    [DllImport("user32.dll", CharSet = CharSet.Unicode)]
    static extern IntPtr FindWindow(string cls, string title);

    [DllImport("user32.dll", CharSet = CharSet.Unicode)]
    static extern bool EnumChildWindows(IntPtr hwnd, EnumProc cb, IntPtr lParam);

    [DllImport("user32.dll", CharSet = CharSet.Unicode)]
    static extern int GetWindowText(IntPtr hwnd, StringBuilder sb, int max);

    [DllImport("user32.dll", CharSet = CharSet.Unicode)]
    static extern int GetClassName(IntPtr hwnd, StringBuilder sb, int max);

    [DllImport("user32.dll")]
    static extern bool IsWindowVisible(IntPtr hwnd);

    [DllImport("user32.dll")]
    static extern bool PostMessage(IntPtr hwnd, uint msg, IntPtr wParam, IntPtr lParam);

    delegate bool EnumProc(IntPtr hwnd, IntPtr lParam);

    static string Text(IntPtr hwnd)
    {
        var sb = new StringBuilder(512);
        GetWindowText(hwnd, sb, sb.Capacity);
        return sb.ToString();
    }

    static string Cls(IntPtr hwnd)
    {
        var sb = new StringBuilder(256);
        GetClassName(hwnd, sb, sb.Capacity);
        return sb.ToString();
    }

    public static IntPtr FindMain(string title) { return FindWindow(null, title); }

    public static IntPtr FindButton(IntPtr root, string text)
    {
        IntPtr found = IntPtr.Zero;
        EnumChildWindows(root, (hwnd, lp) =>
        {
            if (found == IntPtr.Zero
                && string.Equals(Cls(hwnd), "BUTTON", StringComparison.OrdinalIgnoreCase)
                && Text(hwnd) == text)
                found = hwnd;
            return true;
        }, IntPtr.Zero);
        return found;
    }

    public static string VisibleTexts(IntPtr root)
    {
        var sb = new StringBuilder();
        EnumChildWindows(root, (hwnd, lp) =>
        {
            if (IsWindowVisible(hwnd))
            {
                var t = Text(hwnd);
                if (t.Length > 0) { sb.Append(t); sb.Append(" | "); }
            }
            return true;
        }, IntPtr.Zero);
        return sb.ToString();
    }

    public static bool HasVisibleClass(IntPtr root, string cls)
    {
        bool found = false;
        EnumChildWindows(root, (hwnd, lp) =>
        {
            if (IsWindowVisible(hwnd) && Cls(hwnd) == cls) found = true;
            return true;
        }, IntPtr.Zero);
        return found;
    }

    public static bool Click(IntPtr hwnd)
    {
        return hwnd != IntPtr.Zero && PostMessage(hwnd, 0x00F5, IntPtr.Zero, IntPtr.Zero);
    }
}
"@
Add-Type -TypeDefinition $code

function Wait-Until([scriptblock]$cond, [int]$seconds = 8) {
    $deadline = (Get-Date).AddSeconds($seconds)
    while ((Get-Date) -lt $deadline) {
        if (& $cond) { return $true }
        Start-Sleep -Milliseconds 200
    }
    return $false
}

$p = Start-Process -FilePath $exe -PassThru
try {
    $ok = Wait-Until { [UISmoke]::FindMain("QEMU Manager") -ne [IntPtr]::Zero } 10
    if (-not $ok) { throw "main window did not appear" }
    $main = [UISmoke]::FindMain("QEMU Manager")

    foreach ($text in @("Add VM", "Edit VM", "Delete VM", "Start VM", "Stop VM", "Preview CMD")) {
        if ([UISmoke]::FindButton($main, $text) -eq [IntPtr]::Zero) {
            throw "main window button '$text' not found"
        }
    }
    Write-Output "main window buttons OK"
    if (-not [UISmoke]::HasVisibleClass($main, "SysTabControl32")) {
        throw "tab control not visible"
    }

    [void][UISmoke]::Click([UISmoke]::FindButton($main, "Add VM"))
    $ok = Wait-Until { [UISmoke]::FindMain("Add Virtual Machine") -ne [IntPtr]::Zero } 8
    if (-not $ok) { throw "Add VM dialog did not open" }
    $dlg = [UISmoke]::FindMain("Add Virtual Machine")
    $texts = [UISmoke]::VisibleTexts($dlg)
    foreach ($needle in @("Attach boot ISO", "Attach seed ISO", "Create persistent qcow2", "Storage size")) {
        if ($texts -notmatch [regex]::Escape($needle)) {
            throw "dialog missing '$needle'"
        }
    }
    Write-Output "add dialog options OK"

    [void][UISmoke]::Click([UISmoke]::FindButton($dlg, "Cancel"))
    $ok = Wait-Until { [UISmoke]::FindMain("Add Virtual Machine") -eq [IntPtr]::Zero } 5
    if (-not $ok) { throw "dialog did not close on Cancel" }
    Write-Output "dialog cancel OK"

    Write-Output "UI_SMOKE_PASSED"
} finally {
    if (-not $p.HasExited) { Stop-Process -Id $p.Id -Force }
}

