package database

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

const fileHeader = "MINGLEDBv1"

// Backup copies the .mgdb file into destDir and returns the new path.
func (d *Database) Backup(ctx context.Context, destDir string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return "", fmt.Errorf("create backup directory: %w", err)
	}
	src, err := os.Open(d.path)
	if err != nil {
		return "", fmt.Errorf("open database: %w", err)
	}
	defer src.Close()

	name := "qemu-manager-" + time.Now().Format("20060102-150405") + ".mgdb"
	destPath := filepath.Join(destDir, name)
	dest, err := os.Create(destPath)
	if err != nil {
		return "", fmt.Errorf("create backup: %w", err)
	}
	if _, err := io.Copy(dest, src); err != nil {
		dest.Close()
		return "", fmt.Errorf("copy database: %w", err)
	}
	if err := dest.Sync(); err != nil {
		dest.Close()
		return "", fmt.Errorf("sync backup: %w", err)
	}
	if err := dest.Close(); err != nil {
		return "", fmt.Errorf("close backup: %w", err)
	}
	d.info("database backup created", "path", destPath)
	return destPath, nil
}

// Verify checks the file header and reads every collection.
func (d *Database) Verify(ctx context.Context) (map[string]int, error) {
	data, err := os.ReadFile(d.path)
	if err != nil {
		return nil, fmt.Errorf("read database: %w", err)
	}
	if !bytes.HasPrefix(data, []byte(fileHeader)) {
		return nil, fmt.Errorf("invalid database header")
	}
	collections, err := d.Collections(ctx)
	if err != nil {
		return nil, err
	}
	counts := make(map[string]int, len(collections))
	for _, name := range collections {
		docs, err := d.FindAll(ctx, name)
		if err != nil {
			return nil, err
		}
		counts[name] = len(docs)
	}
	return counts, nil
}
