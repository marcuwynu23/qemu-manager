package app

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/marcuwynu23/qemu-manager/internal/config"
	"github.com/marcuwynu23/qemu-manager/internal/qemu"
	"github.com/marcuwynu23/qemu-manager/internal/vm"
)

func clearQEMUEnvironment(t *testing.T) {
	t.Helper()
	for _, name := range qemu.EnvironmentVariables {
		t.Setenv(name, "")
	}
	t.Setenv("PATH", t.TempDir())
}

func TestNewWithExplicitRoot(t *testing.T) {
	root := t.TempDir()
	a, err := New(root)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	info := a.Info()
	if info.Name != "QEMU Manager" || info.Version != version || info.OS != runtime.GOOS {
		t.Fatalf("Info = %+v", info)
	}
	wantData := filepath.Join(root, "data")
	if info.DataDir != wantData {
		t.Fatalf("DataDir = %q, want %q", info.DataDir, wantData)
	}
}

func TestNewDefaultsToWorkingDirectory(t *testing.T) {
	a, err := New("")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	if got, want := a.Info().DataDir, filepath.Join(cwd, "data"); got != want {
		t.Fatalf("DataDir = %q, want %q", got, want)
	}
}

func TestStatusBeforeStart(t *testing.T) {
	a, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	db := a.DatabaseStatus()
	if db.OK || db.Error != "not initialized" {
		t.Fatalf("DatabaseStatus = %+v", db)
	}
	qemuStatus := a.QEMUStatus()
	if qemuStatus.OK || qemuStatus.Error != "not initialized" {
		t.Fatalf("QEMUStatus = %+v", qemuStatus)
	}
}

func TestStartAndStopLifecycle(t *testing.T) {
	clearQEMUEnvironment(t)
	root := t.TempDir()
	a, err := New(root)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := a.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "data", "qemu-manager.mgdb")); err != nil {
		t.Fatalf("database file missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "logs", "qemu-manager.log")); err != nil {
		t.Fatalf("log file missing: %v", err)
	}

	db := a.DatabaseStatus()
	if !db.OK || db.Version != 1 || len(db.Collections) == 0 {
		t.Fatalf("DatabaseStatus = %+v", db)
	}
	qemuStatus := a.QEMUStatus()
	if qemuStatus.OK || len(qemuStatus.Missing) != len(qemu.RequiredExecutables) {
		t.Fatalf("QEMUStatus = %+v", qemuStatus)
	}
	if err := a.Start(context.Background()); err != nil {
		t.Fatalf("second Start: %v", err)
	}
	if err := a.Stop(); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if err := a.Stop(); err != nil {
		t.Fatalf("second Stop: %v", err)
	}
}

func TestStartStopRestart(t *testing.T) {
	clearQEMUEnvironment(t)
	root := t.TempDir()
	a, err := New(root)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for i := 0; i < 2; i++ {
		if err := a.Start(context.Background()); err != nil {
			t.Fatalf("Start iteration %d: %v", i, err)
		}
		if !a.DatabaseStatus().OK {
			t.Fatalf("DatabaseStatus not OK after start iteration %d", i)
		}
		if err := a.Stop(); err != nil {
			t.Fatalf("Stop iteration %d: %v", i, err)
		}
	}
}

func TestStartWithFakeQEMU(t *testing.T) {
	clearQEMUEnvironment(t)
	root := t.TempDir()
	binDir := filepath.Join(root, "qemu", "bin")
	for _, name := range qemu.RequiredExecutables {
		path := filepath.Join(binDir, name)
		if err := os.MkdirAll(binDir, 0o755); err != nil {
			t.Fatalf("MkdirAll: %v", err)
		}
		if err := os.WriteFile(path, []byte("fake"), 0o755); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
	}
	a, err := New(root)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := a.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer a.Stop()

	status := a.QEMUStatus()
	if !status.OK || len(status.Missing) != 0 || len(status.Found) != len(qemu.RequiredExecutables) {
		t.Fatalf("QEMUStatus = %+v", status)
	}
	if status.Directory != binDir {
		t.Fatalf("Directory = %q, want %q", status.Directory, binDir)
	}
}

func TestSaveSettingsAndBuildCommand(t *testing.T) {
	clearQEMUEnvironment(t)
	root := t.TempDir()
	binDir := filepath.Join(root, "qemu", "bin")
	for _, name := range qemu.RequiredExecutables {
		if err := os.MkdirAll(binDir, 0o755); err != nil {
			t.Fatalf("MkdirAll: %v", err)
		}
		if err := os.WriteFile(filepath.Join(binDir, name), []byte("fake"), 0o755); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
	}
	iso := filepath.Join(root, "boot.iso")
	disk := filepath.Join(root, "disk.qcow2")
	for _, path := range []string{iso, disk} {
		if err := os.WriteFile(path, []byte("image"), 0o644); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
	}

	a, err := New(root)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := a.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer a.Stop()

	want := config.Settings{QEMUPath: binDir, StoragePath: filepath.Join(root, "storage")}
	if err := a.SaveSettings(want); err != nil {
		t.Fatalf("SaveSettings: %v", err)
	}
	got := a.Settings()
	if got != want {
		t.Fatalf("Settings = %+v, want %+v", got, want)
	}

	resolved := a.ResolvedQEMU()
	wantExe := filepath.Join(binDir, qemu.ExecutableName)
	if resolved.Path != wantExe || resolved.Source != qemu.SourceConfig {
		t.Fatalf("ResolvedQEMU = %+v", resolved)
	}
	status := a.QEMUStatus()
	if !status.OK || status.Executable != wantExe || status.Source != string(qemu.SourceConfig) {
		t.Fatalf("QEMUStatus = %+v", status)
	}

	command, err := a.BuildCommand(vm.RunConfig{ISOPath: iso, DiskPath: disk, MemoryMB: 4096, CPUs: 4, ExtraArgs: []string{"-accel", "whpx"}})
	if err != nil {
		t.Fatalf("BuildCommand: %v", err)
	}
	for _, fragment := range []string{wantExe, "-m 4096M", "-smp 4", "format=qcow2", "cdrom", "order=d", "-accel whpx"} {
		if !strings.Contains(command, fragment) {
			t.Errorf("command %q missing %q", command, fragment)
		}
	}

	reloaded, err := New(root)
	if err != nil {
		t.Fatalf("New for reload: %v", err)
	}
	if err := reloaded.Start(context.Background()); err != nil {
		t.Fatalf("Start for reload: %v", err)
	}
	defer reloaded.Stop()
	if reloaded.Settings() != want || reloaded.ResolvedQEMU().Path != wantExe {
		t.Fatalf("persisted settings = %+v, resolved = %+v", reloaded.Settings(), reloaded.ResolvedQEMU())
	}
}

func TestDiscoveryUsesResolvedExecutableDirectory(t *testing.T) {
	a, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := a.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer a.Stop()

	status := a.QEMUStatus()
	if status.Executable == "" {
		return
	}
	if status.Directory != filepath.Dir(status.Executable) {
		t.Fatalf("Directory = %q, want %q", status.Directory, filepath.Dir(status.Executable))
	}
	if status.Source == string(qemu.SourcePATH) && len(status.Missing) != 0 {
		t.Fatalf("PATH installation reported missing executables: %v", status.Missing)
	}
}

func TestVMCRUDAndCommand(t *testing.T) {
	clearQEMUEnvironment(t)
	root := t.TempDir()
	binDir := filepath.Join(root, "qemu", "bin")
	for _, name := range qemu.RequiredExecutables {
		if err := os.MkdirAll(binDir, 0o755); err != nil {
			t.Fatalf("MkdirAll: %v", err)
		}
		if err := os.WriteFile(filepath.Join(binDir, name), []byte("fake"), 0o755); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
	}
	iso := filepath.Join(root, "boot.iso")
	disk := filepath.Join(root, "disk.qcow2")
	for _, path := range []string{iso, disk} {
		if err := os.WriteFile(path, []byte("image"), 0o644); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
	}

	a, err := New(root)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := a.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer a.Stop()

	if _, err := a.SaveVM(vm.VM{Name: "invalid", MemoryMB: 0, CPUs: 1}); err == nil {
		t.Fatal("SaveVM accepted an invalid VM")
	}
	machine, err := a.SaveVM(vm.VM{Name: "windows", ISOPath: iso, DiskPath: disk, MemoryMB: 2048, CPUs: 2, ExtraArgs: []string{"-accel", "whpx"}})
	if err != nil {
		t.Fatalf("SaveVM: %v", err)
	}
	if machine.VMID != 100 {
		t.Fatalf("VMID = %d, want 100", machine.VMID)
	}
	list, err := a.VMs()
	if err != nil || len(list) != 1 || list[0].Name != "windows" {
		t.Fatalf("VMs = %+v, err %v", list, err)
	}

	command, err := a.BuildVMCommand(machine.VMID)
	if err != nil {
		t.Fatalf("BuildVMCommand: %v", err)
	}
	for _, fragment := range []string{filepath.Join(binDir, qemu.ExecutableName), "cdrom", "format=qcow2", "-accel whpx"} {
		if !strings.Contains(command, fragment) {
			t.Errorf("command %q missing %q", command, fragment)
		}
	}

	machine.Name = "renamed"
	if _, err := a.SaveVM(machine); err != nil {
		t.Fatalf("SaveVM update: %v", err)
	}
	list, err = a.VMs()
	if err != nil || list[0].Name != "renamed" {
		t.Fatalf("VMs after update = %+v, err %v", list, err)
	}
	if err := a.DeleteVM(machine.VMID); err != nil {
		t.Fatalf("DeleteVM: %v", err)
	}
	list, err = a.VMs()
	if err != nil || len(list) != 0 {
		t.Fatalf("VMs after delete = %+v, err %v", list, err)
	}
	if _, err := a.BuildVMCommand(machine.VMID); err == nil {
		t.Fatal("BuildVMCommand succeeded for deleted VM")
	}
}

func TestVMStartStopErrors(t *testing.T) {
	clearQEMUEnvironment(t)
	a, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := a.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer a.Stop()

	if err := a.StartVM(999); err == nil {
		t.Fatal("StartVM succeeded for a missing VM")
	}
	if err := a.StopVM(999); err == nil {
		t.Fatal("StopVM succeeded for a missing VM")
	}
	if status := a.VMStatus(999); status != "stopped" {
		t.Fatalf("VMStatus = %q, want stopped", status)
	}

	machine, err := a.SaveVM(vm.VM{Name: "no qemu", MemoryMB: 512, CPUs: 1})
	if err != nil {
		t.Fatalf("SaveVM: %v", err)
	}
	if err := a.StartVM(machine.VMID); err == nil {
		t.Fatal("StartVM succeeded without a QEMU executable")
	}
}

func TestSaveSettingsBeforeStart(t *testing.T) {
	a, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := a.SaveSettings(config.Default()); err == nil {
		t.Fatal("SaveSettings before Start returned nil error")
	}
}

func TestSaveSettingsRejectsNULPath(t *testing.T) {
	a, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := a.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer a.Stop()
	settings := config.Default()
	settings.StoragePath = "a\x00b"
	if err := a.SaveSettings(settings); err == nil {
		t.Fatal("SaveSettings accepted a NUL byte in storage path")
	}
}

func TestStartFailsWhenLogDirectoryCannotBeCreated(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "logs"), []byte("x"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	a, err := New(root)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := a.Start(context.Background()); err == nil {
		t.Fatal("Start returned nil error with a file at logs path")
	}
}

func TestEnsureDiskCreatesQCow2WithQemuImg(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("qemu-img.exe resolution is Windows-specific")
	}
	if _, err := exec.LookPath("qemu-img.exe"); err != nil {
		t.Skip("qemu-img.exe not available on PATH")
	}
	root := t.TempDir()
	a, err := New(root)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := a.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer a.Stop()

	saved, err := a.SaveVM(vm.VM{Name: "creator", DiskSizeGB: 1, MemoryMB: 1024, CPUs: 1})
	if err != nil {
		t.Fatalf("SaveVM: %v", err)
	}
	machines, err := a.VMs()
	if err != nil {
		t.Fatalf("VMs: %v", err)
	}
	if len(machines) != 1 {
		t.Fatalf("VMs = %v", machines)
	}
	machine := machines[0]
	if err := a.ensureDisk(&machine); err != nil {
		t.Fatalf("ensureDisk: %v", err)
	}
	wantPath := filepath.Join(root, "storage", "vm-"+strconv.Itoa(saved.VMID)+".qcow2")
	if machine.DiskPath != wantPath {
		t.Fatalf("DiskPath = %q, want %q", machine.DiskPath, wantPath)
	}
	info, err := os.Stat(wantPath)
	if err != nil || info.Size() == 0 {
		t.Fatalf("created disk %q: info=%v err=%v", wantPath, info, err)
	}
	// Second call must succeed without recreating.
	if err := a.ensureDisk(&machine); err != nil {
		t.Fatalf("ensureDisk second call: %v", err)
	}
	// The resolved path must be persisted.
	reloaded, err := a.VMs()
	if err != nil {
		t.Fatalf("VMs reload: %v", err)
	}
	if len(reloaded) != 1 || reloaded[0].DiskPath != wantPath {
		t.Fatalf("persisted DiskPath = %+v, want %q", reloaded, wantPath)
	}
}

func TestEnsureUEFIDetectsShareFirmware(t *testing.T) {
	clearQEMUEnvironment(t)
	qemuDir := t.TempDir()
	share := filepath.Join(qemuDir, "share")
	if err := os.MkdirAll(share, 0o755); err != nil {
		t.Fatalf("MkdirAll share: %v", err)
	}
	codePath := filepath.Join(share, "edk2-x86_64-code.fd")
	varsTemplate := filepath.Join(share, "edk2-x86_64-vars.fd")
	if err := os.WriteFile(codePath, []byte("code"), 0o644); err != nil {
		t.Fatalf("WriteFile code: %v", err)
	}
	if err := os.WriteFile(varsTemplate, []byte("vars-template"), 0o644); err != nil {
		t.Fatalf("WriteFile vars: %v", err)
	}
	if err := os.WriteFile(filepath.Join(qemuDir, qemu.ExecutableName), []byte(""), 0o644); err != nil {
		t.Fatalf("WriteFile exe: %v", err)
	}
	t.Setenv("QEMU_PATH", qemuDir)

	root := t.TempDir()
	a, err := New(root)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := a.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer a.Stop()

	machine := vm.VM{VMID: 100, UEFI: true}
	code, vars := a.ensureUEFI(&machine)
	if code != codePath {
		t.Fatalf("code = %q, want %q", code, codePath)
	}
	wantVars := filepath.Join(root, "storage", "vm-100-vars.fd")
	if vars != wantVars {
		t.Fatalf("vars = %q, want %q", vars, wantVars)
	}
	data, err := os.ReadFile(vars)
	if err != nil || string(data) != "vars-template" {
		t.Fatalf("vars copy: data=%q err=%v", data, err)
	}
	// Existing vars must be reused untouched.
	if err := os.WriteFile(vars, []byte("user-modified"), 0o644); err != nil {
		t.Fatalf("WriteFile vars2: %v", err)
	}
	if _, varsAgain := a.ensureUEFI(&machine); varsAgain != vars {
		t.Fatalf("vars second call = %q, want %q", varsAgain, vars)
	}
	if data, _ := os.ReadFile(vars); string(data) != "user-modified" {
		t.Fatalf("vars overwritten: %q", data)
	}

	disabled := vm.VM{VMID: 101, UEFI: false}
	if code, vars := a.ensureUEFI(&disabled); code != "" || vars != "" {
		t.Fatalf("UEFI disabled: code=%q vars=%q, want empty", code, vars)
	}
}

func TestVMOpsBeforeStart(t *testing.T) {
	a, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := a.StartVM(100); err == nil {
		t.Fatal("StartVM before Start returned nil error")
	}
	if err := a.StopVM(100); err == nil {
		t.Fatal("StopVM before Start returned nil error")
	}
	if _, err := a.BuildVMCommand(100); err == nil {
		t.Fatal("BuildVMCommand before Start returned nil error")
	}
	if _, err := a.VMs(); err == nil {
		t.Fatal("VMs before Start returned nil error")
	}
}

func TestEnsureDiskExplicitExistingPathReused(t *testing.T) {
	clearQEMUEnvironment(t)
	root := t.TempDir()
	a, err := New(root)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := a.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer a.Stop()

	disk := filepath.Join(root, "custom.img")
	if err := os.WriteFile(disk, []byte("keep-me"), 0o644); err != nil {
		t.Fatalf("WriteFile disk: %v", err)
	}
	machine := vm.VM{VMID: 100, DiskPath: disk, DiskSizeGB: 5}
	if err := a.ensureDisk(&machine); err != nil {
		t.Fatalf("ensureDisk: %v", err)
	}
	data, err := os.ReadFile(disk)
	if err != nil || string(data) != "keep-me" {
		t.Fatalf("existing disk overwritten: data=%q err=%v", data, err)
	}
	if machine.DiskPath != disk {
		t.Fatalf("DiskPath changed to %q", machine.DiskPath)
	}
}

func TestEnsureDiskSizeZeroIsNoOp(t *testing.T) {
	clearQEMUEnvironment(t)
	root := t.TempDir()
	a, err := New(root)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := a.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer a.Stop()

	machine := vm.VM{VMID: 100}
	if err := a.ensureDisk(&machine); err != nil {
		t.Fatalf("ensureDisk size 0: %v", err)
	}
	if machine.DiskPath != "" {
		t.Fatalf("DiskPath = %q, want empty", machine.DiskPath)
	}
	if _, err := os.Stat(filepath.Join(root, "storage")); !os.IsNotExist(err) {
		t.Fatalf("storage dir created for size 0: err=%v", err)
	}
}

func TestEnsureUEFINoShareReturnsEmpty(t *testing.T) {
	clearQEMUEnvironment(t)
	a, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := a.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer a.Stop()

	machine := vm.VM{VMID: 100, UEFI: true}
	if code, vars := a.ensureUEFI(&machine); code != "" || vars != "" {
		t.Fatalf("no share: code=%q vars=%q, want empty", code, vars)
	}
}
