<div align="center">

# QEMU Manager

![GitHub release](https://img.shields.io/github/v/release/marcuwynu23/qemu-manager)
![Go version](https://img.shields.io/github/go-mod/go-version/marcuwynu23/qemu-manager)
![Downloads](https://img.shields.io/github/downloads/marcuwynu23/qemu-manager/total)

<strong>Windows desktop QEMU manager for people who would rather click than memorize command lines.</strong>
Create, configure, and boot virtual machines from a native Win32 GUI — ISO installs, direct qcow2 boots, auto-created disks, auto-detected UEFI firmware, port forwards, and a full command preview before anything runs.

</div>

## Table of Contents

- [What Is QEMU Manager?](#what-is-qemu-manager)
- [Use Cases](#use-cases)
- [Benefits for Developers](#benefits-for-developers)
- [Advantages Over Other Tools](#advantages-over-other-tools)
- [Installation](#installation)
- [Quick Start](#quick-start)
- [VM Settings Reference](#vm-settings-reference)
- [Configuration](#configuration)
- [Example Command](#example-command)
- [Development](#development)
- [Architecture](#architecture)

## What Is QEMU Manager?

**QEMU Manager** is a lightweight, standalone Windows desktop application for managing [QEMU](https://www.qemu.org/) virtual machines. It is written in Go and uses the native Win32 GUI via [`github.com/tailscale/walk`](https://github.com/tailscale/walk) — no web UI, no browser, no cross-platform layer, and no separate database server. VM metadata lives in a single embedded [MingleDB](https://github.com/mingledb/gomingleDB) file; disk images and ISOs stay as plain files on disk.

QEMU Manager drives the real QEMU Windows executables (`qemu-system-x86_64.exe`, `qemu-img.exe`) directly. It is a management layer around QEMU — deliberately **not** a replacement for QEMU and **not** a Proxmox VE distribution.

### What It Does

- **Creates VMs** — Add/edit VMs from a native dialog with stretching layouts, file pickers, and inline validation
- **Boots ISOs or disks directly** — Attach a boot ISO, boot a qcow2 straight from disk, or both
- **Auto-creates disks** — Set a storage size and the qcow2 is built with `qemu-img` on first start if missing
- **Detects UEFI firmware** — Finds edk2/OVMF CODE+ VARS in the QEMU `share` folder and attaches them as pflash drives
- **Configures networking** — NIC model plus `hostfwd` port forwards, e.g. `tcp:127.0.0.1:6443-:6443`
- **Previews the exact command** — The generated QEMU command line is shown before you run it, and captured to `logs/qemu-<id>.log` afterwards
- **Resolves QEMU everywhere** — Settings UI, environment variables, `PATH`, or bundled `qemu\` folders
- **Runs natively** — Real Win32 windows, menu bar, and alert dialogs; nothing leaves the machine

### What It Does NOT Do

- **Does not replace QEMU** — It orchestrates the official Windows QEMU binaries, including their `share\`, firmware, and DLL layout
- **Does not require a hypervisor OS** — No Proxmox, no Linux install, no dedicated server; Windows 10/11 is the host
- **No web UI or cross-platform builds** — Windows-only by design; the GUI is native Win32 controls in a single Go executable

### Why Use It?

| Problem | How QEMU Manager Solves It |
| ------- | -------------------------- |
| Hand-writing long `qemu-system` command lines | Dialog fields generate the structured arguments, with a full command preview |
| Forgetting `qemu-img create` before first boot | Storage size field auto-creates the qcow2 on start |
| Hunting for OVMF/edk2 firmware files | Firmware is auto-detected in the QEMU `share` folder and attached as pflash |
| Port forwards buried in shell history | NIC model + per-line `hostfwd` fields in the VM dialog |
| QEMU exits instantly and the error is lost | Per-VM stderr is captured to `logs/qemu-<id>.log`; exits are logged |
| "Where is QEMU on this machine?" | Layered discovery: Settings → env vars → `PATH` → bundled folders |

### The Philosophy

1. **Easy to run, hard to break.** Sensible defaults (q35, UEFI auto-detect, auto-created disks) mean a bootable VM is a few fields away.
2. **Structured, never shell strings.** Every QEMU invocation is built from validated argument vectors — no shell concatenation anywhere.
3. **Native and self-contained.** One Go binary, one `.mgdb` file, one `logs` folder. Copy the folder, it runs.

## Use Cases

| Scenario | How QEMU Manager Helps |
| -------- | ---------------------- |
| **Talos / Kubernetes node** | q35 + UEFI + virtio disk + `hostfwd` for API/etcd ports, straight from the dialog |
| **Ubuntu/Windows ISO install** | Attach ISO, set disk size, boot — disk image created for you on first start |
| **Direct qcow2 boot** | Uncheck ISO, point at an existing qcow2, start |
| **Dev/test VMs** | Clone-style repeatable configs via extra arguments and port forwards |
| **Port-forwarded services** | Expose guest ports to localhost without editing command lines |

## Benefits for Developers

- **Zero server setup** — Embedded MingleDB file; no database service to install or secure
- **Validates before it runs** — Paths, resources, drives, NICs, and forwards are checked before QEMU starts
- **Firmware handled** — edk2 CODE is used read-only from `share`; a writable VARS copy is provisioned per-VM under the storage root
- **Observable failures** — Per-VM QEMU logs plus structured app logs; exit errors are reported, not swallowed
- **Portable** — Keep `qemu\` next to the exe or point Settings/env at any QEMU install
- **One-command builds** — `make` for build/run/test/check/clean (see [Development](#development))

## Advantages Over Other Tools

| Aspect | QEMU Manager | Manual QEMU CLI | Proxmox VE | Web UI managers |
| ------ | ------------ | --------------- | ---------- | --------------- |
| Windows desktop install | Single exe | N/A | Server OS required | Server required |
| Native GUI | Yes | No | Browser | Browser |
| ISO + disk boot | Yes | Manual flags | Yes | Yes |
| Disk auto-create (`qemu-img`) | Yes | Manual | Yes | Sometimes |
| UEFI firmware auto-detect | Yes | Manual | Yes | Sometimes |
| Port forwards in UI | Yes | Manual flags | Yes | Sometimes |
| Command preview | Yes | N/A | No | No |
| External database/server | No | No | Yes | Yes |

## Installation

### Prerequisites

- Windows 10 / 11
- [Go](https://go.dev/dl/) 1.24 or later (only needed to build)
- QEMU for Windows binaries (`qemu-system-x86_64.exe`, `qemu-img.exe`, …) — found automatically via Settings, environment variables, or `PATH` (see [Configuration](#configuration))

### Build from Repository

```powershell
git clone https://github.com/marcuwynu23/qemu-manager.git
cd qemu-manager
make            # show all commands
make build      # builds build\bin\qemu-manager.exe + copies the manifest
```

Without make:

```powershell
go build -o build/bin/qemu-manager.exe .
Copy-Item build\windows\qemu-manager.manifest build\bin\qemu-manager.exe.manifest
```

### Verify

```powershell
.\build\bin\qemu-manager.exe
```

Open **Settings** and confirm the resolved QEMU executable is shown, then use **Preview command** on a VM to see the exact invocation.

## Quick Start

```powershell
make run        # build and launch
```

1. **Settings tab** — Confirm/override the QEMU executable or directory and the storage root path; click **Save**.
2. **Virtual Machines tab → Add VM** — Name the VM, optionally attach a boot ISO, set memory/CPUs/storage size.
3. **Start VM** — Missing disks are created with `qemu-img`, UEFI firmware is attached, and the QEMU window opens.

## VM Settings Reference

Per-VM values live in the Add/Edit VM dialog. Global values (QEMU path, storage root) live only in **Settings**.

| Field | Default | Description |
| ----- | ------- | ----------- |
| Name | — | VM name, passed as `-name` |
| Use ISO image | off (new VM: off) | Attach the boot ISO as a cdrom drive |
| Boot ISO | — | `.iso` file, picked with the native file dialog |
| Disk image | — | Existing `.qcow2`/`.img`/`.raw` attached as virtio |
| Storage size (GB) | `0` | When > 0 and the disk file is missing, it is created with `qemu-img` on start. Leave Disk image empty to auto-create under the storage root |
| UEFI firmware | on (new VM) | Auto-detect edk2/OVMF in the QEMU `share` folder and attach pflash CODE/VARS |
| Machine | `q35` | `-machine` value |
| CPU model | *(omitted)* | `-cpu` value, e.g. `max` |
| Accelerator | *(omitted)* | `-accel` value, e.g. `tcg,thread=multi`, `whpx` |
| NIC model | `e1000` | `-nic user,model=…` |
| Port forwards | — | One `hostfwd` per line, e.g. `tcp:127.0.0.1:6443-:6443` |
| Memory (MB) | `2048` | `-m` |
| CPU cores | `2` | `-smp` |
| Extra drives | — | One per line: `path;interface;format` |
| Extra arguments | — | Additional QEMU flags, one per line |

## Configuration

Global settings are stored in the `settings` collection and edited in the **Settings** tab. Precedence for locating QEMU:

| Source | Precedence |
| ------ | ---------- |
| Settings UI path | Highest |
| `QEMU_PATH` / `QEMU_DIR` / `QEMU_SYSTEM_X86_64` env vars | ↓ (`%VAR%` expansion supported) |
| `PATH` lookup | ↓ |
| `qemu\bin`, then the app directory | Lowest |

Application data (`data/qemu-manager.mgdb`) and logs (`logs/`) are created next to the executable on first run.

## Example Command

Generated for a Talos-style node with UEFI, virtio disk, and port forwards:

```text
C:\Program Files\qemu\qemu-system-x86_64.exe -L C:\Program Files\qemu\share -name talos-node1 -machine q35 -accel tcg,thread=multi -cpu max -m 6144M -smp 4 -drive if=pflash,format=raw,unit=0,readonly=on,file=C:\Program Files\qemu\share\edk2-x86_64-code.fd -drive if=pflash,format=raw,unit=1,file=<storage>\vm-100-vars.fd -drive file=<storage>\vm-100.qcow2,format=qcow2,if=virtio -nic user,model=e1000,hostfwd=tcp:127.0.0.1:50000-:50000,hostfwd=tcp:127.0.0.1:6443-:6443 -boot order=c
```

## Development

### Prerequisites

| Tool | Version | Purpose |
| ---- | ------- | ------- |
| Go | 1.24+ | Compiler |
| Make | Any | Build automation (`mingw32-make` works on Windows) |
| QEMU for Windows | Any recent | Running VMs (optional for tests) |

### Commands

```powershell
make          # Show help
make build    # Build exe + manifest copy
make run      # Build and launch
make test     # Run all tests
make vet      # go vet ./...
make fmt      # go fmt ./...
make check    # fmt, vet, test, build
make clean    # Remove build/bin and the Go cache
```

`build\build.ps1` remains available as a PowerShell-only alternative to `make build`.

### Project Structure

```
qemu-manager/
├── main.go               # Walk GUI: menu bar, VM/Settings tabs, dialogs
├── Makefile              # Centralized build/run/test/clean tasks
├── internal/
│   ├── app/              # App core: lifecycle, VM ops, disk + UEFI provisioning
│   ├── vm/               # VM model, validation, drive/NIC types, command builder
│   ├── qemu/             # Executable resolution/discovery, structured commands
│   ├── process/          # QEMU process tracking with captured stderr
│   ├── config/           # Global settings service (QEMU path, storage root)
│   ├── database/         # MingleDB initialization, schemas, backup
│   ├── repository/       # Document repository over MingleDB collections
│   └── logging/          # Structured JSON logging
├── build/                # Build script, Common Controls manifest
├── data/                 # qemu-manager.mgdb (created at runtime)
└── logs/                 # App log + per-VM QEMU logs (created at runtime)
```

## Architecture

- **Presentation** (`main.go`) — Native Win32 windows via Walk; dialogs call application services only and never launch QEMU directly
- **Application** (`internal/app`) — VM orchestration: settings, CRUD, start/stop, disk auto-create via `qemu-img`, UEFI firmware provisioning
- **Domain** (`internal/vm`) — VM settings, validation, and structured QEMU argument generation (`-drive`, `-nic`, `-machine`, …)
- **Infrastructure** (`internal/qemu`, `internal/process`) — Executable resolution/discovery and process lifecycle with captured output
- **Data access** (`internal/database`, `internal/repository`, `internal/config`) — MingleDB behind repository interfaces; paths and metadata only, never disk/ISO payloads

Every QEMU invocation is assembled from validated argument vectors — no shell concatenation — and per-VM output lands in `logs/qemu-<id>.log` for diagnosis.

---

Happy Coding!
