package database

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/mingledb/gomingleDB"
)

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

// Database wraps MingleDB with a centralized write lock. Writes are serialized
// until MingleDB's cross-process locking and durability guarantees are verified.
type Database struct {
	handle *gomingleDB.MingleDB
	writes sync.Mutex
	logger *slog.Logger
	path   string
}

// Path returns the backing .mgdb file path.
func (d *Database) Path() string {
	return d.path
}

// Insert adds a document to a collection.
func (d *Database) Insert(ctx context.Context, collection string, doc map[string]any) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	d.writes.Lock()
	defer d.writes.Unlock()
	if err := d.handle.InsertOne(collection, doc); err != nil {
		return fmt.Errorf("insert into %s: %w", collection, err)
	}
	return nil
}

// FindAll returns every document in a collection.
func (d *Database) FindAll(ctx context.Context, collection string) ([]map[string]any, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	docs, err := d.handle.FindAll(collection)
	if err != nil {
		return nil, fmt.Errorf("find all in %s: %w", collection, err)
	}
	return docs, nil
}

// Find returns documents matching filter.
func (d *Database) Find(ctx context.Context, collection string, filter map[string]any) ([]map[string]any, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	docs, err := d.handle.Find(collection, filter)
	if err != nil {
		return nil, fmt.Errorf("find in %s: %w", collection, err)
	}
	return docs, nil
}

// FindOne returns the first matching document, or nil.
func (d *Database) FindOne(ctx context.Context, collection string, filter map[string]any) (map[string]any, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	doc, err := d.handle.FindOne(collection, filter)
	if err != nil {
		return nil, fmt.Errorf("find one in %s: %w", collection, err)
	}
	return doc, nil
}

// UpdateOne updates the first document matching filter.
func (d *Database) UpdateOne(ctx context.Context, collection string, filter, update map[string]any) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	d.writes.Lock()
	defer d.writes.Unlock()
	updated, err := d.handle.UpdateOne(collection, filter, update)
	if err != nil {
		return false, fmt.Errorf("update in %s: %w", collection, err)
	}
	return updated, nil
}

// DeleteOne deletes the first document matching filter.
func (d *Database) DeleteOne(ctx context.Context, collection string, filter map[string]any) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	d.writes.Lock()
	defer d.writes.Unlock()
	deleted, err := d.handle.DeleteOne(collection, filter)
	if err != nil {
		return false, fmt.Errorf("delete from %s: %w", collection, err)
	}
	return deleted, nil
}

// Collections returns the names of all known collections.
func (d *Database) Collections(ctx context.Context) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	names, err := d.handle.ListCollections()
	if err != nil {
		return nil, fmt.Errorf("list collections: %w", err)
	}
	return names, nil
}

func (d *Database) info(msg string, args ...any) {
	if d.logger != nil {
		d.logger.Info(msg, args...)
	}
}
