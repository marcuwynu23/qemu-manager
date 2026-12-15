package qemu

import (
	"os"
	"reflect"
	"testing"
)

func writeFile(path string) error {
	return os.WriteFile(path, []byte("invalid"), 0o755)
}

func TestNewCommandCopiesArguments(t *testing.T) {
	args := []string{"-m", "512"}
	cmd := NewCommand("qemu-system-x86_64.exe", args...)
	args[0] = "changed"
	if cmd.Arguments[0] != "-m" {
		t.Fatalf("Arguments = %v, want original values", cmd.Arguments)
	}
}

func TestCommandPartsAndString(t *testing.T) {
	cmd := NewCommand("qemu.exe", "-m", "512", "name with space")
	want := []string{"qemu.exe", "-m", "512", "name with space"}
	if !reflect.DeepEqual(cmd.Parts(), want) {
		t.Fatalf("Parts = %v, want %v", cmd.Parts(), want)
	}
	if got := cmd.String(); got != "qemu.exe -m 512 name with space" {
		t.Fatalf("String = %q", got)
	}
}

func TestCommandWithoutArguments(t *testing.T) {
	cmd := NewCommand("qemu-img.exe")
	if !reflect.DeepEqual(cmd.Parts(), []string{"qemu-img.exe"}) {
		t.Fatalf("Parts = %v", cmd.Parts())
	}
	if cmd.String() != "qemu-img.exe" {
		t.Fatalf("String = %q", cmd.String())
	}
}
