package repo

import (
	"context"
	"sniptest/internal/domain"
	"sync"
)

// MemorySnipRepository is an in-memory implementation of SnipRepository
type MemorySnipRepository struct {
	mu    sync.RWMutex
	snips map[string]*domain.Snip
}

// NewMemorySnipRepository creates a new in-memory repository
func NewMemorySnipRepository() *MemorySnipRepository {
	return &MemorySnipRepository{
		snips: make(map[string]*domain.Snip),
	}
}

// Save stores a snippet in memory
func (r *MemorySnipRepository) Save(ctx context.Context, snip *domain.Snip) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.snips[snip.Code] = snip
	return nil
}

// GetByCode retrieves a snippet by its code
func (r *MemorySnipRepository) GetByCode(ctx context.Context, code string) (*domain.Snip, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	snip, exists := r.snips[code]
	if !exists {
		return nil, domain.ErrSnipNotFound
	}

	return snip, nil
}
