package qemu

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// RequiredExecutables are the QEMU binaries expected for Windows.
var RequiredExecutables = []string{
	"qemu-system-x86_64.exe",
	"qemu-img.exe",
	"qemu-system-aarch64.exe",
	"qemu-nbd.exe",
	"qemu-io.exe",
}

// Discovery records where QEMU executables were found.
type Discovery struct {
	Directory string
	paths     map[string]string
}

// Discover searches configuredDir (if set), then appDir/qemu/bin, then appDir.
func Discover(appDir, configuredDir string) (*Discovery, error) {
	var dirs []string
	if configuredDir != "" {
		dirs = append(dirs, configuredDir)
	}
	dirs = append(dirs, filepath.Join(appDir, "qemu", "bin"), appDir)

	primary := dirs[0]
	if configuredDir == "" {
		primary = filepath.Join(appDir, "qemu", "bin")
	}

	paths := make(map[string]string, len(RequiredExecutables))
	for _, name := range RequiredExecutables {
		for _, dir := range dirs {
			path := filepath.Join(dir, name)
			info, err := os.Stat(path)
			if err == nil && !info.IsDir() {
				paths[name] = path
				break
			}
		}
	}
	return &Discovery{Directory: primary, paths: paths}, nil
}

// Found returns the names of discovered executables.
func (d *Discovery) Found() []string {
	names := make([]string, 0, len(d.paths))
	for name := range d.paths {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Missing returns the names of required but undiscovered executables.
func (d *Discovery) Missing() []string {
	var missing []string
	for _, name := range RequiredExecutables {
		if _, ok := d.paths[name]; !ok {
			missing = append(missing, name)
		}
	}
	return missing
}

// Path returns the full path for name.
func (d *Discovery) Path(name string) (string, bool) {
	path, ok := d.paths[name]
	return path, ok
}

// Version runs <executable> --version and returns its first output line.
func (d *Discovery) Version(ctx context.Context, name string) (string, error) {
	path, ok := d.Path(name)
	if !ok {
		return "", fmt.Errorf("%s not found", name)
	}
	out, err := exec.CommandContext(ctx, path, "--version").Output()
	if err != nil {
		return "", fmt.Errorf("%s --version: %w", name, err)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) == 0 {
		return "", fmt.Errorf("%s returned no version", name)
	}
	return strings.TrimSpace(lines[0]), nil
}
