package articles

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	obModel "github.com/asnur/majoo-technical-test/internal/outbound/model"
)

func (c *cache) Set(ctx context.Context, article *obModel.Articles) error {
	var (
		key = fmt.Sprintf(getKey, article.ID)
	)

	// Marshal to JSON
	data, err := json.Marshal(article)
	if err != nil {
		return err
	}

	// Set to cache with 1 hour TTL
	err = c.resource.Redis.DB.Set(ctx, key, data, time.Hour).Err()
	if err != nil {
		return err
	}

	return nil
}

func (c *cache) SetList(ctx context.Context, listIdentifier string, articles []obModel.Articles) error {
	var (
		key = fmt.Sprintf(listKey, listIdentifier)
	)

	// Marshal to JSON
	data, err := json.Marshal(articles)
	if err != nil {
		return err
	}

	// Set to cache with 30 minutes TTL (shorter for lists)
	err = c.resource.Redis.DB.Set(ctx, key, data, 30*time.Minute).Err()
	if err != nil {
		return err
	}

	return nil
}

type ISet interface {
	Set(ctx context.Context, article *obModel.Articles) error
	SetList(ctx context.Context, listIdentifier string, articles []obModel.Articles) error
}
