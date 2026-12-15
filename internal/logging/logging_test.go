package logging

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func readLogLines(t *testing.T, path string) []map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	var lines []map[string]any
	offset := 0
	for offset < len(data) {
		end := offset
		for end < len(data) && data[end] != '\n' {
			end++
		}
		if end > offset {
			var entry map[string]any
			if err := json.Unmarshal(data[offset:end], &entry); err != nil {
				t.Fatalf("invalid JSON log line %q: %v", data[offset:end], err)
			}
			lines = append(lines, entry)
		}
		offset = end + 1
	}
	return lines
}

func TestNewWritesStructuredLog(t *testing.T) {
	dir := t.TempDir()
	logger, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	logger.Slog().Info("logged message", "key", "value")
	if err := logger.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	lines := readLogLines(t, filepath.Join(dir, "qemu-manager.log"))
	if len(lines) != 1 {
		t.Fatalf("log lines = %d, want 1", len(lines))
	}
	if lines[0]["msg"] != "logged message" || lines[0]["key"] != "value" {
		t.Fatalf("log entry = %v", lines[0])
	}
}

func TestNewAppendsToExistingLog(t *testing.T) {
	dir := t.TempDir()
	first, err := New(dir)
	if err != nil {
		t.Fatalf("first New: %v", err)
	}
	first.Slog().Info("first")
	if err := first.Close(); err != nil {
		t.Fatalf("first Close: %v", err)
	}
	second, err := New(dir)
	if err != nil {
		t.Fatalf("second New: %v", err)
	}
	second.Slog().Info("second")
	if err := second.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}

	lines := readLogLines(t, filepath.Join(dir, "qemu-manager.log"))
	if len(lines) != 2 || lines[0]["msg"] != "first" || lines[1]["msg"] != "second" {
		t.Fatalf("log lines = %v, want first then second", lines)
	}
}

func TestNewFailsWhenDirectoryIsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if _, err := New(path); err == nil {
		t.Fatal("New with a file as directory returned nil error")
	}
}

func TestNewFailsWhenLogFileIsDirectory(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "qemu-manager.log"), 0o755); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	if _, err := New(dir); err == nil {
		t.Fatal("New with a directory at the log file path returned nil error")
	}
}

func TestCloseWithoutFile(t *testing.T) {
	if err := (&Logger{}).Close(); err != nil {
		t.Fatalf("Close = %v, want nil", err)
	}
}
