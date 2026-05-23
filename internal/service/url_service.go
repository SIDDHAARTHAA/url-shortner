package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"

	"github.com/siddhaarthaa/url-shortner/internal/domain"
)

type URLStore interface {
	Create(ctx context.Context, shortCode, originalURL string) (domain.URL, error)
	GetByShortCode(ctx context.Context, shortCode string) (domain.URL, error)
}

type URLService struct {
	store URLStore
}

func NewURLService(store URLStore) *URLService {
	return &URLService{store: store}
}

func (s *URLService) Create(ctx context.Context, originalURL string) (domain.URL, error) {
	shortCode, err := generateShortCode()
	if err != nil {
		return domain.URL{}, fmt.Errorf("service: generate short code: %w", err)
	}

	url, err := s.store.Create(ctx, shortCode, originalURL)
	if err != nil {
		return domain.URL{}, fmt.Errorf("service: create url: %w", err)
	}

	return url, nil
}

func (s *URLService) Resolve(ctx context.Context, shortCode string) (domain.URL, error) {
	url, err := s.store.GetByShortCode(ctx, shortCode)
	if err != nil {
		return domain.URL{}, fmt.Errorf("service: resolve url: %w", err)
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
