package vm

import (
	"encoding/json"
	"fmt"
	"strings"
)

// VM holds per-virtual-machine settings.
type VM struct {
	VMID        int
	Name        string
	QEMUPath    string
	ISOPath     string
	SeedISOPath string // cloud-init NoCloud seed ISO (volume label cidata) or Fedora CoreOS ignition seed ISO
	DiskPath    string
	DiskSizeGB  int
	MemoryMB    int
	CPUs        int
	Machine     string // QEMU machine type, e.g. q35; empty defaults to q35
	CPUModel    string // -cpu value, e.g. max; empty omits -cpu
	Accel       string // -accel value, e.g. tcg,thread=multi or whpx
	UEFI        bool   // use auto-detected edk2 pflash firmware when available
	ExtraDrives []Drive
	NICs        []NIC
	ExtraArgs   []string
}

// Validate checks user-provided VM settings.
func (v VM) Validate() error {
	if strings.TrimSpace(v.Name) == "" {
		return fmt.Errorf("name is required")
	}
	if strings.ContainsRune(v.QEMUPath, 0) {
		return fmt.Errorf("QEMU path contains a NUL byte")
	}
	if err := ValidateResources(v.MemoryMB, v.CPUs); err != nil {
		return err
	}
	if v.ISOPath != "" {
		if err := ValidateISO(v.ISOPath); err != nil {
			return fmt.Errorf("iso: %w", err)
		}
	}
	if v.SeedISOPath != "" {
		if err := ValidateISO(v.SeedISOPath); err != nil {
			return fmt.Errorf("seed iso: %w", err)
		}
	}
	if v.DiskPath != "" {
		if err := ValidateDisk(v.DiskPath); err != nil {
			return fmt.Errorf("disk: %w", err)
		}
	}
	if v.DiskSizeGB < 0 || v.DiskSizeGB > 1048576 {
		return fmt.Errorf("disk size must be between 0 and 1048576 GB")
	}
	for _, field := range []struct {
		name  string
		value string
	}{
		{"machine", v.Machine},
		{"cpu model", v.CPUModel},
		{"accel", v.Accel},
	} {
		if strings.ContainsAny(field.value, "\r\n") || strings.ContainsRune(field.value, 0) {
			return fmt.Errorf("%s contains a control character", field.name)
		}
	}
	for _, drive := range v.ExtraDrives {
		if err := ValidateDrive(drive); err != nil {
			return err
		}
	}
	for _, nic := range v.NICs {
		if err := ValidateNIC(nic); err != nil {
			return err
		}
	}
	return ValidateExtraArgs(v.ExtraArgs)
}

// RunConfig converts VM settings into a QEMU run configuration.
func (v VM) RunConfig() RunConfig {
	return RunConfig{
		Name:        v.Name,
		ISOPath:     v.ISOPath,
		SeedISOPath: v.SeedISOPath,
		DiskPath:    v.DiskPath,
		MemoryMB:    v.MemoryMB,
		CPUs:        v.CPUs,
		Machine:     v.Machine,
		CPUModel:    v.CPUModel,
		Accel:       v.Accel,
		ExtraDrives: append([]Drive(nil), v.ExtraDrives...),
		NICs:        append([]NIC(nil), v.NICs...),
		ExtraArgs:   append([]string(nil), v.ExtraArgs...),
	}
}

// Document converts the VM into a MingleDB document.
func (v VM) Document() map[string]any {
	return map[string]any{
		"vmid":          float64(v.VMID),
		"name":          v.Name,
		"qemu_path":     v.QEMUPath,
		"iso_path":      v.ISOPath,
		"seed_iso_path": v.SeedISOPath,
		"disk_path":     v.DiskPath,
		"disk_size_gb":  v.DiskSizeGB,
		"memory_mb":     v.MemoryMB,
		"cpus":          v.CPUs,
		"machine":       v.Machine,
		"cpu_model":     v.CPUModel,
		"accel":         v.Accel,
		"uefi":          v.UEFI,
		"extra_drives":  jsonString(v.ExtraDrives),
		"nics":          jsonString(v.NICs),
		"extra_args":    strings.Join(v.ExtraArgs, "\n"),
	}
}

func jsonString(value any) string {
	data, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	return string(data)
}

// DecodeVM converts a MingleDB document into a VM.
func DecodeVM(doc map[string]any) VM {
	v := VM{
		VMID:        intFrom(doc["vmid"]),
		Name:        stringFrom(doc["name"]),
		QEMUPath:    stringFrom(doc["qemu_path"]),
		ISOPath:     stringFrom(doc["iso_path"]),
		SeedISOPath: stringFrom(doc["seed_iso_path"]),
		DiskPath:    stringFrom(doc["disk_path"]),
		DiskSizeGB:  intFrom(doc["disk_size_gb"]),
		MemoryMB:    intFrom(doc["memory_mb"]),
		CPUs:        intFrom(doc["cpus"]),
		Machine:     stringFrom(doc["machine"]),
		CPUModel:    stringFrom(doc["cpu_model"]),
		Accel:       stringFrom(doc["accel"]),
		UEFI:        boolFrom(doc["uefi"]),
		ExtraDrives: decodeDrives(doc["extra_drives"]),
		NICs:        decodeNICs(doc["nics"]),
	}
	if raw := stringFrom(doc["extra_args"]); raw != "" {
		for _, line := range strings.Split(raw, "\n") {
			if line != "" {
				v.ExtraArgs = append(v.ExtraArgs, line)
			}
		}
	}
	return v
}

func stringFrom(value any) string {
	s, _ := value.(string)
	return s
}

func boolFrom(value any) bool {
	b, _ := value.(bool)
	return b
}

func decodeDrives(value any) []Drive {
	raw := stringFrom(value)
	if raw == "" {
		return nil
	}
	var drives []Drive
	if err := json.Unmarshal([]byte(raw), &drives); err != nil {
		return nil
	}
	return drives
}

func decodeNICs(value any) []NIC {
	raw := stringFrom(value)
	if raw == "" {
		return nil
	}
	var nics []NIC
	if err := json.Unmarshal([]byte(raw), &nics); err != nil {
		return nil
	}
	return nics
}

func intFrom(value any) int {
	switch v := value.(type) {
	case float64:
		return int(v)
	case int:
		return v
	case int32:
		return int(v)
	case int64:
		return int(v)
	default:
		return 0
	}
}
