package store

import (
	"context"
	"fmt"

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
	// Insert one row and return the generated id and timestamps in the same query.
	const query = `
		INSERT INTO urls (short_code, original_url)
		VALUES ($1, $2)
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
		return domain.URL{}, fmt.Errorf("store: create url: %w", err)
	}

	return url, nil
}

func (r *URLRepository) GetByShortCode(ctx context.Context, shortCode string) (domain.URL, error) {
	// This is the read path: given a short code, fetch the original URL row.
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
		return domain.URL{}, fmt.Errorf("store: get url by short code: %w", err)
	}

	return url, nil
}
