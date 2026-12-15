package database

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func newTestDB(t *testing.T) *Database {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.mgdb")
	db, err := Initialize(path, nil)
	if err != nil {
		t.Fatalf("Initialize: %v", err)
	}
	return db
}

func vmDoc(id float64, name string) map[string]any {
	return map[string]any{"vmid": id, "name": name}
}

func TestInitializeCreatesDatabaseFile(t *testing.T) {
	db := newTestDB(t)
	if !filepath.IsAbs(db.Path()) {
		t.Fatalf("Path() = %q, want absolute path", db.Path())
	}
	info, err := os.Stat(db.Path())
	if err != nil {
		t.Fatalf("database file missing: %v", err)
	}
	if info.Size() == 0 {
		t.Fatal("database file is empty")
	}
}

func TestInsertAndFindAll(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	if err := db.Insert(ctx, CollectionVMs, vmDoc(100, "vm-one")); err != nil {
		t.Fatalf("Insert: %v", err)
	}
	if err := db.Insert(ctx, CollectionVMs, vmDoc(101, "vm-two")); err != nil {
		t.Fatalf("Insert: %v", err)
	}
	docs, err := db.FindAll(ctx, CollectionVMs)
	if err != nil {
		t.Fatalf("FindAll: %v", err)
	}
	if len(docs) != 2 {
		t.Fatalf("FindAll returned %d docs, want 2", len(docs))
	}
	seen := map[string]bool{}
	for _, doc := range docs {
		name, ok := doc["name"].(string)
		if !ok {
			t.Fatalf("name has type %T, want string", doc["name"])
		}
		seen[name] = true
	}
	if !seen["vm-one"] || !seen["vm-two"] {
		t.Fatalf("unexpected documents: %v", seen)
	}
}

func TestFindAndFindOne(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	for _, doc := range []map[string]any{vmDoc(100, "alpha"), vmDoc(101, "beta")} {
		if err := db.Insert(ctx, CollectionVMs, doc); err != nil {
			t.Fatalf("Insert: %v", err)
		}
	}
	docs, err := db.Find(ctx, CollectionVMs, map[string]any{"vmid": float64(101)})
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	if len(docs) != 1 || docs[0]["name"] != "beta" {
		t.Fatalf("Find returned %v, want one beta document", docs)
	}
	doc, err := db.FindOne(ctx, CollectionVMs, map[string]any{"name": "alpha"})
	if err != nil {
		t.Fatalf("FindOne: %v", err)
	}
	if doc == nil || doc["vmid"] != float64(100) {
		t.Fatalf("FindOne returned %v, want vmid 100", doc)
	}
	missing, err := db.FindOne(ctx, CollectionVMs, map[string]any{"name": "ghost"})
	if err != nil {
		t.Fatalf("FindOne missing: %v", err)
	}
	if missing != nil {
		t.Fatalf("FindOne missing returned %v, want nil", missing)
	}
}

func TestUpdateOne(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	if err := db.Insert(ctx, CollectionVMs, vmDoc(100, "old")); err != nil {
		t.Fatalf("Insert: %v", err)
	}
	updated, err := db.UpdateOne(ctx, CollectionVMs, map[string]any{"vmid": float64(100)}, map[string]any{"name": "new"})
	if err != nil {
		t.Fatalf("UpdateOne: %v", err)
	}
	if !updated {
		t.Fatal("UpdateOne reported no update")
	}
	docs, err := db.FindAll(ctx, CollectionVMs)
	if err != nil {
		t.Fatalf("FindAll: %v", err)
	}
	if len(docs) != 1 || docs[0]["name"] != "new" {
		t.Fatalf("documents after update: %v", docs)
	}
	updated, err = db.UpdateOne(ctx, CollectionVMs, map[string]any{"vmid": float64(999)}, map[string]any{"name": "unused"})
	if err != nil || updated {
		t.Fatalf("UpdateOne no-match = (%v, %v), want (false, nil)", updated, err)
	}
}

func TestDeleteOne(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	if err := db.Insert(ctx, CollectionVMs, vmDoc(100, "gone")); err != nil {
		t.Fatalf("Insert: %v", err)
	}
	deleted, err := db.DeleteOne(ctx, CollectionVMs, map[string]any{"vmid": float64(100)})
	if err != nil {
		t.Fatalf("DeleteOne: %v", err)
	}
	if !deleted {
		t.Fatal("DeleteOne reported no deletion")
	}
	docs, err := db.FindAll(ctx, CollectionVMs)
	if err != nil {
		t.Fatalf("FindAll: %v", err)
	}
	if len(docs) != 0 {
		t.Fatalf("documents after delete: %v", docs)
	}
	deleted, err = db.DeleteOne(ctx, CollectionVMs, map[string]any{"vmid": float64(100)})
	if err != nil || deleted {
		t.Fatalf("DeleteOne no-match = (%v, %v), want (false, nil)", deleted, err)
	}
}

func TestContextCancellation(t *testing.T) {
	db := newTestDB(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	checks := map[string]func() error{
		"Insert":  func() error { return db.Insert(ctx, CollectionVMs, vmDoc(100, "x")) },
		"FindAll": func() error { _, err := db.FindAll(ctx, CollectionVMs); return err },
		"Find":    func() error { _, err := db.Find(ctx, CollectionVMs, map[string]any{}); return err },
		"FindOne": func() error { _, err := db.FindOne(ctx, CollectionVMs, map[string]any{}); return err },
		"UpdateOne": func() error {
			_, err := db.UpdateOne(ctx, CollectionVMs, map[string]any{}, map[string]any{})
			return err
		},
		"DeleteOne": func() error { _, err := db.DeleteOne(ctx, CollectionVMs, map[string]any{}); return err },
		"Collections": func() error {
			_, err := db.Collections(ctx)
			return err
		},
	}
	for name, check := range checks {
		t.Run(name, func(t *testing.T) {
			if err := check(); !errors.Is(err, context.Canceled) {
				t.Fatalf("error = %v, want context.Canceled", err)
			}
		})
	}
}

func TestSchemaValidation(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()

	t.Run("missing required field", func(t *testing.T) {
		err := db.Insert(ctx, CollectionVMs, map[string]any{"name": "no vmid"})
		if err == nil || !strings.Contains(err.Error(), "required") {
			t.Fatalf("error = %v, want required-field error", err)
		}
	})
	t.Run("wrong field type", func(t *testing.T) {
		err := db.Insert(ctx, CollectionVMs, map[string]any{"vmid": "one hundred", "name": "bad"})
		if err == nil || !strings.Contains(err.Error(), "must be number") {
			t.Fatalf("error = %v, want type error", err)
		}
	})
	t.Run("unique conflict", func(t *testing.T) {
		if err := db.Insert(ctx, CollectionVMs, vmDoc(100, "first")); err != nil {
			t.Fatalf("first Insert: %v", err)
		}
		err := db.Insert(ctx, CollectionVMs, vmDoc(100, "duplicate"))
		if err == nil || !strings.Contains(err.Error(), "duplicate") {
			t.Fatalf("error = %v, want duplicate error", err)
		}
	})
}

func TestConcurrentWrites(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	const count = 24

	var wg sync.WaitGroup
	errs := make(chan error, count)
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs <- db.Insert(ctx, CollectionAuditLogs, map[string]any{"id": fmt.Sprintf("audit-%02d", i)})
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent Insert: %v", err)
		}
	}
	docs, err := db.FindAll(ctx, CollectionAuditLogs)
	if err != nil {
		t.Fatalf("FindAll: %v", err)
	}
	if len(docs) != count {
		t.Fatalf("stored %d docs, want %d", len(docs), count)
	}
}

func TestCollections(t *testing.T) {
	db := newTestDB(t)
	names, err := db.Collections(context.Background())
	if err != nil {
		t.Fatalf("Collections: %v", err)
	}
	want := []string{
		CollectionVMs, CollectionStorage, CollectionNetworks, CollectionISOs,
		CollectionTemplates, CollectionSnapshots, CollectionTasks, CollectionSettings,
		CollectionUsers, CollectionAuditLogs, CollectionMigrations,
	}
	set := make(map[string]bool, len(names))
	for _, name := range names {
		set[name] = true
	}
	for _, name := range want {
		if !set[name] {
			t.Errorf("collection %q missing from %v", name, names)
		}
	}
}
