package articles

import "github.com/asnur/majoo-technical-test/pkg/resource"

const (
	// Service Key
	serviceKey = "majoo-blog"
	getKey     = serviceKey + ":articles:get:%d"  // %d = articleID
	listKey    = serviceKey + ":articles:list:%s" // %s = list identifier (all, author:id)
	deleteKey  = serviceKey + ":articles:%s"      // %s = pattern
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
