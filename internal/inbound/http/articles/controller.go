package articles

import (
	"github.com/asnur/majoo-technical-test/internal/usecase"
	"go.uber.org/dig"
)

type (
	Controller struct {
		dig.In

		Usecase usecase.Usecase
	}
)
