package domain

import (
	"errors"
	"time"
)

var (
	ErrNotFound = errors.New("url not found")
	ErrConflict = errors.New("url conflict")
)

type URL struct {
	ID          int64
	ShortCode   string
	OriginalURL string
	CreatedAt   time.Time
}
