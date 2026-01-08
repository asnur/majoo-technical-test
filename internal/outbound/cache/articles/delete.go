package articles

import (
	"context"
	"fmt"
)

func (c *cache) Delete(ctx context.Context, pattern string) error {
	// Use pattern directly for SCAN
	scanPattern := fmt.Sprintf(deleteKey, pattern)

	// Delete from cache with scan
	iter := c.resource.Redis.DB.Scan(ctx, 0, scanPattern, 10).Iterator()
	for iter.Next(ctx) {
		err := c.resource.Redis.DB.Del(ctx, iter.Val()).Err()
		if err != nil {
			return err
		}
	}
	if err := iter.Err(); err != nil {
		return err
	}

	return nil
}

// DeleteByArticleID deletes cache for specific article ID
func (c *cache) DeleteByArticleID(ctx context.Context, articleID int64) error {
	key := fmt.Sprintf(getKey, articleID)
	return c.resource.Redis.DB.Del(ctx, key).Err()
}

// DeleteListCache deletes list cache by identifier
func (c *cache) DeleteListCache(ctx context.Context, listIdentifier string) error {
	key := fmt.Sprintf(listKey, listIdentifier)
	return c.resource.Redis.DB.Del(ctx, key).Err()
}

// DeleteAllArticles deletes all article cache keys
func (c *cache) DeleteAllArticles(ctx context.Context) error {
	return c.Delete(ctx, "*")
}

type IDelete interface {
	Delete(ctx context.Context, pattern string) error
	DeleteByArticleID(ctx context.Context, articleID int64) error
	DeleteListCache(ctx context.Context, listIdentifier string) error
	DeleteAllArticles(ctx context.Context) error
}
