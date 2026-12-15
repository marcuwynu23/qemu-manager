package vm

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marcuwynu23/qemu-manager/internal/database"
	"github.com/marcuwynu23/qemu-manager/internal/repository"
)

func newVMRepository(t *testing.T) *Repository {
	t.Helper()
	db, err := database.Initialize(filepath.Join(t.TempDir(), "test.mgdb"), nil)
	if err != nil {
		t.Fatalf("Initialize: %v", err)
	}
	return NewRepository(repository.New(db, database.CollectionVMs))
}

func sampleVM(id int) VM {
	return VM{
		VMID:      id,
		Name:      "windows",
		ISOPath:   `C:\isos\windows.iso`,
		DiskPath:  `C:\disks\windows.qcow2`,
		MemoryMB:  4096,
		CPUs:      4,
		ExtraArgs: []string{"-accel", "whpx"},
	}
}

func TestNextID(t *testing.T) {
	repo := newVMRepository(t)
	ctx := context.Background()
	id, err := repo.NextID(ctx)
	if err != nil || id != 100 {
		t.Fatalf("NextID = (%d, %v), want (100, nil)", id, err)
	}
	if err := repo.Save(ctx, sampleVM(id)); err != nil {
		t.Fatalf("Save: %v", err)
	}
	id, err = repo.NextID(ctx)
	if err != nil || id != 101 {
		t.Fatalf("NextID = (%d, %v), want (101, nil)", id, err)
	}
}

func TestSaveAllUpdateDelete(t *testing.T) {
	repo := newVMRepository(t)
	ctx := context.Background()
	machine := sampleVM(100)
	if err := repo.Save(ctx, machine); err != nil {
		t.Fatalf("Save: %v", err)
	}
	list, err := repo.All(ctx)
	if err != nil {
		t.Fatalf("All: %v", err)
	}
	if len(list) != 1 || list[0].Name != "windows" || list[0].MemoryMB != 4096 || len(list[0].ExtraArgs) != 2 {
		t.Fatalf("All = %+v", list)
	}

	machine.Name = "renamed"
	if err := repo.Save(ctx, machine); err != nil {
		t.Fatalf("Update: %v", err)
	}
	list, err = repo.All(ctx)
	if err != nil || len(list) != 1 || list[0].Name != "renamed" {
		t.Fatalf("after update = %+v, err %v", list, err)
	}

	if err := repo.Delete(ctx, 100); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	list, err = repo.All(ctx)
	if err != nil || len(list) != 0 {
		t.Fatalf("after delete = %+v, err %v", list, err)
	}
}

func TestValidateRejectsInvalidVM(t *testing.T) {
	tests := []VM{
		{VMID: 100, MemoryMB: 512, CPUs: 1},
		{VMID: 100, Name: "vm", MemoryMB: 0, CPUs: 1},
		{VMID: 100, Name: "vm", MemoryMB: 512, CPUs: 0},
		{VMID: 100, Name: "vm", MemoryMB: 512, CPUs: 1, ISOPath: `C:\boot.img`},
		{VMID: 100, Name: "vm", MemoryMB: 512, CPUs: 1, DiskPath: `C:\disk.iso`},
	}
	for _, machine := range tests {
		if err := machine.Validate(); err == nil {
			t.Errorf("Validate(%+v) returned nil error", machine)
		}
	}
}

func TestRunConfigUsesVMSettings(t *testing.T) {
	cfg := sampleVM(100).RunConfig()
	if cfg.MemoryMB != 4096 || cfg.CPUs != 4 || len(cfg.ExtraArgs) != 2 || !strings.HasSuffix(cfg.ISOPath, ".iso") {
		t.Fatalf("RunConfig = %+v", cfg)
	}
}
