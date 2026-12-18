package vm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func touch(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte("image"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	return path
}

func TestCommandWithISOAndQCOW2(t *testing.T) {
	iso := touch(t, "boot.iso")
	disk := touch(t, "disk.qcow2")
	cfg := RunConfig{
		Executable: `C:\qemu\qemu-system-x86_64.exe`,
		ISOPath:    iso,
		DiskPath:   disk,
		MemoryMB:   4096,
		CPUs:       4,
		ExtraArgs:  []string{"-accel", "whpx"},
	}
	command, err := cfg.Command()
	if err != nil {
		t.Fatalf("Command: %v", err)
	}
	args := command.Arguments
	for _, want := range []string{
		"-m", "4096M", "-smp", "4",
		"-drive", "file=" + disk + ",format=qcow2,if=virtio",
		"-drive", "file=" + iso + ",media=cdrom,readonly=on",
		"-boot", "order=d", "-accel", "whpx",
	} {
		found := false
		for _, arg := range args {
			if arg == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("args %v missing %q", args, want)
		}
	}
}

func TestCommandWithRawDiskOnly(t *testing.T) {
	disk := touch(t, "disk.img")
	command, err := (RunConfig{Executable: "qemu.exe", DiskPath: disk, MemoryMB: 1024, CPUs: 2}).Command()
	if err != nil {
		t.Fatalf("Command: %v", err)
	}
	joined := command.String()
	if !strings.Contains(joined, "format=raw") || !strings.Contains(joined, "order=c") {
		t.Fatalf("command = %q", joined)
	}
	if strings.Contains(joined, "cdrom") {
		t.Fatalf("unexpected cdrom argument in %q", joined)
	}
}

func TestCommandRejectsUnsupportedImage(t *testing.T) {
	bad := touch(t, "disk.txt")
	_, err := (RunConfig{Executable: "qemu.exe", DiskPath: bad, MemoryMB: 512, CPUs: 1}).Command()
	if err == nil || !strings.Contains(err.Error(), "unsupported image type") {
		t.Fatalf("error = %v, want unsupported image type", err)
	}
}

func TestCommandRequiresExistingFiles(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.iso")
	_, err := (RunConfig{Executable: "qemu.exe", ISOPath: missing, MemoryMB: 512, CPUs: 1}).Command()
	if err == nil {
		t.Fatal("Command accepted a missing ISO")
	}
}

func TestCommandValidatesInputs(t *testing.T) {
	tests := []struct {
		name string
		cfg  RunConfig
	}{
		{name: "missing executable", cfg: RunConfig{MemoryMB: 512, CPUs: 1}},
		{name: "zero memory", cfg: RunConfig{Executable: "qemu.exe", MemoryMB: 0, CPUs: 1}},
		{name: "zero cpus", cfg: RunConfig{Executable: "qemu.exe", MemoryMB: 512, CPUs: 0}},
		{name: "control character in arg", cfg: RunConfig{Executable: "qemu.exe", MemoryMB: 512, CPUs: 1, ExtraArgs: []string{"-x\ny"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := tt.cfg.Command(); err == nil {
				t.Fatal("Command returned nil error")
			}
		})
	}
}

func TestValidateImagePaths(t *testing.T) {
	if err := ValidateISO(`C:\boot.iso`); err != nil {
		t.Fatalf("ValidateISO: %v", err)
	}
	if err := ValidateISO(`C:\boot.img`); err == nil {
		t.Fatal("ValidateISO accepted .img")
	}
	for _, ext := range []string{".img", ".qcow2", ".raw"} {
		if err := ValidateDisk("disk" + ext); err != nil {
			t.Fatalf("ValidateDisk(%q): %v", ext, err)
		}
	}
	if err := ValidateDisk("boot.iso"); err == nil {
		t.Fatal("ValidateDisk accepted .iso")
	}
}

func TestCommandTalosLikeProfile(t *testing.T) {
	code := touch(t, "edk2-x86_64-code.fd")
	vars := touch(t, "vm-vars.fd")
	disk := touch(t, "talos-disk.qcow2")
	extra := touch(t, "data.qcow2")
	cfg := RunConfig{
		Executable:   `C:\Program Files\qemu\qemu-system-x86_64.exe`,
		Name:         "talos-node1",
		SharePath:    `C:\Program Files\qemu\share`,
		Machine:      "q35",
		Accel:        "tcg,thread=multi",
		CPUModel:     "max",
		MemoryMB:     6144,
		CPUs:         4,
		FirmwareCode: code,
		FirmwareVars: vars,
		DiskPath:     disk,
		ExtraDrives:  []Drive{{Path: extra, Interface: "virtio", Format: "qcow2"}},
		NICs: []NIC{{
			Model:        "e1000",
			HostForwards: []string{"tcp:127.0.0.1:50000-:50000", "tcp:127.0.0.1:6443-:6443"},
		}},
	}
	command, err := cfg.Command()
	if err != nil {
		t.Fatalf("Command: %v", err)
	}
	joined := command.String()
	for _, want := range []string{
		`-L C:\Program Files\qemu\share`,
		`-name talos-node1`,
		`-machine q35`,
		`-accel tcg,thread=multi`,
		`-cpu max`,
		`-m 6144M`,
		`-smp 4`,
		`-drive if=pflash,format=raw,unit=0,readonly=on,file=` + code,
		`-drive if=pflash,format=raw,unit=1,file=` + vars,
		`-drive file=` + disk + `,format=qcow2,if=virtio`,
		`-drive file=` + extra + `,if=virtio,format=qcow2`,
		`-nic user,model=e1000,hostfwd=tcp:127.0.0.1:50000-:50000,hostfwd=tcp:127.0.0.1:6443-:6443`,
		`-boot order=c`,
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("command %q missing %q", joined, want)
		}
	}
}

func TestCommandRejectsBadDriveAndNIC(t *testing.T) {
	disk := touch(t, "disk.qcow2")
	base := RunConfig{Executable: "qemu.exe", DiskPath: disk, MemoryMB: 1024, CPUs: 1}

	bad := base
	bad.ExtraDrives = []Drive{{Path: disk, Interface: "bogus"}}
	if _, err := bad.Command(); err == nil {
		t.Fatal("Command accepted bogus drive interface")
	}

	bad = base
	bad.NICs = []NIC{{Model: "e1000", HostForwards: []string{"tcp:99999-:80"}}}
	if _, err := bad.Command(); err == nil {
		t.Fatal("Command accepted invalid port forward")
	}
}

func TestCommandWithSeedISO(t *testing.T) {
	seed := touch(t, "seed.iso")
	disk := touch(t, "disk.qcow2")
	cfg := RunConfig{
		Executable:  `C:\qemu\qemu-system-x86_64.exe`,
		DiskPath:    disk,
		SeedISOPath: seed,
		MemoryMB:    2048,
		CPUs:        2,
	}
	command, err := cfg.Command()
	if err != nil {
		t.Fatalf("Command: %v", err)
	}
	args := command.Arguments
	foundDrive, foundBoot := false, false
	for i, arg := range args {
		if arg == "-drive" && i+1 < len(args) && args[i+1] == "file="+seed+",media=cdrom,readonly=on" {
			foundDrive = true
		}
		if arg == "-boot" && i+1 < len(args) && args[i+1] == "order=c" {
			foundBoot = true
		}
	}
	if !foundDrive {
		t.Errorf("args %v missing seed cdrom drive", args)
	}
	if !foundBoot {
		t.Errorf("args %v missing boot order=c (seed must not force cdrom boot)", args)
	}

	bad := cfg
	bad.SeedISOPath = `C:\seed.img`
	if _, err := bad.Command(); err == nil {
		t.Fatal("Command accepted non-ISO seed path")
	}
}

func TestCommandFirmwareRequiresExistingFiles(t *testing.T) {
	code := touch(t, "edk2-code.fd")
	base := RunConfig{Executable: "qemu.exe", MemoryMB: 1024, CPUs: 1, FirmwareCode: code}

	withMissingVars := base
	withMissingVars.FirmwareVars = filepath.Join(t.TempDir(), "missing-vars.fd")
	if _, err := withMissingVars.Command(); err == nil {
		t.Fatal("Command accepted missing firmware vars file")
	}

	withMissingCode := base
	withMissingCode.FirmwareCode = filepath.Join(t.TempDir(), "missing-code.fd")
	if _, err := withMissingCode.Command(); err == nil {
		t.Fatal("Command accepted missing firmware code file")
	}

	ok := base
	ok.FirmwareVars = touch(t, "vars.fd")
	if _, err := ok.Command(); err != nil {
		t.Fatalf("Command with existing firmware: %v", err)
	}
}

func TestCommandExtraDriveDefaultsAndReadOnly(t *testing.T) {
	extra := touch(t, "extra.img")
	cfg := RunConfig{
		Executable:  "qemu.exe",
		MemoryMB:    1024,
		CPUs:        1,
		ExtraDrives: []Drive{{Path: extra, ReadOnly: true}},
	}
	command, err := cfg.Command()
	if err != nil {
		t.Fatalf("Command: %v", err)
	}
	want := "file=" + extra + ",if=virtio,format=raw,readonly=on"
	args := command.Arguments
	found := false
	for i, arg := range args {
		if arg == "-drive" && i+1 < len(args) && args[i+1] == want {
			found = true
		}
	}
	if !found {
		t.Fatalf("args %v missing %q", args, want)
	}
}

func TestCommandNICDefaultModel(t *testing.T) {
	cfg := RunConfig{
		Executable: "qemu.exe",
		MemoryMB:   1024,
		CPUs:       1,
		NICs:       []NIC{{HostForwards: []string{"tcp::2222-:22"}}},
	}
	command, err := cfg.Command()
	if err != nil {
		t.Fatalf("Command: %v", err)
	}
	if got := command.String(); !strings.Contains(got, "-nic user,model=e1000,hostfwd=tcp::2222-:22") {
		t.Fatalf("command %q missing default-model NIC", got)
	}
}

func TestCommandSeedRequiresExistingFile(t *testing.T) {
	cfg := RunConfig{
		Executable:  "qemu.exe",
		MemoryMB:    1024,
		CPUs:        1,
		SeedISOPath: filepath.Join(t.TempDir(), "missing-seed.iso"),
	}
	if _, err := cfg.Command(); err == nil {
		t.Fatal("Command accepted missing seed ISO file")
	}
}

func TestCommandRequiresExecutable(t *testing.T) {
	if _, err := (RunConfig{MemoryMB: 1024, CPUs: 1}).Command(); err == nil {
		t.Fatal("Command accepted empty executable")
	}
}
