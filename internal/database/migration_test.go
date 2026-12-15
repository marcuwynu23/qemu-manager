package database

import (
	"context"
	"testing"
)

func TestVersionAfterInitialize(t *testing.T) {
	db := newTestDB(t)
	version, err := db.Version(context.Background())
	if err != nil {
		t.Fatalf("Version: %v", err)
	}
	if version != schemaVersion {
		t.Fatalf("Version = %d, want %d", version, schemaVersion)
	}
}

func TestEnsureMigrationIsIdempotent(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		if err := db.ensureMigration(ctx); err != nil {
			t.Fatalf("ensureMigration call %d: %v", i+1, err)
		}
	}
	docs, err := db.FindAll(ctx, CollectionMigrations)
	if err != nil {
		t.Fatalf("FindAll: %v", err)
	}
	if len(docs) != 1 {
		t.Fatalf("migration documents = %d, want 1", len(docs))
	}
}

func TestVersionReadsNumericTypes(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	for _, value := range []any{int(2), int64(3), float64(4)} {
		if err := db.Insert(ctx, CollectionMigrations, map[string]any{"version": value}); err != nil {
			t.Fatalf("Insert %v: %v", value, err)
		}
	}
	version, err := db.Version(ctx)
	if err != nil {
		t.Fatalf("Version: %v", err)
	}
	if version != 4 {
		t.Fatalf("Version = %d, want 4", version)
	}
}

func TestNumberSchemaRejectsInt32(t *testing.T) {
	db := newTestDB(t)
	err := db.Insert(context.Background(), CollectionMigrations, map[string]any{"version": int32(2)})
	if err == nil {
		t.Fatal("int32 value passed a number schema, want validation error")
	}
}
