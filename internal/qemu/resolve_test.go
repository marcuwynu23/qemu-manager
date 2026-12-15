package qemu

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func clearQEMUEnv(t *testing.T) {
	t.Helper()
	for _, name := range EnvironmentVariables {
		t.Setenv(name, "")
	}
	t.Setenv("QEMU_TEST_DIR", "")
}

func writeExecutable(t *testing.T, dir string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	path := filepath.Join(dir, ExecutableName)
	if err := os.WriteFile(path, []byte("fake"), 0o755); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	return path
}

func TestResolveFromConfiguredDirectory(t *testing.T) {
	clearQEMUEnv(t)
	t.Setenv("PATH", t.TempDir())
	want := writeExecutable(t, t.TempDir())

	resolved, err := ResolveExecutable(filepath.Dir(want), t.TempDir())
	if err != nil {
		t.Fatalf("ResolveExecutable: %v", err)
	}
	if resolved.Path != want || resolved.Source != SourceConfig {
		t.Fatalf("Resolved = %+v, want %q from config", resolved, want)
	}
}

func TestResolveFromConfiguredExecutable(t *testing.T) {
	clearQEMUEnv(t)
	t.Setenv("PATH", t.TempDir())
	want := writeExecutable(t, t.TempDir())

	resolved, err := ResolveExecutable(want, t.TempDir())
	if err != nil {
		t.Fatalf("ResolveExecutable: %v", err)
	}
	if resolved.Path != want || resolved.Source != SourceConfig {
		t.Fatalf("Resolved = %+v, want %q from config", resolved, want)
	}
}

func TestResolveFromEnvironment(t *testing.T) {
	clearQEMUEnv(t)
	t.Setenv("PATH", t.TempDir())
	want := writeExecutable(t, t.TempDir())
	t.Setenv("QEMU_PATH", want)

	resolved, err := ResolveExecutable("", t.TempDir())
	if err != nil {
		t.Fatalf("ResolveExecutable: %v", err)
	}
	if resolved.Path != want || resolved.Source != SourceEnvironment {
		t.Fatalf("Resolved = %+v, want %q from environment", resolved, want)
	}
}

func TestResolveFromPATH(t *testing.T) {
	clearQEMUEnv(t)
	dir := t.TempDir()
	want := writeExecutable(t, dir)
	t.Setenv("PATH", dir)

	resolved, err := ResolveExecutable("", t.TempDir())
	if err != nil {
		t.Fatalf("ResolveExecutable: %v", err)
	}
	if resolved.Path != want || resolved.Source != SourcePATH {
		t.Fatalf("Resolved = %+v, want %q from PATH", resolved, want)
	}
}

func TestResolveFromApplicationDirectory(t *testing.T) {
	clearQEMUEnv(t)
	t.Setenv("PATH", t.TempDir())
	appDir := t.TempDir()
	want := writeExecutable(t, filepath.Join(appDir, "qemu", "bin"))

	resolved, err := ResolveExecutable("", appDir)
	if err != nil {
		t.Fatalf("ResolveExecutable: %v", err)
	}
	if resolved.Path != want || resolved.Source != SourceApp {
		t.Fatalf("Resolved = %+v, want %q from app directory", resolved, want)
	}
}

func TestResolveExpandsPercentEnvironmentVariable(t *testing.T) {
	clearQEMUEnv(t)
	t.Setenv("PATH", t.TempDir())
	want := writeExecutable(t, t.TempDir())
	t.Setenv("QEMU_TEST_DIR", filepath.Dir(want))

	resolved, err := ResolveExecutable(`%QEMU_TEST_DIR%`, t.TempDir())
	if err != nil {
		t.Fatalf("ResolveExecutable: %v", err)
	}
	if resolved.Path != want {
		t.Fatalf("Resolved = %+v, want %q", resolved, want)
	}
}

func TestResolveAddsExeExtension(t *testing.T) {
	clearQEMUEnv(t)
	t.Setenv("PATH", t.TempDir())
	want := writeExecutable(t, t.TempDir())
	withoutExt := strings.TrimSuffix(want, ".exe")

	resolved, err := ResolveExecutable(withoutExt, t.TempDir())
	if err != nil {
		t.Fatalf("ResolveExecutable: %v", err)
	}
	if resolved.Path != want {
		t.Fatalf("Resolved = %+v, want %q", resolved, want)
	}
}

func TestResolveNotFound(t *testing.T) {
	clearQEMUEnv(t)
	t.Setenv("PATH", t.TempDir())
	if _, err := ResolveExecutable("", t.TempDir()); err == nil {
		t.Fatal("ResolveExecutable returned nil error with no QEMU present")
	}
}

func TestResolveRejectsNonExecutableExtension(t *testing.T) {
	clearQEMUEnv(t)
	t.Setenv("PATH", t.TempDir())
	path := filepath.Join(t.TempDir(), "qemu.txt")
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if _, err := ResolveExecutable(path, t.TempDir()); err == nil {
		t.Fatal("ResolveExecutable accepted a .txt file")
	}
}
