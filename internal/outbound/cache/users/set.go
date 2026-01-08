package users

import (
	"context"
	"fmt"

	obModel "github.com/asnur/majoo-technical-test/internal/outbound/model"
)

func (c *cache) Set(ctx context.Context, user obModel.Users) error {
	var (
		key = fmt.Sprintf(getKey, user.ID)
	)

	// Set to cache
	err := c.resource.Redis.DB.Set(ctx, key, user, -1).Err()
	if err != nil {
		c.resource.Logger.Errorf("[Set] cache user set error: %s", err.Error())
		return err
	}

	return nil
}

type ISet interface {
	Set(ctx context.Context, user obModel.Users) error
}
