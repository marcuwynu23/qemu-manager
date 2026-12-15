package qemu

import (
	"context"
	"fmt"
	"sort"
)

// Capabilities records version information for discovered executables.
type Capabilities struct {
	Versions map[string]string
}

// Inspect collects version strings for all discovered executables.
func Inspect(ctx context.Context, discovery *Discovery) (Capabilities, error) {
	caps := Capabilities{Versions: make(map[string]string)}
	for _, name := range discovery.Found() {
		version, err := discovery.Version(ctx, name)
		if err != nil {
			return caps, fmt.Errorf("inspect %s: %w", name, err)
		}
		caps.Versions[name] = version
	}
	return caps, nil
}

// Executables returns the sorted names of inspected executables.
func (c Capabilities) Executables() []string {
	names := make([]string, 0, len(c.Versions))
	for name := range c.Versions {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
