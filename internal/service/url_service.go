package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/siddhaarthaa/url-shortner/internal/domain"
)

type URLStore interface {
	Create(ctx context.Context, shortCode, originalURL string) (domain.URL, error)
	GetByShortCode(ctx context.Context, shortCode string) (domain.URL, error)
}

type URLCache interface {
	Get(ctx context.Context, shortCode string) (domain.URL, bool, error)
	Set(ctx context.Context, url domain.URL, ttl time.Duration) error
}

type URLService struct {
	store URLStore
	cache URLCache
}

func NewURLService(store URLStore, cache URLCache) *URLService {
	return &URLService{store: store, cache: cache}
}

func (s *URLService) Create(ctx context.Context, originalURL string) (domain.URL, error) {
	for range 5 {
		shortCode, err := generateShortCode()
		if err != nil {
			return domain.URL{}, fmt.Errorf("service: generate short code: %w", err)
		}

		url, err := s.store.Create(ctx, shortCode, originalURL)
		if err != nil {
			if errors.Is(err, domain.ErrConflict) {
				continue
			}
			return domain.URL{}, fmt.Errorf("service: create url: %w", err)
		}

		if s.cache != nil {
			// Cache warmup is best-effort; the database is still the source of truth.
			_ = s.cache.Set(ctx, url, 24*time.Hour)
		}

		return url, nil
	}

	return domain.URL{}, fmt.Errorf("service: create url: %w", domain.ErrConflict)
}

func (s *URLService) Resolve(ctx context.Context, shortCode string) (domain.URL, error) {
	if s.cache != nil {
		// A cache miss should not block the redirect path.
		if url, ok, err := s.cache.Get(ctx, shortCode); err == nil && ok {
			return url, nil
		}
	}

	url, err := s.store.GetByShortCode(ctx, shortCode)
	if err != nil {
		return domain.URL{}, fmt.Errorf("service: resolve url: %w", err)
	}

	if s.cache != nil {
		// Best-effort warmup after the database read.
		_ = s.cache.Set(ctx, url, 24*time.Hour)
	}

	return url, nil
}

func generateShortCode() (string, error) {
	b := make([]byte, 6)

	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(b), nil
}
