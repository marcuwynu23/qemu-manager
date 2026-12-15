package qemu

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

const ExecutableName = "qemu-system-x86_64.exe"

var EnvironmentVariables = []string{"QEMU_PATH", "QEMU_DIR", "QEMU_SYSTEM_X86_64"}

var percentVariable = regexp.MustCompile(`%([A-Za-z_][A-Za-z0-9_]*)%`)

// Source identifies where the QEMU executable was resolved from.
type Source string

const (
	SourceConfig      Source = "configuration"
	SourceEnvironment Source = "environment"
	SourcePATH        Source = "PATH"
	SourceApp         Source = "application directory"
)

// Resolved describes a located QEMU executable and its origin.
type Resolved struct {
	Path   string
	Source Source
}

// ResolveExecutable locates QEMU using configuration, environment variables,
// PATH, then the application directory.
func ResolveExecutable(configured, appDir string) (Resolved, error) {
	type candidate struct {
		value  string
		source Source
	}
	var candidates []candidate
	if strings.TrimSpace(configured) != "" {
		candidates = append(candidates, candidate{configured, SourceConfig})
	}
	for _, name := range EnvironmentVariables {
		if value := os.Getenv(name); strings.TrimSpace(value) != "" {
			candidates = append(candidates, candidate{value, SourceEnvironment})
		}
	}
	if path, err := exec.LookPath(ExecutableName); err == nil {
		candidates = append(candidates, candidate{path, SourcePATH})
	}
	candidates = append(candidates,
		candidate{filepath.Join(appDir, "qemu", "bin"), SourceApp},
		candidate{filepath.Join(appDir, "qemu"), SourceApp},
		candidate{appDir, SourceApp},
	)

	for _, item := range candidates {
		path, err := normalizeExecutable(item.value, appDir)
		if err != nil {
			continue
		}
		info, err := os.Stat(path)
		if err == nil && !info.IsDir() {
			return Resolved{Path: path, Source: item.source}, nil
		}
	}
	return Resolved{}, fmt.Errorf("%s not found; set a path in Settings or one of %s", ExecutableName, strings.Join(EnvironmentVariables, ", "))
}

func normalizeExecutable(value, appDir string) (string, error) {
	expanded := os.ExpandEnv(percentVariable.ReplaceAllStringFunc(value, func(match string) string {
		name := match[1 : len(match)-1]
		if env := os.Getenv(name); env != "" {
			return env
		}
		return match
	}))
	if strings.TrimSpace(expanded) == "" {
		return "", fmt.Errorf("empty path")
	}
	path := expanded
	if !filepath.IsAbs(path) {
		path = filepath.Join(appDir, path)
	}
	path = filepath.Clean(path)
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		return filepath.Join(path, ExecutableName), nil
	}
	switch ext := filepath.Ext(path); {
	case strings.EqualFold(ext, ".exe"):
		return path, nil
	case ext == "":
		return path + ".exe", nil
	default:
		return "", fmt.Errorf("path %q is not an executable", path)
	}
}
