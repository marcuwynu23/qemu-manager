package vm

import (
	"fmt"
	"path/filepath"
	"strings"
)

// ValidateISO checks that path names an ISO image.
func ValidateISO(path string) error {
	return validateImagePath(path, ".iso")
}

// ValidateDisk checks that path names a supported disk image.
func ValidateDisk(path string) error {
	return validateImagePath(path, ".img", ".qcow2", ".raw")
}

func validateImagePath(path string, allowed ...string) error {
	if strings.ContainsRune(path, 0) {
		return fmt.Errorf("path contains a NUL byte")
	}
	if strings.TrimSpace(path) == "" {
		return fmt.Errorf("path is empty")
	}
	ext := strings.ToLower(filepath.Ext(path))
	for _, want := range allowed {
		if ext == want {
			return nil
		}
	}
	return fmt.Errorf("unsupported image type %q; want %s", ext, strings.Join(allowed, ", "))
}

// ValidateResources checks memory and CPU allocation.
func ValidateResources(memoryMB, cpus int) error {
	if memoryMB <= 0 {
		return fmt.Errorf("memory must be greater than zero")
	}
	if cpus <= 0 {
		return fmt.Errorf("CPU count must be greater than zero")
	}
	return nil
}

// ValidateExtraArgs rejects arguments that cannot be passed safely.
func ValidateExtraArgs(args []string) error {
	for _, arg := range args {
		if strings.ContainsRune(arg, 0) || strings.ContainsRune(arg, '\n') || strings.ContainsRune(arg, '\r') {
			return fmt.Errorf("argument contains a control character")
		}
	}
	return nil
}
