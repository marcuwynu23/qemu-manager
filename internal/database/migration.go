package database

import (
	"context"
	"fmt"
)

const schemaVersion = 1

func (d *Database) ensureMigration(ctx context.Context) error {
	filter := map[string]any{"version": float64(schemaVersion)}
	doc, err := d.FindOne(ctx, CollectionMigrations, filter)
	if err != nil {
		return fmt.Errorf("check schema version: %w", err)
	}
	if doc != nil {
		return nil
	}
	err = d.Insert(ctx, CollectionMigrations, map[string]any{
		"version": float64(schemaVersion),
	})
	if err != nil {
		return fmt.Errorf("record schema version: %w", err)
	}
	d.info("schema version applied", "version", schemaVersion)
	return nil
}

// Version returns the highest recorded schema version.
func (d *Database) Version(ctx context.Context) (int, error) {
	docs, err := d.FindAll(ctx, CollectionMigrations)
	if err != nil {
		return 0, err
	}
	highest := 0
	for _, doc := range docs {
		switch v := doc["version"].(type) {
		case float64:
			if int(v) > highest {
				highest = int(v)
			}
		case int:
			if v > highest {
				highest = v
			}
		case int32:
			if int(v) > highest {
				highest = int(v)
			}
		case int64:
			if int(v) > highest {
				highest = int(v)
			}
		}
	}
	return highest, nil
}
