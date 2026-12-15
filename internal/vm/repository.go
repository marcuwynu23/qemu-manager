package vm

import (
	"context"
	"sort"

	"github.com/marcuwynu23/qemu-manager/internal/repository"
)

// Repository stores typed VM documents.
type Repository struct {
	repo repository.DocumentRepository
}

// NewRepository creates a VM repository.
func NewRepository(repo repository.DocumentRepository) *Repository {
	return &Repository{repo: repo}
}

// All returns VMs sorted by ID.
func (r *Repository) All(ctx context.Context) ([]VM, error) {
	docs, err := r.repo.All(ctx)
	if err != nil {
		return nil, err
	}
	vms := make([]VM, 0, len(docs))
	for _, doc := range docs {
		vms = append(vms, DecodeVM(doc))
	}
	sort.Slice(vms, func(i, j int) bool { return vms[i].VMID < vms[j].VMID })
	return vms, nil
}

// Save inserts or updates a VM.
func (r *Repository) Save(ctx context.Context, v VM) error {
	if err := v.Validate(); err != nil {
		return err
	}
	filter := map[string]any{"vmid": float64(v.VMID)}
	existing, err := r.repo.One(ctx, filter)
	if err != nil {
		return err
	}
	if existing == nil {
		return r.repo.Insert(ctx, v.Document())
	}
	_, err = r.repo.Update(ctx, filter, v.Document())
	return err
}

// Delete removes a VM by ID.
func (r *Repository) Delete(ctx context.Context, vmid int) error {
	_, err := r.repo.Delete(ctx, map[string]any{"vmid": float64(vmid)})
	return err
}

// NextID allocates the next VM ID.
func (r *Repository) NextID(ctx context.Context) (int, error) {
	vms, err := r.All(ctx)
	if err != nil {
		return 0, err
	}
	next := 100
	for _, v := range vms {
		if v.VMID >= next {
			next = v.VMID + 1
		}
	}
	return next, nil
}
