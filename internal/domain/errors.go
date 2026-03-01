package domain

import "errors"

var (
	// ErrSnipNotFound is returned when a snippet is not found
	ErrSnipNotFound = errors.New("snippet not found")

	// ErrInvalidInput is returned when input validation fails
	ErrInvalidInput = errors.New("invalid input")
	
	// ErrCodeCollision is returned when a generated code already exists
	ErrCodeCollision = errors.New("code collision")
)
