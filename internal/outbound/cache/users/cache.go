package users

import "github.com/asnur/majoo-technical-test/pkg/resource"

const (
	// Service Key
	serviceKey = "majoo-blog"
	getKey     = serviceKey + ":users:get:%d" // %d = userID
	deleteKey  = serviceKey + ":users:%s"     // %d = userID
)

type (
	Cache interface {
		IGet
		ISet
		IDelete
	}

	cache struct {
		resource resource.Resource
	}
)

func New(resource resource.Resource) Cache {
	return &cache{
		resource: resource,
	}
}
