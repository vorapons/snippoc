package domain

import "context"

// SnipRepository defines the interface for snippet storage
type SnipRepository interface {
	// Save stores a snippet and returns the stored snippet
	Save(ctx context.Context, snip *Snip) error

	// GetByCode retrieves a snippet by its code
	GetByCode(ctx context.Context, code string) (*Snip, error)
}
