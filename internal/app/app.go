package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/marcuwynu23/qemu-manager/internal/database"
	"github.com/marcuwynu23/qemu-manager/internal/logging"
	"github.com/marcuwynu23/qemu-manager/internal/qemu"
	"github.com/marcuwynu23/qemu-manager/internal/repository"
)

const version = "0.1.0"

// Info describes the running application.
type Info struct {
	Name    string
	Version string
	OS      string
	DataDir string
}

// DatabaseStatus describes database health for the UI.
type DatabaseStatus struct {
	Path        string
	Version     int
	Collections []string
	OK          bool
	Error       string
}

// QEMUStatus describes QEMU discovery results for the UI.
type QEMUStatus struct {
	Directory string
	Found     []string
	Missing   []string
	OK        bool
	Error     string
}

// App owns application services and their lifecycle.
type App struct {
	mu        sync.Mutex
	rootDir   string
	logger    *logging.Logger
	db        *database.Database
	repos     repository.Set
	discovery *qemu.Discovery
	started   bool
}

// New creates the application core rooted at rootDir.
func New(rootDir string) (*App, error) {
	if rootDir == "" {
		cwd, err := os.Getwd()
		if err == nil {
			rootDir = cwd
		} else {
			exe, err := os.Executable()
			if err != nil {
				return nil, fmt.Errorf("resolve application directory: %w", err)
			}
			rootDir = filepath.Dir(exe)
		}
	}
	rootDir, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, fmt.Errorf("resolve root directory: %w", err)
	}
	return &App{rootDir: rootDir}, nil
}

// Info returns application metadata.
func (a *App) Info() Info {
	return Info{
		Name:    "QEMU Manager",
		Version: version,
		OS:      runtime.GOOS,
		DataDir: dataDir(a.rootDir),
	}
}

// DatabaseStatus returns the current database state.
func (a *App) DatabaseStatus() DatabaseStatus {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.db == nil {
		return DatabaseStatus{Path: filepath.Join(dataDir(a.rootDir), "qemu-manager.mgdb"), Error: "not initialized"}
	}
	ctx := context.Background()
	v, err := a.db.Version(ctx)
	if err != nil {
		return DatabaseStatus{Path: a.db.Path(), Error: err.Error()}
	}
	collections, err := a.db.Collections(ctx)
	if err != nil {
		return DatabaseStatus{Path: a.db.Path(), Version: v, Error: err.Error()}
	}
	return DatabaseStatus{Path: a.db.Path(), Version: v, Collections: collections, OK: true}
}

// QEMUStatus returns the current QEMU discovery state.
func (a *App) QEMUStatus() QEMUStatus {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.discovery == nil {
		return QEMUStatus{Error: "not initialized"}
	}
	return QEMUStatus{
		Directory: a.discovery.Directory,
		Found:     a.discovery.Found(),
		Missing:   a.discovery.Missing(),
		OK:        len(a.discovery.Missing()) == 0,
	}
}

// Start initializes logging, MingleDB and QEMU discovery.
func (a *App) Start(ctx context.Context) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.started {
		return nil
	}
	logger, err := logging.New(filepath.Join(a.rootDir, "logs"))
	if err != nil {
		return fmt.Errorf("initialize logging: %w", err)
	}
	a.logger = logger

	dbPath := filepath.Join(dataDir(a.rootDir), "qemu-manager.mgdb")
	db, err := database.Initialize(dbPath, logger.Slog())
	if err != nil {
		return fmt.Errorf("initialize database: %w", err)
	}
	a.db = db
	a.repos = repository.NewSet(db)

	discovery, err := qemu.Discover(a.rootDir, "")
	if err != nil {
		return fmt.Errorf("discover qemu: %w", err)
	}
	a.discovery = discovery
	a.started = true
	logger.Slog().Info("application started", "root", a.rootDir, "database", dbPath)
	return nil
}

// Stop releases application resources.
func (a *App) Stop() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if !a.started {
		return nil
	}
	a.started = false
	a.logger.Slog().Info("application stopping")
	return a.logger.Close()
}

func dataDir(root string) string {
	return filepath.Join(root, "data")
}
