package model

import "errors"

type URL struct {
	ID	int	`json:"id"`
	OriginalUrl string `json:"original_url"`
	ShortCode string `json:"short_code"`
}

var (
	ErrNotFound = errors.New("not found")
	ErrInvalidURL   = errors.New("invalid url")
	ErrCodeExists   = errors.New("short code already exists")
	ErrEmptyCode    = errors.New("short code cannot be empty")
)