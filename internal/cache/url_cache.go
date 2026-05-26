package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/siddhaarthaa/url-shortner/internal/domain"
)

type URLCache struct {
	client *redis.Client
	prefix string
}

func NewURLCache(client *redis.Client) *URLCache {
	return &URLCache{
		client: client,
		prefix: "url:",
	}
}

func (c *URLCache) Get(ctx context.Context, shortCode string) (domain.URL, bool, error) {
	raw, err := c.client.Get(ctx, c.key(shortCode)).Bytes()
	if err != nil {
		if err == redis.Nil {
			return domain.URL{}, false, nil
		}
		return domain.URL{}, false, fmt.Errorf("cache: get url: %w", err)
	}

	var url domain.URL
	if err := json.Unmarshal(raw, &url); err != nil {
		return domain.URL{}, false, fmt.Errorf("cache: unmarshal url: %w", err)
	}

	return url, true, nil
}

func (c *URLCache) Set(ctx context.Context, url domain.URL, ttl time.Duration) error {
	raw, err := json.Marshal(url)
	if err != nil {
		return fmt.Errorf("cache: marshal url: %w", err)
	}

	if err := c.client.Set(ctx, c.key(url.ShortCode), raw, ttl).Err(); err != nil {
		return fmt.Errorf("cache: set url: %w", err)
	}

	return nil
}

func (c *URLCache) key(shortCode string) string {
	return c.prefix + shortCode
}
