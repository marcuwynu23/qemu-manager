package qemu

import (
	"context"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestInspect(t *testing.T) {
	name := "qemu-img.exe"
	discovery := &Discovery{paths: map[string]string{name: testExecutable(t)}}
	caps, err := Inspect(context.Background(), discovery)
	if err != nil {
		t.Fatalf("Inspect: %v", err)
	}
	if caps.Versions[name] != "QEMU emulator version 9.0.0" {
		t.Fatalf("Versions = %v", caps.Versions)
	}
	if !reflect.DeepEqual(caps.Executables(), []string{name}) {
		t.Fatalf("Executables = %v", caps.Executables())
	}
}

func TestInspectNoExecutables(t *testing.T) {
	caps, err := Inspect(context.Background(), &Discovery{paths: map[string]string{}})
	if err != nil {
		t.Fatalf("Inspect: %v", err)
	}
	if len(caps.Versions) != 0 || len(caps.Executables()) != 0 {
		t.Fatalf("caps = %+v, want empty", caps)
	}
}

func TestInspectError(t *testing.T) {
	name := "qemu-img.exe"
	path := filepath.Join(t.TempDir(), name)
	if err := writeFile(path); err != nil {
		t.Fatalf("write: %v", err)
	}
	discovery := &Discovery{paths: map[string]string{name: path}}
	if _, err := Inspect(context.Background(), discovery); err == nil || !strings.Contains(err.Error(), "inspect") {
		t.Fatalf("error = %v, want inspect error", err)
	}
}

func TestExecutablesSorted(t *testing.T) {
	caps := Capabilities{Versions: map[string]string{"z.exe": "1", "a.exe": "2", "m.exe": "3"}}
	want := []string{"a.exe", "m.exe", "z.exe"}
	if !reflect.DeepEqual(caps.Executables(), want) {
		t.Fatalf("Executables = %v, want %v", caps.Executables(), want)
	}
}
