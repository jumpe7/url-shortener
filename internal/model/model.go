package model

import "errors"

type Todo struct {
	ID	int	`json:"id"`
	original_url string `json:"original_url"`
	short_code *string `json:"short_code"`
}

var (
	ErrNotFound = errors.New("not found")
)