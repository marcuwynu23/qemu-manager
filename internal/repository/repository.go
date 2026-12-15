package repository

import "context"

const (
	CollectionVMs        = "vms"
	CollectionStorage    = "storage"
	CollectionNetworks   = "networks"
	CollectionISOs       = "isos"
	CollectionTemplates  = "templates"
	CollectionSnapshots  = "snapshots"
	CollectionTasks      = "tasks"
	CollectionSettings   = "settings"
	CollectionUsers      = "users"
	CollectionAuditLogs  = "audit_logs"
	CollectionMigrations = "migrations"
)

// Store is the minimal data-access surface required by repositories.
type Store interface {
	Insert(ctx context.Context, collection string, doc map[string]any) error
	FindAll(ctx context.Context, collection string) ([]map[string]any, error)
	Find(ctx context.Context, collection string, filter map[string]any) ([]map[string]any, error)
	FindOne(ctx context.Context, collection string, filter map[string]any) (map[string]any, error)
	UpdateOne(ctx context.Context, collection string, filter, update map[string]any) (bool, error)
	DeleteOne(ctx context.Context, collection string, filter map[string]any) (bool, error)
}

// DocumentRepository provides CRUD over a single collection.
type DocumentRepository interface {
	All(ctx context.Context) ([]map[string]any, error)
	Find(ctx context.Context, filter map[string]any) ([]map[string]any, error)
	One(ctx context.Context, filter map[string]any) (map[string]any, error)
	Insert(ctx context.Context, doc map[string]any) error
	Update(ctx context.Context, filter, update map[string]any) (bool, error)
	Delete(ctx context.Context, filter map[string]any) (bool, error)
}

type documentRepository struct {
	store      Store
	collection string
}

// New creates a repository backed by store for the given collection.
func New(store Store, collection string) DocumentRepository {
	return &documentRepository{store: store, collection: collection}
}

func (r *documentRepository) All(ctx context.Context) ([]map[string]any, error) {
	return r.store.FindAll(ctx, r.collection)
}

func (r *documentRepository) Find(ctx context.Context, filter map[string]any) ([]map[string]any, error) {
	return r.store.Find(ctx, r.collection, filter)
}

func (r *documentRepository) One(ctx context.Context, filter map[string]any) (map[string]any, error) {
	return r.store.FindOne(ctx, r.collection, filter)
}

func (r *documentRepository) Insert(ctx context.Context, doc map[string]any) error {
	return r.store.Insert(ctx, r.collection, doc)
}

func (r *documentRepository) Update(ctx context.Context, filter, update map[string]any) (bool, error) {
	return r.store.UpdateOne(ctx, r.collection, filter, update)
}

func (r *documentRepository) Delete(ctx context.Context, filter map[string]any) (bool, error) {
	return r.store.DeleteOne(ctx, r.collection, filter)
}

// Set holds the repository for every application collection.
type Set struct {
	VMs        DocumentRepository
	Storage    DocumentRepository
	Networks   DocumentRepository
	ISOs       DocumentRepository
	Templates  DocumentRepository
	Snapshots  DocumentRepository
	Tasks      DocumentRepository
	Settings   DocumentRepository
	Users      DocumentRepository
	AuditLogs  DocumentRepository
	Migrations DocumentRepository
}

// NewSet wires all repositories to the given store.
func NewSet(store Store) Set {
	return Set{
		VMs:        New(store, CollectionVMs),
		Storage:    New(store, CollectionStorage),
		Networks:   New(store, CollectionNetworks),
		ISOs:       New(store, CollectionISOs),
		Templates:  New(store, CollectionTemplates),
		Snapshots:  New(store, CollectionSnapshots),
		Tasks:      New(store, CollectionTasks),
		Settings:   New(store, CollectionSettings),
		Users:      New(store, CollectionUsers),
		AuditLogs:  New(store, CollectionAuditLogs),
		Migrations: New(store, CollectionMigrations),
	}
}
