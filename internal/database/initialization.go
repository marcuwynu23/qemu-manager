package database

import (
	"context"
	"log/slog"

	"github.com/mingledb/gomingleDB"
)

// Initialize opens the .mgdb file, defines schemas and applies migrations.
func Initialize(path string, logger *slog.Logger) (*Database, error) {
	handle := gomingleDB.New(path)
	db := &Database{handle: handle, logger: logger, path: handle.DBDir()}
	db.defineSchemas()
	if err := db.ensureMigration(context.Background()); err != nil {
		return nil, err
	}
	db.info("database initialized", "path", db.path)
	return db, nil
}

func (d *Database) defineSchemas() {
	requiredString := func(unique bool) gomingleDB.SchemaRule {
		return gomingleDB.SchemaRule{Type: "string", Required: true, Unique: unique}
	}
	requiredNumber := func(unique bool) gomingleDB.SchemaRule {
		return gomingleDB.SchemaRule{Type: "number", Required: true, Unique: unique}
	}

	d.handle.DefineSchema(CollectionVMs, gomingleDB.SchemaDefinition{
		"vmid": requiredNumber(true),
		"name": requiredString(false),
	})
	d.handle.DefineSchema(CollectionStorage, gomingleDB.SchemaDefinition{"id": requiredString(true)})
	d.handle.DefineSchema(CollectionNetworks, gomingleDB.SchemaDefinition{"id": requiredString(true)})
	d.handle.DefineSchema(CollectionISOs, gomingleDB.SchemaDefinition{"path": requiredString(true)})
	d.handle.DefineSchema(CollectionTemplates, gomingleDB.SchemaDefinition{"id": requiredString(true)})
	d.handle.DefineSchema(CollectionSnapshots, gomingleDB.SchemaDefinition{"id": requiredString(true)})
	d.handle.DefineSchema(CollectionTasks, gomingleDB.SchemaDefinition{"id": requiredString(true)})
	d.handle.DefineSchema(CollectionSettings, gomingleDB.SchemaDefinition{"key": requiredString(true)})
	d.handle.DefineSchema(CollectionUsers, gomingleDB.SchemaDefinition{"username": requiredString(true)})
	d.handle.DefineSchema(CollectionAuditLogs, gomingleDB.SchemaDefinition{"id": requiredString(true)})
	d.handle.DefineSchema(CollectionMigrations, gomingleDB.SchemaDefinition{"version": requiredNumber(true)})
}
