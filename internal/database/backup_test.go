package database

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBackupCreatesExactCopy(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	if err := db.Insert(ctx, CollectionVMs, vmDoc(100, "backed-up")); err != nil {
		t.Fatalf("Insert: %v", err)
	}
	original, err := os.ReadFile(db.Path())
	if err != nil {
		t.Fatalf("read original: %v", err)
	}
	destDir := filepath.Join(t.TempDir(), "backups")
	backupPath, err := db.Backup(ctx, destDir)
	if err != nil {
		t.Fatalf("Backup: %v", err)
	}
	if filepath.Dir(backupPath) != destDir {
		t.Fatalf("backup path %q not in %q", backupPath, destDir)
	}
	if !strings.HasSuffix(backupPath, ".mgdb") {
		t.Fatalf("backup path %q has wrong extension", backupPath)
	}
	copyBytes, err := os.ReadFile(backupPath)
	if err != nil {
		t.Fatalf("read backup: %v", err)
	}
	if !bytes.Equal(original, copyBytes) {
		t.Fatal("backup differs from original database")
	}
	if !bytes.HasPrefix(copyBytes, []byte(fileHeader)) {
		t.Fatal("backup has invalid header")
	}
}

func TestBackupCanceledContext(t *testing.T) {
	db := newTestDB(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := db.Backup(ctx, t.TempDir()); err == nil {
		t.Fatal("Backup with canceled context returned nil error")
	}
}

func TestBackupMissingSource(t *testing.T) {
	db := &Database{path: filepath.Join(t.TempDir(), "missing.mgdb")}
	if _, err := db.Backup(context.Background(), t.TempDir()); err == nil {
		t.Fatal("Backup with missing source returned nil error")
	}
}

func TestBackupFailsWhenDestinationIsFile(t *testing.T) {
	db := newTestDB(t)
	dest := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(dest, []byte("x"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if _, err := db.Backup(context.Background(), dest); err == nil {
		t.Fatal("Backup with a file as destination returned nil error")
	}
}

func TestVerifyCanceledContext(t *testing.T) {
	db := newTestDB(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := db.Verify(ctx); err == nil {
		t.Fatal("Verify with canceled context returned nil error")
	}
}

func TestVerifyCountsCollections(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	if err := db.Insert(ctx, CollectionVMs, vmDoc(100, "counted")); err != nil {
		t.Fatalf("Insert: %v", err)
	}
	counts, err := db.Verify(ctx)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if counts[CollectionMigrations] != 1 {
		t.Fatalf("migrations count = %d, want 1", counts[CollectionMigrations])
	}
	if counts[CollectionVMs] != 1 {
		t.Fatalf("vms count = %d, want 1", counts[CollectionVMs])
	}
	if counts[CollectionStorage] != 0 {
		t.Fatalf("storage count = %d, want 0", counts[CollectionStorage])
	}
}

func TestVerifyRejectsInvalidHeader(t *testing.T) {
	path := filepath.Join(t.TempDir(), "corrupt.mgdb")
	if err := os.WriteFile(path, []byte("not-a-mingle-db"), 0o644); err != nil {
		t.Fatalf("write corrupt file: %v", err)
	}
	db := &Database{path: path}
	if _, err := db.Verify(context.Background()); err == nil || !strings.Contains(err.Error(), "invalid database header") {
		t.Fatalf("error = %v, want invalid header error", err)
	}
}
