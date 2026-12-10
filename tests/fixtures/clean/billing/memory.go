package billing

import (
	"context"
	"sync"
)

// MemoryRepository 把发票存在内存里。零值可以直接用。
type MemoryRepository struct {
	mu       sync.Mutex
	invoices map[string]Invoice
}

// Invoice 实现 Repository。
func (r *MemoryRepository) Invoice(_ context.Context, id string) (*Invoice, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	inv, ok := r.invoices[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &inv, nil
}

// Save 实现 Repository。
func (r *MemoryRepository) Save(_ context.Context, inv *Invoice) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.invoices == nil {
		r.invoices = make(map[string]Invoice)
	}
	r.invoices[inv.ID] = *inv
	return nil
}
