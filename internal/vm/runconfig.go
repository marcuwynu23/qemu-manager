package vm

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/marcuwynu23/qemu-manager/internal/qemu"
)

// RunConfig describes a QEMU invocation assembled from UI settings.
type RunConfig struct {
	Executable string
	Name       string
	SharePath  string // QEMU share directory passed as -L, when known
	Machine    string // empty defaults to q35
	CPUModel   string // empty omits -cpu
	Accel      string // empty omits -accel
	ISOPath    string
	// SeedISOPath is attached as a read-only cdrom for cloud-init
	// NoCloud (label cidata) or Fedora CoreOS ignition seeding.
	SeedISOPath string
	DiskPath    string
	MemoryMB    int
	CPUs        int
	// FirmwareCode and FirmwareVars are resolved pflash images. Empty
	// values boot in legacy BIOS mode.
	FirmwareCode string
	FirmwareVars string
	ExtraDrives  []Drive
	NICs         []NIC
	ExtraArgs    []string
}

// Command validates the configuration and builds a structured QEMU command.
func (c RunConfig) Command() (qemu.Command, error) {
	if strings.TrimSpace(c.Executable) == "" {
		return qemu.Command{}, fmt.Errorf("QEMU executable is not configured")
	}
	if err := ValidateResources(c.MemoryMB, c.CPUs); err != nil {
		return qemu.Command{}, err
	}
	if err := ValidateExtraArgs(c.ExtraArgs); err != nil {
		return qemu.Command{}, err
	}
	if err := ValidateExtraArgs([]string{c.Name, c.Machine, c.CPUModel, c.Accel, c.SharePath, c.FirmwareCode, c.FirmwareVars}); err != nil {
		return qemu.Command{}, fmt.Errorf("invalid setting: %w", err)
	}
	if strings.ContainsRune(c.Executable, 0) {
		return qemu.Command{}, fmt.Errorf("executable path contains a NUL byte")
	}

	args := []string{}
	if strings.TrimSpace(c.SharePath) != "" {
		args = append(args, "-L", c.SharePath)
	}
	if strings.TrimSpace(c.Name) != "" {
		args = append(args, "-name", c.Name)
	}
	machine := strings.TrimSpace(c.Machine)
	if machine == "" {
		machine = "q35"
	}
	args = append(args, "-machine", machine)
	if strings.TrimSpace(c.Accel) != "" {
		args = append(args, "-accel", c.Accel)
	}
	if strings.TrimSpace(c.CPUModel) != "" {
		args = append(args, "-cpu", c.CPUModel)
	}
	args = append(args, "-m", fmt.Sprintf("%dM", c.MemoryMB), "-smp", strconv.Itoa(c.CPUs))
	boot := "c"

	if c.FirmwareCode != "" {
		if err := requireFile(c.FirmwareCode); err != nil {
			return qemu.Command{}, fmt.Errorf("firmware code: %w", err)
		}
		args = append(args, "-drive", fmt.Sprintf("if=pflash,format=raw,unit=0,readonly=on,file=%s", c.FirmwareCode))
	}
	if c.FirmwareVars != "" {
		if err := requireFile(c.FirmwareVars); err != nil {
			return qemu.Command{}, fmt.Errorf("firmware vars: %w", err)
		}
		args = append(args, "-drive", fmt.Sprintf("if=pflash,format=raw,unit=1,file=%s", c.FirmwareVars))
	}

	if c.DiskPath != "" {
		if err := ValidateDisk(c.DiskPath); err != nil {
			return qemu.Command{}, fmt.Errorf("disk: %w", err)
		}
		if err := requireFile(c.DiskPath); err != nil {
			return qemu.Command{}, fmt.Errorf("disk: %w", err)
		}
		args = append(args, "-drive", fmt.Sprintf("file=%s,format=%s,if=virtio", c.DiskPath, diskFormat(c.DiskPath)))
	}

	if c.ISOPath != "" {
		if err := ValidateISO(c.ISOPath); err != nil {
			return qemu.Command{}, fmt.Errorf("iso: %w", err)
		}
		if err := requireFile(c.ISOPath); err != nil {
			return qemu.Command{}, fmt.Errorf("iso: %w", err)
		}
		args = append(args, "-drive", fmt.Sprintf("file=%s,media=cdrom,readonly=on", c.ISOPath))
		boot = "d"
	}

	if c.SeedISOPath != "" {
		if err := ValidateISO(c.SeedISOPath); err != nil {
			return qemu.Command{}, fmt.Errorf("seed iso: %w", err)
		}
		if err := requireFile(c.SeedISOPath); err != nil {
			return qemu.Command{}, fmt.Errorf("seed iso: %w", err)
		}
		args = append(args, "-drive", fmt.Sprintf("file=%s,media=cdrom,readonly=on", c.SeedISOPath))
	}

	for _, drive := range c.ExtraDrives {
		if err := ValidateDrive(drive); err != nil {
			return qemu.Command{}, err
		}
		if err := requireFile(drive.Path); err != nil {
			return qemu.Command{}, fmt.Errorf("extra drive: %w", err)
		}
		iface := drive.Interface
		if iface == "" {
			iface = "virtio"
		}
		format := drive.Format
		if format == "" {
			format = diskFormat(drive.Path)
		}
		driveArg := fmt.Sprintf("file=%s,if=%s,format=%s", drive.Path, iface, format)
		if drive.ReadOnly {
			driveArg += ",readonly=on"
		}
		args = append(args, "-drive", driveArg)
	}

	for _, nic := range c.NICs {
		if err := ValidateNIC(nic); err != nil {
			return qemu.Command{}, err
		}
		model := nic.Model
		if model == "" {
			model = "e1000"
		}
		nicArg := "user,model=" + model
		for _, fwd := range nic.HostForwards {
			nicArg += ",hostfwd=" + fwd
		}
		args = append(args, "-nic", nicArg)
	}

	args = append(args, "-boot", "order="+boot)
	args = append(args, c.ExtraArgs...)
	return qemu.NewCommand(c.Executable, args...), nil
}

func diskFormat(path string) string {
	if strings.EqualFold(filepath.Ext(path), ".qcow2") {
		return "qcow2"
	}
	return "raw"
}

func requireFile(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return fmt.Errorf("%q is a directory", path)
	}
	return nil
}
