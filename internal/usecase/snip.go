package usecase

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"sniptest/internal/domain"
	"time"
)

// SnipUsecase handles business logic for snippets
type SnipUsecase struct {
	repo     domain.SnipRepository
	baseURL  string
	timezone *time.Location
}

// NewSnipUsecase creates a new snippet usecase
func NewSnipUsecase(repo domain.SnipRepository, baseURL string, timezone *time.Location) *SnipUsecase {
	return &SnipUsecase{
		repo:     repo,
		baseURL:  baseURL,
		timezone: timezone,
	}
}

// CreateSnip creates a new snippet with a generated code
func (u *SnipUsecase) CreateSnip(ctx context.Context, req domain.CreateSnipRequest) (*domain.CreateSnipResponse, error) {
	// Validate input
	if req.Text == "" {
		return nil, domain.ErrInvalidInput
	}
	
	// Check text length (max 100KB = 102,400 bytes)
	// Check text length (max 50KB = 102,400 bytes)
	if len(req.Text) > 51200 {
		return nil, domain.ErrInvalidInput
	}

	// Calculate expiration time if TTL is set
	var expiresAt *time.Time
	if req.TTLSeconds > 0 {
		exp := time.Now().In(u.timezone).Add(time.Duration(req.TTLSeconds) * time.Second)
		fmt.Println("time = ",exp)
		expiresAt = &exp
	}

	// Retry up to 3 times in case of code collision
	const maxRetries = 3
	var lastErr error
	
	for attempt := 0; attempt < maxRetries; attempt++ {
		// Generate unique code
		code, err := u.generateCode()
		if err != nil {
			return nil, err
		}
		fmt.Println("time = ",time.Now().In(u.timezone))
		fmt.Println("time ex = ",expiresAt)
		// Create snippet
		snip := &domain.Snip{
			Code:        code,
			Text:        req.Text,
			CreatedAt:   time.Now().In(u.timezone),
			ExpiresAt:   expiresAt,
			ContentType: "text/plain",
		}

		// Try to save to repository
		err = u.repo.Save(ctx, snip)
		if err == nil {
			// Success! Return response
			return &domain.CreateSnipResponse{
				Code:     code,
				ShortURL: u.baseURL + "/s/" + code,
			}, nil
		}
		
		// If it's a collision, retry with a new code
		if err == domain.ErrCodeCollision {
			lastErr = err
			continue
		}
		
		// For any other error, return immediately
		return nil, err
	}

	// All retries exhausted
	if lastErr == domain.ErrCodeCollision {
		return nil, domain.ErrInvalidInput // Or create a new error for "failed after retries"
	}
	
	return nil, lastErr
}

// GetSnip retrieves a snippet by code
func (u *SnipUsecase) GetSnip(ctx context.Context, code string) (*domain.Snip, error) {
	snip, err := u.repo.GetByCode(ctx, code)
	if err != nil {
		return nil, err
	}

	// Check if snippet is expired
	if snip.ExpiresAt != nil && time.Now().In(u.timezone).After(*snip.ExpiresAt) {
		return nil, domain.ErrSnipNotFound
	}

	return snip, nil
}

// generateCode generates a random 6-character code
func (u *SnipUsecase) generateCode() (string, error) {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	// Use base64 URL encoding and trim to 6 characters
	code := base64.URLEncoding.EncodeToString(b)[:6]
	return code, nil
}
