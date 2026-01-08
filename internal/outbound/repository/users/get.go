package users

import (
	"context"

	"github.com/asnur/majoo-technical-test/internal/outbound/model"
	"gorm.io/gorm"
)

func (r *repository) Get(ctx context.Context, orm *gorm.DB, user model.Users) (model.Users, error) {
	var (
		response model.Users
		err      error
	)

	// Check cache first
	cachedUser, err := r.cache.Users.Get(ctx, user.ID)
	if err == nil {
		return cachedUser, nil
	}

	// Get from database
	if err = orm.WithContext(ctx).Where(&user).First(&response).Error; err != nil {
		r.resource.Logger.Errorf("[Get] repository users get error: %s", err.Error())
		return response, err
	}

	// Set to cache
	err = r.cache.Users.Set(ctx, response)
	if err != nil {
		r.resource.Logger.Errorf("[Get] repository users set cache error: %s", err.Error())
	}

	return response, nil
}

type IGet interface {
	Get(ctx context.Context, orm *gorm.DB, user model.Users) (model.Users, error)
}
