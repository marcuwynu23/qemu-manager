package config

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marcuwynu23/qemu-manager/internal/database"
	"github.com/marcuwynu23/qemu-manager/internal/repository"
)

func newService(t *testing.T) *Service {
	t.Helper()
	db, err := database.Initialize(filepath.Join(t.TempDir(), "test.mgdb"), nil)
	if err != nil {
		t.Fatalf("Initialize: %v", err)
	}
	return NewService(repository.New(db, database.CollectionSettings))
}

func TestLoadReturnsDefaultsWhenEmpty(t *testing.T) {
	settings, err := newService(t).Load(context.Background())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if settings.QEMUPath != "" || settings.StoragePath != "storage" {
		t.Fatalf("Settings = %+v", settings)
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	svc := newService(t)
	want := Settings{QEMUPath: `C:\qemu`, StoragePath: `D:\storage`}
	if err := svc.Save(context.Background(), want); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := svc.Load(context.Background())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestSaveUpdatesExistingSettings(t *testing.T) {
	svc := newService(t)
	ctx := context.Background()
	for _, path := range []string{`C:\qemu-old`, `C:\qemu-new`} {
		if err := svc.Save(ctx, Settings{QEMUPath: path, StoragePath: "storage"}); err != nil {
			t.Fatalf("Save %q: %v", path, err)
		}
	}
	settings, err := svc.Load(ctx)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if settings.QEMUPath != `C:\qemu-new` {
		t.Fatalf("QEMUPath = %q", settings.QEMUPath)
	}
}

func TestSaveRejectsNULBytes(t *testing.T) {
	tests := []struct {
		name     string
		settings Settings
		wantErr  string
	}{
		{name: "qemu path", settings: Settings{QEMUPath: "a\x00b"}, wantErr: "QEMU path"},
		{name: "storage path", settings: Settings{StoragePath: "a\x00b"}, wantErr: "storage path"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := newService(t).Save(context.Background(), tt.settings)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %v, want error containing %q", err, tt.wantErr)
			}
		})
	}
}
