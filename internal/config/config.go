package config

import (
	"context"
	"fmt"
	"strings"

	"github.com/marcuwynu23/qemu-manager/internal/repository"
)

const SettingsKey = "app"

// Settings holds global application settings shared by all VMs.
type Settings struct {
	QEMUPath    string
	StoragePath string
}

// Default returns the initial global settings.
func Default() Settings {
	return Settings{StoragePath: "storage"}
}

// Service persists global settings through a repository.
type Service struct {
	repo repository.DocumentRepository
}

// NewService creates a settings service.
func NewService(repo repository.DocumentRepository) *Service {
	return &Service{repo: repo}
}

// Load reads saved settings, returning defaults when none exist.
func (s *Service) Load(ctx context.Context) (Settings, error) {
	doc, err := s.repo.One(ctx, map[string]any{"key": SettingsKey})
	if err != nil {
		return Default(), fmt.Errorf("load settings: %w", err)
	}
	if doc == nil {
		return Default(), nil
	}
	settings := Default()
	settings.QEMUPath, _ = doc["qemu_path"].(string)
	if path, ok := doc["storage_path"].(string); ok && strings.TrimSpace(path) != "" {
		settings.StoragePath = path
	}
	return settings, nil
}

// Save validates and persists global settings.
func (s *Service) Save(ctx context.Context, settings Settings) error {
	if strings.ContainsRune(settings.QEMUPath, 0) {
		return fmt.Errorf("QEMU path contains a NUL byte")
	}
	if strings.ContainsRune(settings.StoragePath, 0) {
		return fmt.Errorf("storage path contains a NUL byte")
	}
	doc := map[string]any{
		"key":          SettingsKey,
		"qemu_path":    settings.QEMUPath,
		"storage_path": settings.StoragePath,
	}
	existing, err := s.repo.One(ctx, map[string]any{"key": SettingsKey})
	if err != nil {
		return fmt.Errorf("check settings: %w", err)
	}
	if existing == nil {
		return s.repo.Insert(ctx, doc)
	}
	_, err = s.repo.Update(ctx, map[string]any{"key": SettingsKey}, doc)
	return err
}
