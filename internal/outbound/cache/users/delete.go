package users

import (
	"context"
	"fmt"
)

func (c *cache) Delete(ctx context.Context, pattern string) error {
	// Use pattern directly for SCAN
	scanPattern := fmt.Sprintf(deleteKey, pattern)

	// Delete from cache with scan
	iter := c.resource.Redis.DB.Scan(ctx, 0, scanPattern, 100).Iterator()
	for iter.Next(ctx) {
		err := c.resource.Redis.DB.Del(ctx, iter.Val()).Err()
		if err != nil {
			c.resource.Logger.Errorf("[Delete] cache user delete error: %s", err.Error())
			return err
		}
	}
	if err := iter.Err(); err != nil {
		return err
	}

	return nil
}

type IDelete interface {
	Delete(ctx context.Context, pattern string) error
}
