package users

import (
	"context"
	"fmt"

	obModel "github.com/asnur/majoo-technical-test/internal/outbound/model"
)

func (c *cache) Get(ctx context.Context, userID int64) (obModel.Users, error) {
	var (
		key      = fmt.Sprintf(getKey, userID)
		userData obModel.Users
	)

	// Try to get from cache
	err := c.resource.Redis.DB.Get(ctx, key).Scan(&userData)
	if err == nil {
		c.resource.Logger.Infof("Cache hit for user ID: %d", userID)
		return userData, nil
	}

	return obModel.Users{}, err
}

type IGet interface {
	Get(ctx context.Context, userID int64) (obModel.Users, error)
}
