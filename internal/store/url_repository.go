package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/siddhaarthaa/url-shortner/internal/domain"
)

type URLRepository struct {
	pool *pgxpool.Pool
}

func NewURLRepository(pool *pgxpool.Pool) *URLRepository {
	return &URLRepository{pool: pool}
}

func (r *URLRepository) Create(ctx context.Context, shortCode, originalURL string) (domain.URL, error) {
	// Postgres enforces the uniqueness of short_code for us.
	// On success we read back the generated id and timestamp in the same query.
	const query = `
		INSERT INTO urls (short_code, original_url)
		VALUES ($1, $2)
		ON CONFLICT (short_code) DO NOTHING
		RETURNING id, short_code, original_url, created_at
	`

	var url domain.URL
	err := r.pool.QueryRow(ctx, query, shortCode, originalURL).Scan(
		&url.ID,
		&url.ShortCode,
		&url.OriginalURL,
		&url.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.URL{}, fmt.Errorf("store: create url: %w", domain.ErrConflict)
		}
		return domain.URL{}, fmt.Errorf("store: create url: %w", err)
	}

	return url, nil
}

func (r *URLRepository) GetByShortCode(ctx context.Context, shortCode string) (domain.URL, error) {
	// This is the redirect lookup path: the short code should resolve to exactly one row.
	const query = `
		SELECT id, short_code, original_url, created_at
		FROM urls
		WHERE short_code = $1
	`

	var url domain.URL
	err := r.pool.QueryRow(ctx, query, shortCode).Scan(
		&url.ID,
		&url.ShortCode,
		&url.OriginalURL,
		&url.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.URL{}, fmt.Errorf("store: get url by short code: %w", domain.ErrNotFound)
		}
		return domain.URL{}, fmt.Errorf("store: get url by short code: %w", err)
	}

	return url, nil
}
