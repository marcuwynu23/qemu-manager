# QEMU Manager — Project Architecture & Development Guidelines

## 1. Project Overview

QEMU Manager is a lightweight, standalone QEMU virtualization management application for Microsoft Windows, written primarily in Go.

The project aims to provide virtual machine management capabilities inspired by Proxmox VE without requiring a dedicated hypervisor operating system, Linux installation, or Proxmox VE infrastructure.

QEMU Manager is a management layer built around existing QEMU executables and supporting resources.

It is NOT a replacement for QEMU and is NOT intended to become a Proxmox VE distribution.

### Primary Objectives

- Provide a lightweight Windows desktop application for managing QEMU virtual machines.
- Use existing QEMU Windows executables as the virtualization engine.
- Manage virtual machines through a Go application backend.
- Use QEMU Machine Protocol (QMP) for runtime VM management.
- Use qemu-img for virtual disk operations.
- Use MingleDB as the application's primary and exclusive database.
- Package QEMU executables, libraries, firmware, and supporting resources with the application.
- Support portable deployment without requiring a dedicated database server.
- Provide an extensible architecture for future virtualization management features.

## 2. Core Technology Stack

Component	Technology
Programming language	Go
Desktop framework	Wails
Frontend	React + TypeScript
Database	MingleDB
Database repository	github.com/mingledb/gomingleDB
Database format	.mgdb
Virtualization engine	QEMU
VM executable	qemu-system-x86_64.exe
Disk management	qemu-img.exe
VM communication	QEMU Machine Protocol (QMP)
Configuration serialization	JSON / BSON as appropriate
Application packaging	Windows portable application and installer
Operating system	Windows 10 / Windows 11

### Database Requirement

MingleDB MUST be used as the application's primary and exclusive database.

Repository:
```
https://github.com/mingledb/gomingleDB
```

Do not introduce SQLite, PostgreSQL, MySQL, MongoDB, or another database as an alternative application database.

All persistent application metadata must use MingleDB.

## 3. Architectural Principles

The application must follow a modular architecture with clear separation of responsibilities.

Main architectural layers
Presentation Layer
React frontend.
Wails desktop integration.
Dashboard and management interfaces.
Application Layer
VM orchestration.
Storage management.
Network management.
Process management.
Task execution.
Configuration management.
Data Access Layer
MingleDB integration.
Repository interfaces.
Data validation.
Database initialization.
Database backup and recovery.
Infrastructure Layer
QEMU executable management.
QEMU process management.
QMP communication.
Windows operating system integration.
Filesystem management.
Important architectural rule

Business logic MUST NOT directly manipulate MingleDB.

All database operations must pass through dedicated repository or data-access interfaces.

Likewise, frontend components must not directly execute QEMU processes.

All virtualization operations must be handled by the Go backend.

4. Project Directory Structure

Use the following directory structure as the initial project organization:

```text
qemu-manager/
│
├── AGENTS.md
├── go.mod
├── go.sum
├── main.go
│
├── internal/
│   ├── app/
│   │   ├── app.go
│   │   └── lifecycle.go
│   │
│   ├── database/
│   │   ├── database.go
│   │   ├── initialization.go
│   │   ├── migration.go
│   │   └── backup.go
│   │
│   ├── repository/
│   │   ├── vm_repository.go
│   │   ├── storage_repository.go
│   │   ├── network_repository.go
│   │   ├── task_repository.go
│   │   ├── settings_repository.go
│   │   └── audit_repository.go
│   │
│   ├── qemu/
│   │   ├── executable.go
│   │   ├── command.go
│   │   ├── process.go
│   │   ├── qmp.go
│   │   └── capabilities.go
│   │
│   ├── vm/
│   │   ├── manager.go
│   │   ├── create.go
│   │   ├── config.go
│   │   ├── lifecycle.go
│   │   ├── monitor.go
│   │   └── validation.go
│   │
│   ├── storage/
│   │   ├── manager.go
│   │   ├── disk.go
│   │   ├── iso.go
│   │   └── snapshot.go
│   │
│   ├── network/
│   │   ├── manager.go
│   │   └── configuration.go
│   │
│   ├── process/
│   │   └── manager.go
│   │
│   ├── task/
│   │   └── manager.go
│   │
│   └── platform/
│       └── windows/
│           ├── virtualization.go
│           └── process.go
│
├── frontend/
│   ├── src/
│   ├── components/
│   ├── pages/
│   ├── layouts/
│   └── services/
│
├── resources/
│   ├── icons/
│   └── assets/
│
├── data/
│   └── qemu-manager.mgdb
│
├── qemu/
│   ├── bin/
│   │   ├── qemu-system-x86_64.exe
│   │   ├── qemu-img.exe
│   │   ├── qemu-system-aarch64.exe
│   │   ├── qemu-nbd.exe
│   │   └── qemu-io.exe
│   │
│   ├── share/
│   │   └── QEMU supporting resources
│   │
│   └── libraries/
│       └── Required DLL dependencies
│
├── machines/
│   └── VM-specific directories
│
├── storage/
│   ├── disks/
│   ├── iso/
│   └── templates/
│
├── backups/
├── logs/
└── build/
```

This structure may evolve as implementation progresses, but responsibilities must remain separated.

5. MingleDB Integration

MingleDB is a fundamental component of QEMU Manager.

Database repository:

```
https://github.com/mingledb/gomingleDB
```

Requirements
Initialize MingleDB during application startup.
Store the database in the application's data directory.
Use a single primary .mgdb database file initially.
Provide a centralized database initialization package.
Use dedicated repositories for each collection.
Implement database versioning and migration support.
Implement database backup and integrity verification.
Handle database initialization and access errors.
Avoid direct database operations from UI components.
Database initialization

The database should be initialized through a dedicated package.

Example conceptual usage:

```go
package database

import (
    "github.com/mingledb/gomingleDB"
)

var DB *gomingleDB.MingleDB

func Initialize(path string) error {
    DB = gomingleDB.New(path)
    return nil
}
```

The exact initialization and error-handling behavior must be verified against the actual MingleDB version.

Do not assume that the constructor, database operations, or concurrency guarantees behave differently from their documented implementation.

Required collections

Create the following logical collections:

Collection	Responsibility
vms	VM configuration and metadata
storage	Virtual storage definitions
networks	Network configurations
isos	ISO inventory
templates	VM templates
snapshots	Snapshot metadata
tasks	Background task history
settings	Application settings
users	Local application accounts
audit_logs	Management activity
migrations	Database schema version information

Example VM document

```json
{
  "vmid": 100,
  "name": "Windows Server 2022",
  "status": "stopped",
  "architecture": "x86_64",
  "machine": "q35",
  "cpu": {
    "cores": 4,
    "threads": 1,
    "model": "host"
  },
  "memory": {
    "size_mb": 8192
  },
  "firmware": "uefi",
  "disks": [],
  "network": [],
  "created_at": "2026-12-15T00:00:00Z"
}
```

This document is an initial logical schema. Adapt serialization and field types to MingleDB's actual BSON and query API.

Database design rules
Do not store complete virtual disk images inside MingleDB.
Do not store ISO files inside MingleDB.
Store filesystem paths and metadata instead.
Store snapshot metadata in MingleDB.
Store actual snapshot data through QEMU-supported storage mechanisms.
Store task execution history in MingleDB.
Store VM hardware configuration in MingleDB.
Database reliability

Before enabling concurrent database operations, verify MingleDB's actual guarantees for:

Concurrent readers.
Concurrent writers.
Atomic document updates.
Transaction support.
Crash recovery.
File locking.
Write durability.

Until concurrency safety is established, serialize database writes through a centralized access layer.

Do not claim transactional safety if the database does not provide it.

6. QEMU Integration

QEMU is the virtualization execution engine.

QEMU Manager must use the existing Windows QEMU executables.

Required executables
```bash
qemu-system-x86_64.exe
qemu-img.exe
qemu-system-aarch64.exe
qemu-nbd.exe
qemu-io.exe
```
Additional executables may be included when needed.

Executable discovery

The application must support:

Automatically discovering QEMU relative to the application directory.
Configuring an external QEMU directory.
Checking whether required executables exist.
Checking QEMU version and supported capabilities.
Validating required DLLs and supporting resources.
Reporting missing dependencies.
Supporting resources

Preserve the required QEMU directory structure, including:

share/
libraries/
Firmware.
BIOS files.
UEFI firmware.
Device definitions.
Required DLL dependencies.

Do not assume all QEMU Windows distributions use identical directory layouts.

The application must configure runtime paths according to the selected QEMU distribution.

7. Virtual Machine Management

Implement a centralized VM management module.

Required features
Create virtual machines.
Delete virtual machines.
Start virtual machines.
Gracefully shut down virtual machines.
Force-stop virtual machines.
Restart virtual machines.
Pause virtual machines.
Resume virtual machines.
Clone virtual machines.
Edit VM hardware configuration.
Monitor VM status.
Track VM uptime.
Manage VM startup behavior.

Each VM must have its own configuration document and dedicated filesystem directory.

VM hardware configuration

Support:

CPU model.
CPU cores.
CPU threads.
RAM allocation.
Machine type.
BIOS and UEFI.
Virtual disks.
Optical drives.
Network interfaces.
Display configuration.
USB devices.
Serial devices.
Boot order.

Validate configurations before starting QEMU.

8. QMP Integration

QEMU Machine Protocol is the preferred mechanism for managing running VM instances.

Each VM should have an independent QMP management endpoint.

Implement:

QMP initialization.
Connection handling.
Authentication where supported.
Command execution.
Event handling.
Connection recovery.
VM status queries.
Graceful shutdown.
Pause and resume.
Device management where supported.

Prefer local named pipes or another appropriate local IPC mechanism on Windows.

Do not expose management endpoints to untrusted networks.

9. Virtual Disk Management

Use qemu-img.exe for virtual disk operations.

Supported operations should include:

Create virtual disks.
Resize virtual disks.
Convert disk formats.
Inspect disk metadata.
Create backing files.
Manage backing chains.
Create snapshots where supported.
Validate disk images.

Initially support:

QCOW2.
RAW.

Additional formats can be added later.

Never implement custom virtual disk parsing when an appropriate QEMU utility is available.

10. Networking

Implement a dedicated network management module.

Initial features:

User-mode networking.
NAT networking.
Port forwarding.
Virtual NIC configuration.
Network device selection.
Per-VM network configuration.

Advanced features:

Bridged networking.
Host-only networking.
Custom virtual network configurations.

Windows networking capabilities and dependencies must be detected before enabling advanced modes.

11. Storage Management

The storage manager must provide:

ISO inventory.
Virtual disk inventory.
Storage definitions.
Disk attachment and detachment.
Disk allocation information.
VM storage mapping.
Disk image validation.

Keep storage metadata in MingleDB and actual storage files on the Windows filesystem.

12. Task Management

Long-running operations must be handled by a background task manager.

Examples:

VM creation.
VM startup.
VM shutdown.
Disk creation.
Disk conversion.
Disk resizing.
ISO scanning.
VM cloning.
Backup operations.

Tasks should provide:

Unique task ID.
Operation type.
Associated VM ID.
Current status.
Progress where available.
Start time.
Completion time.
Error information.

Persist task history in MingleDB.

Do not block the frontend while background tasks execute.

13. Frontend Requirements

Use Wails with React and TypeScript.

The interface should be inspired by modern virtualization management software while remaining lightweight and intuitive.

Main navigation
Dashboard.
Virtual Machines.
Storage.
Networks.
ISO Images.
Templates.
Tasks.
Logs.
Settings.
Dashboard

Display:

Total VMs.
Running VMs.
Stopped VMs.
Available storage.
VM activity.
Recent tasks.
Application status.
Virtual Machine interface

Provide:

VM overview.
Hardware configuration.
Storage configuration.
Network configuration.
Console.
Snapshots.
Task history.
Logs.

Frontend components must communicate with Go through Wails bindings.

Never execute arbitrary QEMU commands directly from frontend JavaScript.

14. Windows Platform Requirements

QEMU Manager must run as a regular Windows desktop application.

Target:

Windows 10.
Windows 11.

Requirements:

No dedicated hypervisor OS.
No Linux dependency.
No Proxmox VE dependency.
No external database service.
Portable application support.
Optional Windows installer.
Correct handling of Windows process lifecycle.
Correct handling of filesystem paths.
Proper shutdown and cleanup behavior.
Hardware acceleration

Detect available acceleration backends.

Consider:

WHPX.
TCG.

Select an appropriate backend based on host capabilities and QEMU build support.

Do not assume hardware virtualization acceleration is available on every Windows system.

15. Security Requirements
Validate all user-provided VM configuration values.
Avoid unsafe command-line construction.
Use structured process arguments instead of shell concatenation.
Validate executable paths.
Protect QMP management endpoints.
Avoid exposing local management services unnecessarily.
Do not store plaintext passwords.
Restrict access to application data.
Validate filesystem paths before performing destructive operations.
Require confirmation for disk deletion and VM deletion.
Keep audit records for important management operations.
16. Logging and Monitoring

Use Go's structured logging facilities.

Record:

Application startup.
Database initialization.
QEMU executable discovery.
VM creation.
VM startup and shutdown.
QMP connection events.
Disk operations.
Task failures.
Configuration changes.
Unexpected process termination.

Logs should be written to the application's logs directory.

Implement log rotation and configurable retention.

17. Development Roadmap

Development should proceed incrementally.

Phase 1 — Foundation
Initialize Go project.
Configure Wails.
Configure React and TypeScript.
Integrate MingleDB.
Create database initialization.
Create repository interfaces.
Implement QEMU executable discovery.
Implement application logging.
Phase 2 — VM Management
Define VM configuration structures.
Implement VM creation.
Implement VM persistence.
Implement QEMU command generation.
Implement VM startup.
Implement VM shutdown.
Implement process tracking.
Phase 3 — QMP
Implement QMP communication.
Implement connection lifecycle.
Implement runtime VM status.
Implement graceful shutdown.
Implement pause and resume.
Implement QMP event monitoring.
Phase 4 — Storage
Implement qemu-img integration.
Create virtual disks.
Resize virtual disks.
Convert disk formats.
Implement ISO inventory.
Implement storage management.
Phase 5 — Frontend
Implement dashboard.
Implement VM list.
Implement VM creation wizard.
Implement VM configuration interface.
Implement task interface.
Implement application settings.
Phase 6 — Networking and Console
Implement NAT networking.
Implement port forwarding.
Implement VM graphical console.
Implement serial console.
Implement network configuration.
Phase 7 — Advanced Features
VM cloning.
Templates.
Snapshots.
Backup and restore.
Resource monitoring.
Audit logging.
Database migration and recovery improvements.
Phase 8 — Packaging
Portable Windows build.
Windows installer.
QEMU dependency packaging.
Runtime dependency validation.
Application upgrade handling.
Final Windows compatibility testing.
18. MingleDB Development Opportunities

QEMU Manager can also serve as a real-world application for evaluating and improving MingleDB.

Potential MingleDB improvements include:

Atomic document updates.
Transaction support.
Write-ahead logging.
Crash recovery.
Concurrent read support.
Safe concurrent writes.
Collection indexing.
Efficient backup and restore.
Database integrity verification.
Schema migration support.

These features must be developed and verified in MingleDB itself before QEMU Manager depends on them.

Do not implement database-specific workarounds throughout the application when the capability belongs in MingleDB.

19. Coding Standards

All contributors and coding agents must follow these guidelines:

Use idiomatic Go.
Prefer small, focused packages.
Keep business logic independent of Wails.
Keep database access behind repository interfaces.
Use context.Context for cancellable operations.
Handle errors explicitly.
Avoid global mutable state where practical.
Avoid unnecessary dependencies.
Use structured logging.
Write unit tests for core logic.
Write integration tests for QEMU and MingleDB.
Document exported functions and types.
Keep frontend and backend responsibilities separate.
Avoid hardcoded executable paths.
Avoid hardcoded QEMU command configurations.
Verify third-party API behavior before relying on it.
20. Important Development Rules for AI Coding Agents

When working on this repository:

Read this AGENTS.md file before making changes.
Inspect the existing source code before creating new files.
Inspect the actual MingleDB repository API before implementing database integration.
Do not invent MingleDB methods or assume unsupported capabilities.
Never replace MingleDB with SQLite.
Never introduce an external database server.
Keep QEMU integration independent of the frontend.
Do not store virtual disk images inside the database.
Use QMP for runtime VM management whenever appropriate.
Use qemu-img for disk operations.
Preserve the QEMU distribution's required directory structure.
Do not assume Windows networking or hardware acceleration capabilities.
Test changes before considering implementation complete.
Avoid unnecessary architectural complexity.
Update documentation when introducing architectural changes.
Implementation priority

Prefer a working, reliable implementation over a large collection of incomplete features.

Do not implement all advanced features simultaneously.

Build the application incrementally, ensuring that each phase is functional before proceeding to the next.

21. Project Vision

QEMU Manager is intended to become a lightweight Windows virtualization management platform.

Its core philosophy is:

QEMU provides virtualization.
Go provides orchestration.
MingleDB provides persistent application data.
Wails provides desktop integration.
React provides the user interface.
Windows provides the host operating environment.

The project must remain independent of Proxmox VE and must not require a dedicated hypervisor operating system.

The long-term objective is to deliver a reliable, self-contained, extensible virtualization management application while using MingleDB as its native embedded database platform.
