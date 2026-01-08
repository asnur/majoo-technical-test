package users

import (
	"context"

	"github.com/asnur/majoo-technical-test/internal/outbound/model"
	"gorm.io/gorm"
)

func (r *repository) Create(ctx context.Context, orm *gorm.DB, user model.Users) (model.Users, error) {
	var (
		response model.Users
		err      error
	)

	if err = orm.WithContext(ctx).Create(&user).Error; err != nil {
		r.resource.Logger.Errorf("[Create] repository users create error: %s", err.Error())
		return response, err
	}

	response = user

	// Invalidate cache
	err = r.cache.Users.Delete(ctx, "*")
	if err != nil {
		r.resource.Logger.Errorf("[Create] repository users delete cache error: %s", err.Error())
	}

	return response, nil
}

type ICreate interface {
	Create(ctx context.Context, orm *gorm.DB, user model.Users) (model.Users, error)
}
