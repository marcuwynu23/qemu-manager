package app

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/marcuwynu23/qemu-manager/internal/config"
	"github.com/marcuwynu23/qemu-manager/internal/database"
	"github.com/marcuwynu23/qemu-manager/internal/logging"
	"github.com/marcuwynu23/qemu-manager/internal/process"
	"github.com/marcuwynu23/qemu-manager/internal/qemu"
	"github.com/marcuwynu23/qemu-manager/internal/repository"
	"github.com/marcuwynu23/qemu-manager/internal/vm"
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
	Directory  string
	Executable string
	Source     string
	Found      []string
	Missing    []string
	OK         bool
	Error      string
}

// App owns application services and their lifecycle.
type App struct {
	mu          sync.Mutex
	rootDir     string
	logger      *logging.Logger
	db          *database.Database
	repos       repository.Set
	settingsSvc *config.Service
	vmRepo      *vm.Repository
	processes   *process.Manager
	settings    config.Settings
	discovery   *qemu.Discovery
	resolved    qemu.Resolved
	resolveErr  error
	started     bool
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
	status := QEMUStatus{
		Directory:  a.discovery.Directory,
		Found:      a.discovery.Found(),
		Missing:    a.discovery.Missing(),
		OK:         a.resolveErr == nil && len(a.discovery.Missing()) == 0,
		Executable: a.resolved.Path,
		Source:     string(a.resolved.Source),
	}
	if a.resolveErr != nil {
		status.Error = a.resolveErr.Error()
	}
	return status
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
	a.vmRepo = vm.NewRepository(a.repos.VMs)
	a.processes = process.New()
	a.processes.OnExit = func(id int, err error) {
		if err != nil {
			logger.Slog().Warn("VM process exited with error", "vmid", id, "error", err)
		} else {
			logger.Slog().Info("VM process exited", "vmid", id)
		}
	}

	a.settingsSvc = config.NewService(a.repos.Settings)
	a.settings, err = a.settingsSvc.Load(ctx)
	if err != nil {
		return fmt.Errorf("load settings: %w", err)
	}
	a.refreshQEMU()
	a.started = true
	logger.Slog().Info("application started", "root", a.rootDir, "database", dbPath)
	return nil
}

func (a *App) refreshQEMU() {
	resolved, err := qemu.ResolveExecutable(a.settings.QEMUPath, a.rootDir)
	if err != nil {
		a.resolveErr = err
		discovery, discoverErr := qemu.Discover(a.rootDir, a.settings.QEMUPath)
		if discoverErr == nil {
			a.discovery = discovery
		}
		return
	}
	a.resolved = resolved
	a.resolveErr = nil

	discovery, err := qemu.Discover(a.rootDir, filepath.Dir(resolved.Path))
	if err != nil {
		a.resolveErr = err
		return
	}
	a.discovery = discovery
}

// Settings returns the current user settings.
func (a *App) Settings() config.Settings {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.settings
}

// SaveSettings persists settings and refreshes QEMU discovery.
func (a *App) SaveSettings(settings config.Settings) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if !a.started {
		return fmt.Errorf("application is not started")
	}
	if err := a.settingsSvc.Save(context.Background(), settings); err != nil {
		return err
	}
	a.settings = settings
	a.refreshQEMU()
	return nil
}

// ResolvedQEMU returns the located QEMU executable and its source.
func (a *App) ResolvedQEMU() qemu.Resolved {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.resolved
}

// BuildCommand validates inputs and returns the QEMU command line for preview.
func (a *App) BuildCommand(cfg vm.RunConfig) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.buildCommand(cfg)
}

func (a *App) buildCommand(cfg vm.RunConfig) (string, error) {
	if strings.TrimSpace(cfg.Executable) == "" {
		cfg.Executable = a.resolved.Path
	}
	command, err := cfg.Command()
	if err != nil {
		return "", err
	}
	return command.String(), nil
}

// VMs returns all configured virtual machines.
func (a *App) VMs() ([]vm.VM, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.started {
		return nil, fmt.Errorf("application is not started")
	}
	return a.vmRepo.All(context.Background())
}

// SaveVM creates or updates a virtual machine.
func (a *App) SaveVM(machine vm.VM) (vm.VM, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.started {
		return vm.VM{}, fmt.Errorf("application is not started")
	}
	if machine.VMID == 0 {
		id, err := a.vmRepo.NextID(context.Background())
		if err != nil {
			return vm.VM{}, err
		}
		machine.VMID = id
	}
	if err := a.vmRepo.Save(context.Background(), machine); err != nil {
		return vm.VM{}, err
	}
	return machine, nil
}

// DeleteVM removes a virtual machine by ID.
func (a *App) DeleteVM(vmid int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.started {
		return fmt.Errorf("application is not started")
	}
	return a.vmRepo.Delete(context.Background(), vmid)
}

// BuildVMCommand returns the QEMU command line for a saved VM.
func (a *App) BuildVMCommand(vmid int) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.started {
		return "", fmt.Errorf("application is not started")
	}
	machines, err := a.vmRepo.All(context.Background())
	if err != nil {
		return "", err
	}
	for _, machine := range machines {
		if machine.VMID == vmid {
			cfg := machine.RunConfig()
			cfg.Executable = machine.QEMUPath
			a.applyRunDefaults(&cfg, &machine)
			return a.buildCommand(cfg)
		}
	}
	return "", fmt.Errorf("VM %d not found", vmid)
}

// storageRoot resolves the configured storage path to an absolute path.
func (a *App) storageRoot() string {
	storage := a.settings.StoragePath
	if !filepath.IsAbs(storage) {
		storage = filepath.Join(a.rootDir, storage)
	}
	return storage
}

// shareDir returns the QEMU share directory next to the resolved
// executable when it exists.
func (a *App) shareDir() string {
	if a.resolved.Path == "" {
		return ""
	}
	share := filepath.Join(filepath.Dir(a.resolved.Path), "share")
	if info, err := os.Stat(share); err == nil && info.IsDir() {
		return share
	}
	return ""
}

var firmwareCodeNames = []string{"edk2-x86_64-code.fd", "OVMF_CODE.fd", "ovmf-code.fd"}
var firmwareVarsNames = []string{"edk2-x86_64-vars.fd", "OVMF_VARS.fd", "edk2-vars.fd"}

// ensureUEFI locates edk2 firmware in the QEMU share directory. The CODE
// image is used read-only from share; a writable VARS copy is created
// under the storage root on first use. Missing firmware returns empty
// strings and the VM boots in legacy BIOS mode.
func (a *App) ensureUEFI(machine *vm.VM) (code, vars string) {
	if !machine.UEFI {
		return "", ""
	}
	share := a.shareDir()
	if share == "" {
		return "", ""
	}
	for _, name := range firmwareCodeNames {
		candidate := filepath.Join(share, name)
		if _, err := os.Stat(candidate); err == nil {
			code = candidate
			break
		}
	}
	if code == "" {
		return "", ""
	}
	varsDest := filepath.Join(a.storageRoot(), fmt.Sprintf("vm-%d-vars.fd", machine.VMID))
	if _, err := os.Stat(varsDest); err == nil {
		return code, varsDest
	}
	for _, name := range firmwareVarsNames {
		template := filepath.Join(share, name)
		data, err := os.ReadFile(template)
		if err != nil {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(varsDest), 0o755); err != nil {
			return code, ""
		}
		if err := os.WriteFile(varsDest, data, 0o644); err != nil {
			return code, ""
		}
		a.logger.Slog().Info("UEFI vars image created", "vmid", machine.VMID, "path", varsDest)
		return code, varsDest
	}
	return code, ""
}

// applyRunDefaults fills share path and firmware images for a run config.
func (a *App) applyRunDefaults(cfg *vm.RunConfig, machine *vm.VM) {
	cfg.SharePath = a.shareDir()
	if machine.UEFI {
		cfg.FirmwareCode, cfg.FirmwareVars = a.ensureUEFI(machine)
	}
}

// ensureDisk creates the VM's qcow2 disk image with qemu-img when a
// storage size is configured and the disk file does not exist yet. When
// DiskPath is empty the image is placed under the configured storage
// root and the chosen path is saved back to the VM.
func (a *App) ensureDisk(machine *vm.VM) error {
	if machine.DiskSizeGB <= 0 {
		return nil
	}
	path := machine.DiskPath
	if path == "" {
		path = filepath.Join(a.storageRoot(), fmt.Sprintf("vm-%d.qcow2", machine.VMID))
	}
	resolvedNew := machine.DiskPath == ""
	machine.DiskPath = path

	persist := func() {
		if !resolvedNew {
			return
		}
		if err := a.vmRepo.Save(context.Background(), *machine); err != nil {
			a.logger.Slog().Warn("failed to persist auto-created disk path", "vmid", machine.VMID, "error", err)
		}
	}

	if _, err := os.Stat(path); err == nil {
		persist()
		return nil
	}

	qemuImg := ""
	if a.resolved.Path != "" {
		qemuImg = filepath.Join(filepath.Dir(a.resolved.Path), "qemu-img.exe")
	}
	if _, err := os.Stat(qemuImg); err != nil {
		if found, lookErr := exec.LookPath("qemu-img.exe"); lookErr == nil {
			qemuImg = found
		} else {
			return fmt.Errorf("qemu-img not found (looked in %q)", filepath.Dir(a.resolved.Path))
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create disk directory: %w", err)
	}
	cmd := exec.Command(qemuImg, "create", "-f", "qcow2", path, fmt.Sprintf("%dG", machine.DiskSizeGB))
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("create disk image with qemu-img: %w: %s", err, strings.TrimSpace(string(output)))
	}
	a.logger.Slog().Info("disk image created", "vmid", machine.VMID, "path", path, "size_gb", machine.DiskSizeGB)
	persist()
	return nil
}

// StartVM launches a saved VM with its configured arguments.
func (a *App) StartVM(vmid int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.started {
		return fmt.Errorf("application is not started")
	}
	machines, err := a.vmRepo.All(context.Background())
	if err != nil {
		return err
	}
	for _, machine := range machines {
		if machine.VMID != vmid {
			continue
		}
		if err := a.ensureDisk(&machine); err != nil {
			return err
		}
		cfg := machine.RunConfig()
		cfg.Executable = machine.QEMUPath
		a.applyRunDefaults(&cfg, &machine)
		if strings.TrimSpace(cfg.Executable) == "" {
			cfg.Executable = a.resolved.Path
		}
		if cfg.Executable == "" {
			return fmt.Errorf("QEMU executable is not configured")
		}
		command, err := cfg.Command()
		if err != nil {
			return err
		}
		logPath := filepath.Join(a.rootDir, "logs", fmt.Sprintf("qemu-%d.log", vmid))
		logFile, logErr := os.Create(logPath)
		if logErr != nil {
			return fmt.Errorf("create VM log: %w", logErr)
		}
		err = a.processes.Start(vmid, command.Executable, command.Arguments, logFile)
		_ = logFile.Close() // child holds an inherited duplicate handle
		if err != nil {
			return err
		}
		a.logger.Slog().Info("VM argv", "vmid", vmid, "args", command.Arguments)
		a.logger.Slog().Info("VM started", "vmid", vmid, "command", command.String())
		return nil
	}
	return fmt.Errorf("VM %d not found", vmid)
}

// StopVM terminates a running VM.
func (a *App) StopVM(vmid int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.started {
		return fmt.Errorf("application is not started")
	}
	if err := a.processes.Stop(vmid); err != nil {
		return err
	}
	a.logger.Slog().Info("VM stopped", "vmid", vmid)
	return nil
}

// VMStatus returns the running state of a VM.
func (a *App) VMStatus(vmid int) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.processes != nil && a.processes.Running(vmid) {
		return "running"
	}
	return "stopped"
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
	if err := a.processes.StopAll(); err != nil {
		return err
	}
	return a.logger.Close()
}

func dataDir(root string) string {
	return filepath.Join(root, "data")
}
