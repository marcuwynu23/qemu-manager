package qemu

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-version") {
		fmt.Println("QEMU emulator version 9.0.0")
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func writeFakeExecutable(t *testing.T, dir, name string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(path, []byte("fake executable"), 0o755); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	return path
}

func allRequiredIn(t *testing.T, dir string) map[string]string {
	t.Helper()
	paths := make(map[string]string, len(RequiredExecutables))
	for _, name := range RequiredExecutables {
		paths[name] = writeFakeExecutable(t, dir, name)
	}
	return paths
}

func TestDiscoverFindsAllInAppDir(t *testing.T) {
	appDir := t.TempDir()
	allRequiredIn(t, filepath.Join(appDir, "qemu", "bin"))

	discovery, err := Discover(appDir, "")
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	want := append([]string(nil), RequiredExecutables...)
	sort.Strings(want)
	if !reflect.DeepEqual(discovery.Found(), want) {
		t.Fatalf("Found = %v, want %v", discovery.Found(), want)
	}
	if len(discovery.Missing()) != 0 {
		t.Fatalf("Missing = %v, want none", discovery.Missing())
	}
	if discovery.Directory != filepath.Join(appDir, "qemu", "bin") {
		t.Fatalf("Directory = %q", discovery.Directory)
	}
	for _, name := range RequiredExecutables {
		path, ok := discovery.Path(name)
		if !ok {
			t.Fatalf("Path(%q) not found", name)
		}
		if filepath.Dir(path) != filepath.Join(appDir, "qemu", "bin") {
			t.Fatalf("Path(%q) = %q", name, path)
		}
	}
}

func TestDiscoverConfiguredDirTakesPrecedence(t *testing.T) {
	appDir := t.TempDir()
	configured := t.TempDir()
	name := "qemu-img.exe"
	configuredPath := writeFakeExecutable(t, configured, name)
	writeFakeExecutable(t, filepath.Join(appDir, "qemu", "bin"), name)

	discovery, err := Discover(appDir, configured)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	path, ok := discovery.Path(name)
	if !ok || path != configuredPath {
		t.Fatalf("Path = %q, want %q", path, configuredPath)
	}
	if discovery.Directory != configured {
		t.Fatalf("Directory = %q, want %q", discovery.Directory, configured)
	}
}

func TestDiscoverFallsBackToAppDir(t *testing.T) {
	appDir := t.TempDir()
	name := "qemu-io.exe"
	path := writeFakeExecutable(t, appDir, name)

	discovery, err := Discover(appDir, "")
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	got, ok := discovery.Path(name)
	if !ok || got != path {
		t.Fatalf("Path = %q, want %q", got, path)
	}
	if discovery.Directory != filepath.Join(appDir, "qemu", "bin") {
		t.Fatalf("Directory = %q", discovery.Directory)
	}
}

func TestDiscoverIgnoresDirectories(t *testing.T) {
	appDir := t.TempDir()
	name := "qemu-img.exe"
	if err := os.MkdirAll(filepath.Join(appDir, name), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	discovery, err := Discover(appDir, "")
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if _, ok := discovery.Path(name); ok {
		t.Fatal("directory was treated as an executable")
	}
	missing := discovery.Missing()
	if len(missing) != len(RequiredExecutables) {
		t.Fatalf("Missing = %v, want all required", missing)
	}
}

func TestDiscoverMissingAll(t *testing.T) {
	discovery, err := Discover(t.TempDir(), "")
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(discovery.Found()) != 0 {
		t.Fatalf("Found = %v, want none", discovery.Found())
	}
	if !reflect.DeepEqual(discovery.Missing(), RequiredExecutables) {
		t.Fatalf("Missing = %v, want %v", discovery.Missing(), RequiredExecutables)
	}
}

func testExecutable(t *testing.T) string {
	t.Helper()
	path, err := os.Executable()
	if err != nil {
		t.Fatalf("Executable: %v", err)
	}
	return path
}

func TestVersion(t *testing.T) {
	name := "qemu-img.exe"
	discovery := &Discovery{paths: map[string]string{name: testExecutable(t)}}
	version, err := discovery.Version(context.Background(), name)
	if err != nil {
		t.Fatalf("Version: %v", err)
	}
	if version != "QEMU emulator version 9.0.0" {
		t.Fatalf("Version = %q", version)
	}
}

func TestVersionMissingExecutable(t *testing.T) {
	discovery := &Discovery{paths: map[string]string{}}
	if _, err := discovery.Version(context.Background(), "qemu-img.exe"); err == nil {
		t.Fatal("Version with missing executable returned nil error")
	}
}

func TestVersionCanceledContext(t *testing.T) {
	name := "qemu-img.exe"
	discovery := &Discovery{paths: map[string]string{name: testExecutable(t)}}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := discovery.Version(ctx, name)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}

func TestVersionInvalidExecutable(t *testing.T) {
	name := "qemu-img.exe"
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte("not an executable"), 0o755); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	discovery := &Discovery{paths: map[string]string{name: path}}
	if _, err := discovery.Version(context.Background(), name); err == nil {
		t.Fatal("Version with invalid executable returned nil error")
	}
}
