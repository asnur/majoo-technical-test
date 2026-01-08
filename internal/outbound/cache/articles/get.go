package articles

import (
	"context"
	"encoding/json"
	"fmt"

	obModel "github.com/asnur/majoo-technical-test/internal/outbound/model"
	"github.com/redis/go-redis/v9"
)

func (c *cache) Get(ctx context.Context, articleID int64) (*obModel.Articles, error) {
	var (
		key         = fmt.Sprintf(getKey, articleID)
		articleData obModel.Articles
	)

	// Try to get from cache
	val, err := c.resource.Redis.DB.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, redis.Nil
		}
		return nil, err
	}

	// Unmarshal JSON data
	if err := json.Unmarshal([]byte(val), &articleData); err != nil {
		return nil, err
	}

	return &articleData, nil
}

func (c *cache) GetList(ctx context.Context, listIdentifier string) ([]obModel.Articles, error) {
	var (
		key          = fmt.Sprintf(listKey, listIdentifier)
		articlesData []obModel.Articles
	)

	// Try to get from cache
	val, err := c.resource.Redis.DB.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, redis.Nil
		}
		return nil, err
	}

	// Unmarshal JSON data
	if err := json.Unmarshal([]byte(val), &articlesData); err != nil {
		return nil, err
	}

	return articlesData, nil
}

type IGet interface {
	Get(ctx context.Context, articleID int64) (*obModel.Articles, error)
	GetList(ctx context.Context, listIdentifier string) ([]obModel.Articles, error)
}
