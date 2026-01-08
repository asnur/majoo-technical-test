package users

import (
	"github.com/asnur/majoo-technical-test/internal/outbound/cache"
	"github.com/asnur/majoo-technical-test/pkg/resource"
)

type (
	Repository interface {
		ICreate
		IGet
	}

	repository struct {
		resource resource.Resource
		cache    cache.Cache
	}
)

func New(resource resource.Resource, cache cache.Cache) Repository {
	return &repository{
		resource: resource,
		cache:    cache,
	}
}
