package http

import (
	"github.com/asnur/majoo-technical-test/internal/inbound/http/articles"
	"github.com/asnur/majoo-technical-test/internal/inbound/http/auth"
	"github.com/asnur/majoo-technical-test/pkg/resource"
	"go.uber.org/dig"
)

type (
	Inbound struct {
		dig.In

		Auth auth.Controller

		Articles articles.Controller

		Resource resource.Resource
	}
)
