package domain

import "time"

// Snip represents a stored text snippet
type Snip struct {
	Code        string     `json:"code"`
	Text        string     `json:"text"`
	CreatedAt   time.Time  `json:"createdAt"`
	ExpiresAt   *time.Time `json:"expiresAt,omitempty"`
	ContentType string     `json:"contentType"`
}

// CreateSnipRequest is the input for creating a snippet
type CreateSnipRequest struct {
	Text       string `json:"text"`
	TTLSeconds int    `json:"ttlSeconds"`
}

// CreateSnipResponse is the output after creating a snippet
type CreateSnipResponse struct {
	Code     string `json:"code"`
	ShortURL string `json:"shortUrl"`
}
