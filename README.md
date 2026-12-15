# QEMU Manager

QEMU Manager is a lightweight, standalone QEMU virtualization management application for Microsoft Windows. It is written in Go and uses a native Win32 GUI via `github.com/tailscale/walk` — no web UI, no cross-platform layer.

## Requirements

- Windows 10 / Windows 11
- Go 1.24 or later
- QEMU Windows executables in `qemu/bin` (discovery is reported on the Dashboard)

## Build

```powershell
.\build\build.ps1
```

This runs `go build -o build/bin/qemu-manager.exe .` and copies the Common Controls 6 manifest next to the executable.

## Run

```powershell
.\build\bin\qemu-manager.exe
```

Application data lives in `data/qemu-manager.mgdb` and structured logs in `logs/`. See `AGENTS.md` for architecture and development rules.
