package vm

import (
	"fmt"
	"strconv"
	"strings"
)

// Drive describes one additional -drive entry beyond the primary disk
// and ISO images.
type Drive struct {
	Path      string
	Interface string // virtio, ide, scsi, sata
	Format    string // qcow2, raw; empty derives from the file extension
	ReadOnly  bool
}

// NIC describes one -nic user network adapter with optional port forwards.
type NIC struct {
	Model        string // e.g. e1000, virtio-net-pci; empty defaults to e1000
	HostForwards []string
}

// ValidateDrive checks a single extra drive entry.
func ValidateDrive(d Drive) error {
	if err := ValidateDisk(d.Path); err != nil {
		return fmt.Errorf("drive: %w", err)
	}
	switch d.Interface {
	case "", "virtio", "ide", "scsi", "sata":
	default:
		return fmt.Errorf("drive: unsupported interface %q (want virtio, ide, scsi or sata)", d.Interface)
	}
	switch strings.ToLower(d.Format) {
	case "", "qcow2", "raw", "vmdk":
	default:
		return fmt.Errorf("drive: unsupported format %q (want qcow2 or raw)", d.Format)
	}
	return nil
}

// ValidateNIC checks a single network adapter entry.
func ValidateNIC(n NIC) error {
	if strings.ContainsAny(n.Model, ", \t\r\n") || strings.ContainsRune(n.Model, 0) {
		return fmt.Errorf("nic: invalid model %q", n.Model)
	}
	for _, fwd := range n.HostForwards {
		if err := ValidateHostForward(fwd); err != nil {
			return fmt.Errorf("nic: %w", err)
		}
	}
	return nil
}

// ValidateHostForward checks one hostfwd rule such as
// "tcp:127.0.0.1:50000-:50000" or "udp::5353-:53".
func ValidateHostForward(fwd string) error {
	parts := strings.Split(fwd, ":")
	// proto:host:hostport-guest:guestport (host may be empty).
	if len(parts) != 4 {
		return fmt.Errorf("invalid port forward %q (want proto:host:port-:port)", fwd)
	}
	if parts[0] != "tcp" && parts[0] != "udp" {
		return fmt.Errorf("invalid port forward %q (protocol must be tcp or udp)", fwd)
	}
	if !validPortRange(parts[2]) || !validPortRange(parts[3]) {
		return fmt.Errorf("invalid port forward %q (ports must be numeric)", fwd)
	}
	return nil
}

func validPortRange(s string) bool {
	if s == "" || s == "-" {
		return false
	}
	for _, p := range strings.Split(s, "-") {
		if p == "" {
			continue
		}
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 || n > 65535 {
			return false
		}
	}
	return true
}
