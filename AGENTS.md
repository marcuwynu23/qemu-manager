# QEMU Manager — Agent & Development Guidelines

## Project Overview

QEMU Manager is a lightweight, standalone QEMU virtualization management application for Microsoft Windows, written primarily in Go. It provides Proxmox VE-inspired VM management without requiring a dedicated hypervisor OS, Linux installation, or Proxmox infrastructure.

QEMU Manager is a management layer around existing QEMU executables. It is **not** a replacement for QEMU and is **not** intended to become a Proxmox VE distribution.

### Primary objectives

- Lightweight Windows desktop application for managing QEMU virtual machines.
- Use existing QEMU Windows executables as the virtualization engine.
- Manage VMs through a Go application backend.
- Use QMP for runtime VM management and qemu-img for disk operations.
- Use MingleDB as the primary and exclusive database.
- Package QEMU executables, libraries, firmware, and resources with the app.
- Support portable deployment without a dedicated database server.
- Keep the architecture extensible for future features.

## Core technology stack

| Component | Technology |
| --- | --- |
| Language | Go |
| Desktop framework | Walk (`github.com/tailscale/walk`) — native Win32, Windows-only |
| UI | Pure Go native Win32 controls; no React, WebView, or browser |
| Database | MingleDB (`github.com/mingledb/gomingleDB`), `.mgdb` format |
| Virtualization engine | QEMU (`qemu-system-x86_64.exe`) |
| Disk management | `qemu-img.exe` |
| VM communication | QEMU Machine Protocol (QMP) |
| Serialization | JSON / BSON as appropriate |
| Packaging | Windows portable app and optional installer |
| OS | Windows 10 / Windows 11 |

## Non-negotiable rules (read first)

- MingleDB is the **only** application database. Never introduce SQLite, PostgreSQL, MySQL, MongoDB, an external database service, or any alternative.
- All persistent application metadata goes through repository/data-access interfaces. Business logic must not manipulate MingleDB directly.
- The UI layer must never execute QEMU processes or arbitrary commands. All virtualization operations go through the Go application and service layer.
- Do not store virtual disk images, ISO files, or snapshot data inside MingleDB; store paths and metadata only.
- Verify third-party APIs (especially MingleDB and QEMU) against their real source before relying on them. Do not invent methods or assume unsupported guarantees.
- Prefer a working, reliable implementation over many incomplete features. Build incrementally, phase by phase.
- Test changes before considering work complete.

## Architecture

### Layers

| Layer | Responsibility |
| --- | --- |
| Presentation | Walk native Win32 windows, controls, dashboards and management UI. |
| Application | VM orchestration, storage/network/process/task/config management. |
| Data access | MingleDB integration, repository interfaces, validation, initialization, backup/recovery. |
| Infrastructure | QEMU executable/process management, QMP, Windows integration, filesystem. |

Business logic stays independent of the UI framework; database access stays behind repository interfaces; UI and application responsibilities stay separate.

### Directory structure

```text
qemu-manager/
├── AGENTS.md
├── go.mod / go.sum
├── main.go
├── internal/
│   ├── app/            app.go, lifecycle.go
│   ├── config/         config.go (QEMU path, ISO/disk, runtime arguments)
│   ├── database/       database.go, initialization.go, migration.go, backup.go
│   ├── repository/     vm, storage, network, task, settings, audit repositories
│   ├── qemu/           executable.go, resolve.go, command.go, process.go, qmp.go, capabilities.go
│   ├── vm/             vm.go, repository.go, runconfig.go, validation.go, manager.go, lifecycle.go, monitor.go
│   ├── storage/        manager.go, disk.go, iso.go, snapshot.go
│   ├── network/        manager.go, configuration.go
│   ├── process/        manager.go
│   ├── task/           manager.go
│   └── platform/windows/  virtualization.go, process.go
├── internal/ui/        native Win32 windows, panels, dialogs
├── resources/          icons/, assets/
├── data/               qemu-manager.mgdb
├── qemu/               bin/, share/, libraries/
├── machines/           per-VM directories
├── storage/            disks/, iso/, templates/
├── backups/  logs/  build/
```

This structure may evolve, but responsibility separation must remain.

## Database (MingleDB)

### Requirement

Initialize MingleDB at startup, store a single `.mgdb` file in the application data directory, and use a dedicated repository per collection. Provide centralized initialization, versioning/migrations, backup, and integrity verification, with explicit error handling. No UI component may access the database directly.

### Verified initialization API (gomingleDB v1.1.0)

The API was verified against the real source. `New(path)` takes a directory or an explicit `.mgdb` file path and returns `*MingleDB` with **no error**. There is no `Close` method. Operations are `InsertOne`, `FindAll`, `Find`, `FindOne`, `UpdateOne`, `DeleteOne`, `DefineSchema`, `ListCollections`, and auth helpers.

```go
handle := gomingleDB.New("data/qemu-manager.mgdb") // creates parent dirs
handle.DefineSchema("vms", gomingleDB.SchemaDefinition{
    "vmid": {Type: "number", Required: true, Unique: true},
    "name": {Type: "string", Required: true},
})
err := handle.InsertOne("vms", map[string]any{"vmid": 100, "name": "example"})
```

Do not invent methods or assume transactional/durability guarantees the library does not provide.

### Required collections

| Collection | Responsibility |
| --- | --- |
| `vms` | VM configuration and metadata |
| `storage` | Virtual storage definitions |
| `networks` | Network configurations |
| `isos` | ISO inventory |
| `templates` | VM templates |
| `snapshots` | Snapshot metadata |
| `tasks` | Background task history |
| `settings` | Application settings |
| `users` | Local application accounts |
| `audit_logs` | Management activity |
| `migrations` | Schema version information |

Example VM document (logical schema only; adapt to MingleDB's actual BSON/query API):

```json
{
  "vmid": 100,
  "name": "Windows Server 2022",
  "status": "stopped",
  "architecture": "x86_64",
  "machine": "q35",
  "cpu": { "cores": 4, "threads": 1, "model": "host" },
  "memory": { "size_mb": 8192 },
  "firmware": "uefi",
  "disks": [],
  "network": [],
  "created_at": "2026-12-15T00:00:00Z"
}
```

### Design and reliability rules

- Store paths and metadata; never store disk images, ISO files, or snapshot payloads in the database. Store snapshot metadata and task history there.
- Before enabling concurrent access, verify MingleDB's real guarantees for concurrent readers/writers, atomic document updates, transactions, crash recovery, file locking, and write durability.
- Until concurrency safety is proven, serialize database writes through a centralized access layer. Never claim transactional safety the database does not provide.

## QEMU integration

Use the existing Windows QEMU executables: `qemu-system-x86_64.exe`, `qemu-img.exe`, `qemu-system-aarch64.exe`, `qemu-nbd.exe`, `qemu-io.exe` (more may be added as needed).

Support executable discovery relative to the app directory, an externally configured QEMU directory, existence/version/capability checks, and DLL/resource validation with clear reporting of missing dependencies.

Preserve the distribution's `share/`, `libraries/`, firmware, BIOS, UEFI, device definitions, and DLL layout. Do not assume all Windows QEMU distributions share an identical layout; configure runtime paths per selected distribution.

## QEMU executable settings and runtime arguments

The QEMU executable is resolved in this order: UI-configured path, `QEMU_PATH` / `QEMU_DIR` / `QEMU_SYSTEM_X86_64` environment variables (including `%VAR%` expansion), `PATH`, then `qemu/bin` and the app directory. Settings are persisted in the `settings` collection through the settings repository.

The Settings tab contains only global settings: the QEMU executable/directory and the storage root path. Per-VM values (ISO, disk, memory, CPU, extra arguments) belong in the VM dialog, not in global settings. `vm.RunConfig` validates per-VM values and builds structured arguments via `qemu.Command`; no shell concatenation and no QEMU execution from UI code.

## Virtual machine management

Provide a centralized VM module with: create, delete, start, graceful shutdown, force stop, restart, pause, resume, clone, hardware editing, status monitoring, uptime tracking, and startup behavior.

Each VM has its own configuration document and per-VM settings (executable override, ISO, disk, memory, CPU, extra arguments), edited through a native dialog. Validate configuration before starting QEMU. `internal/process` tracks running QEMU processes by VM ID; UI start/stop actions call application services only.

## QMP

QMP is the preferred runtime management mechanism, with an independent endpoint per VM. Implement initialization, connection handling, authentication where supported, command execution, event handling, recovery, status queries, graceful shutdown, pause/resume, and device management where supported. Prefer local named pipes or other local IPC on Windows; never expose endpoints to untrusted networks.

## Disk management (qemu-img)

Use `qemu-img.exe` for all disk operations: create, resize, convert, inspect, backing files/chains, snapshots where supported, and validation. Initially support QCOW2 and RAW. Never write custom virtual disk parsing when a QEMU utility exists.

## Networking

Initial features: user-mode and NAT networking, port forwarding, virtual NIC configuration, device selection, and per-VM network configuration. Advanced features: bridged, host-only, and custom virtual networks. Detect Windows networking capabilities and dependencies before enabling advanced modes.

## Storage management

Provide ISO and virtual disk inventory, storage definitions, disk attach/detach, allocation information, VM storage mapping, and image validation. Keep metadata in MingleDB and files on the Windows filesystem.

## Task management

Run long operations (VM/disk create, convert, resize, startup/shutdown, ISO scan, clone, backup) through a background task manager that never blocks the UI. Each task has a unique ID, operation type, VM ID, status, progress where available, start/completion times, and error information. Persist history in MingleDB.

## Desktop UI (native Win32 via Walk)

This is a native Windows desktop GUI built with Walk. All widgets are real Win32 controls in a single Go executable. Do not add React, TypeScript, WebView, a web server, browser hosting, or any remote/web deployment target.

Navigation: Dashboard, Virtual Machines, Settings. Empty placeholder tabs are not shipped; add a tab only when it has working content. Dashboard shows app/database/QEMU status and a refresh action. The Virtual Machines tab lists saved VMs with add/edit/delete dialogs; each VM stores its own executable, ISO, disk, memory, CPU and extra arguments. UI handlers call application services directly; never run QEMU commands from UI code.

## Windows platform (Windows-only)

This is a **Windows-only** native desktop GUI for Windows 10/11. Never add macOS/Linux targets, cross-platform build artifacts (for example `build/darwin`), or a remote/web deployment target. Build with `go build -o build/bin/qemu-manager.exe .` and embed the Common Controls 6 manifest (`build/windows/qemu-manager.manifest`).

No dedicated hypervisor OS, Linux dependency, Proxmox dependency, or external database service. Support portable deployment and an optional installer. Handle Windows process lifecycle, filesystem paths, and shutdown cleanup correctly. Detect acceleration backends (WHPX, TCG) and select per host capability and QEMU build support; never assume hardware acceleration is available.

## Security

- Validate all user-provided VM configuration values, executable paths, and filesystem paths before destructive operations.
- Build process arguments as structured values, never shell concatenation.
- Protect QMP endpoints and avoid unnecessary local/remote management exposure.
- Never store plaintext passwords; restrict access to application data.
- Require confirmation for disk and VM deletion; keep audit records for important operations.

## Logging and monitoring

Use Go's structured logging. Record startup, database initialization, QEMU discovery, VM create/start/shutdown, QMP events, disk operations, task failures, configuration changes, and unexpected process termination. Write logs to the application logs directory with rotation and configurable retention.

## Development roadmap

| Phase | Focus |
| --- | --- |
| 1 — Foundation | Go/Walk project, native Win32 UI, MingleDB integration and initialization, repositories, QEMU discovery, logging. |
| 2 — VM management | Config structures, create/persistence, command generation, start/shutdown, process tracking. |
| 3 — QMP | Communication, connection lifecycle, status, graceful shutdown, pause/resume, event monitoring. |
| 4 — Storage | qemu-img integration, disk create/resize/convert, ISO inventory, storage management. |
| 5 — Desktop UI | Dashboard, VM list/creation wizard/config, tasks interface, settings. |
| 6 — Networking & console | NAT, port forwarding, graphical/serial console. |
| 7 — Advanced | Clone, templates, snapshots, backup/restore, monitoring, audit logging, migration/recovery. |
| 8 — Packaging | Portable build, installer, QEMU dependency packaging, dependency validation, upgrades, Windows testing. |

## Coding standards

Idiomatic Go; small focused packages; business logic independent of the UI framework; database access behind repository interfaces; `context.Context` for cancellable operations; explicit error handling; minimal global mutable state; no unnecessary dependencies; structured logging; unit tests for core logic and integration tests for QEMU/MingleDB; document exported symbols; separate UI/application responsibilities; no hardcoded executable paths or command configurations.

## AI agent rules

1. Read this file before making changes and inspect existing source before creating new files.
2. Inspect the real MingleDB and QEMU APIs; never invent methods or assume unsupported capabilities.
3. Never replace MingleDB with another database or introduce an external database server.
4. Keep QEMU integration out of the UI layer; use QMP for runtime management and qemu-img for disks.
5. Preserve the QEMU distribution's directory structure; do not assume Windows networking or acceleration capabilities.
6. Avoid unnecessary architectural complexity; update documentation when architecture changes.
7. Emphasize working, incremental functionality; test before declaring completion.

## Project vision

QEMU provides virtualization, Go orchestration, MingleDB persistent data, Walk native Win32 UI, and Windows as the host. The goal is a reliable, self-contained, extensible virtualization management platform independent of Proxmox VE and dedicated hypervisor OSes, with MingleDB as its native embedded database.
