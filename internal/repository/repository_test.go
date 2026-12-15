package repository

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/marcuwynu23/qemu-manager/internal/database"
)

func newStore(t *testing.T) *database.Database {
	t.Helper()
	db, err := database.Initialize(filepath.Join(t.TempDir(), "test.mgdb"), nil)
	if err != nil {
		t.Fatalf("Initialize: %v", err)
	}
	return db
}

func TestDocumentRepositoryCRUD(t *testing.T) {
	repo := New(newStore(t), CollectionVMs)
	ctx := context.Background()
	doc := map[string]any{"vmid": float64(100), "name": "crud"}

	if err := repo.Insert(ctx, doc); err != nil {
		t.Fatalf("Insert: %v", err)
	}
	all, err := repo.All(ctx)
	if err != nil {
		t.Fatalf("All: %v", err)
	}
	if len(all) != 1 || all[0]["name"] != "crud" {
		t.Fatalf("All returned %v", all)
	}
	found, err := repo.Find(ctx, map[string]any{"name": "crud"})
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	if len(found) != 1 {
		t.Fatalf("Find returned %d docs, want 1", len(found))
	}
	one, err := repo.One(ctx, map[string]any{"vmid": float64(100)})
	if err != nil {
		t.Fatalf("One: %v", err)
	}
	if one == nil || one["name"] != "crud" {
		t.Fatalf("One returned %v", one)
	}
	updated, err := repo.Update(ctx, map[string]any{"vmid": float64(100)}, map[string]any{"name": "updated"})
	if err != nil || !updated {
		t.Fatalf("Update = (%v, %v), want (true, nil)", updated, err)
	}
	deleted, err := repo.Delete(ctx, map[string]any{"vmid": float64(100)})
	if err != nil || !deleted {
		t.Fatalf("Delete = (%v, %v), want (true, nil)", deleted, err)
	}
	all, err = repo.All(ctx)
	if err != nil {
		t.Fatalf("All after delete: %v", err)
	}
	if len(all) != 0 {
		t.Fatalf("All after delete returned %v", all)
	}
}

func TestNewSetWiresEveryCollection(t *testing.T) {
	store := newStore(t)
	set := NewSet(store)
	ctx := context.Background()

	docs := map[string]map[string]any{
		CollectionVMs:        {"vmid": float64(1), "name": "vm"},
		CollectionStorage:    {"id": "s1"},
		CollectionNetworks:   {"id": "n1"},
		CollectionISOs:       {"path": `C:\isos\test.iso`},
		CollectionTemplates:  {"id": "t1"},
		CollectionSnapshots:  {"id": "sn1"},
		CollectionTasks:      {"id": "task1"},
		CollectionSettings:   {"key": "k1"},
		CollectionUsers:      {"username": "u1"},
		CollectionAuditLogs:  {"id": "a1"},
		CollectionMigrations: {"version": float64(99)},
	}
	repos := map[string]DocumentRepository{
		CollectionVMs:        set.VMs,
		CollectionStorage:    set.Storage,
		CollectionNetworks:   set.Networks,
		CollectionISOs:       set.ISOs,
		CollectionTemplates:  set.Templates,
		CollectionSnapshots:  set.Snapshots,
		CollectionTasks:      set.Tasks,
		CollectionSettings:   set.Settings,
		CollectionUsers:      set.Users,
		CollectionAuditLogs:  set.AuditLogs,
		CollectionMigrations: set.Migrations,
	}
	for name, repo := range repos {
		if repo == nil {
			t.Fatalf("repository for %q is nil", name)
		}
		if err := repo.Insert(ctx, docs[name]); err != nil {
			t.Fatalf("Insert into %s: %v", name, err)
		}
	}
	for name, repo := range repos {
		all, err := repo.All(ctx)
		if err != nil {
			t.Fatalf("All from %s: %v", name, err)
		}
		want := 1
		if name == CollectionMigrations {
			want = 2
		}
		if len(all) != want {
			t.Errorf("%s has %d docs, want %d", name, len(all), want)
		}
	}
}

type fakeStore struct {
	ctx        context.Context
	collection string
	doc        map[string]any
	filter     map[string]any
	update     map[string]any
}

func (f *fakeStore) Insert(ctx context.Context, collection string, doc map[string]any) error {
	f.ctx, f.collection, f.doc = ctx, collection, doc
	return nil
}

func (f *fakeStore) FindAll(ctx context.Context, collection string) ([]map[string]any, error) {
	f.ctx, f.collection = ctx, collection
	return []map[string]any{{"id": "all"}}, nil
}

func (f *fakeStore) Find(ctx context.Context, collection string, filter map[string]any) ([]map[string]any, error) {
	f.ctx, f.collection, f.filter = ctx, collection, filter
	return []map[string]any{{"id": "find"}}, nil
}

func (f *fakeStore) FindOne(ctx context.Context, collection string, filter map[string]any) (map[string]any, error) {
	f.ctx, f.collection, f.filter = ctx, collection, filter
	return map[string]any{"id": "one"}, nil
}

func (f *fakeStore) UpdateOne(ctx context.Context, collection string, filter, update map[string]any) (bool, error) {
	f.ctx, f.collection, f.filter, f.update = ctx, collection, filter, update
	return true, nil
}

func (f *fakeStore) DeleteOne(ctx context.Context, collection string, filter map[string]any) (bool, error) {
	f.ctx, f.collection, f.filter = ctx, collection, filter
	return true, nil
}

func TestRepositoryDelegatesToStore(t *testing.T) {
	fake := &fakeStore{}
	repo := New(fake, CollectionTasks)
	ctx := context.WithValue(context.Background(), struct{}{}, "marker")

	doc := map[string]any{"id": "t1"}
	if err := repo.Insert(ctx, doc); err != nil {
		t.Fatalf("Insert: %v", err)
	}
	if fake.collection != CollectionTasks || !reflect.DeepEqual(fake.doc, doc) || fake.ctx != ctx {
		t.Fatalf("Insert forwarded %+v", fake)
	}

	if _, err := repo.All(ctx); err != nil {
		t.Fatalf("All: %v", err)
	}
	if fake.collection != CollectionTasks || fake.ctx != ctx {
		t.Fatalf("All forwarded %+v", fake)
	}

	filter := map[string]any{"id": "t1"}
	if _, err := repo.Find(ctx, filter); err != nil {
		t.Fatalf("Find: %v", err)
	}
	if !reflect.DeepEqual(fake.filter, filter) || fake.ctx != ctx {
		t.Fatalf("Find forwarded %+v", fake)
	}

	if _, err := repo.One(ctx, filter); err != nil {
		t.Fatalf("One: %v", err)
	}
	if !reflect.DeepEqual(fake.filter, filter) || fake.ctx != ctx {
		t.Fatalf("One forwarded %+v", fake)
	}

	update := map[string]any{"status": "done"}
	if ok, err := repo.Update(ctx, filter, update); err != nil || !ok {
		t.Fatalf("Update = (%v, %v)", ok, err)
	}
	if !reflect.DeepEqual(fake.update, update) || fake.ctx != ctx {
		t.Fatalf("Update forwarded %+v", fake)
	}

	if ok, err := repo.Delete(ctx, filter); err != nil || !ok {
		t.Fatalf("Delete = (%v, %v)", ok, err)
	}
	if !reflect.DeepEqual(fake.filter, filter) || fake.ctx != ctx {
		t.Fatalf("Delete forwarded %+v", fake)
	}
}

func TestRepositoryPropagatesStoreError(t *testing.T) {
	want := errors.New("store failed")
	store := &errorStore{err: want}
	if err := New(store, CollectionVMs).Insert(context.Background(), map[string]any{}); !errors.Is(err, want) {
		t.Fatalf("error = %v, want %v", err, want)
	}
}

type errorStore struct {
	err error
}

func (e *errorStore) Insert(context.Context, string, map[string]any) error { return e.err }
func (e *errorStore) FindAll(context.Context, string) ([]map[string]any, error) {
	return nil, e.err
}
func (e *errorStore) Find(context.Context, string, map[string]any) ([]map[string]any, error) {
	return nil, e.err
}
func (e *errorStore) FindOne(context.Context, string, map[string]any) (map[string]any, error) {
	return nil, e.err
}
func (e *errorStore) UpdateOne(context.Context, string, map[string]any, map[string]any) (bool, error) {
	return false, e.err
}
func (e *errorStore) DeleteOne(context.Context, string, map[string]any) (bool, error) {
	return false, e.err
}
