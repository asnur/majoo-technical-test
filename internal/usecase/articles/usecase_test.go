package articles

import (
	"testing"

	"github.com/asnur/majoo-technical-test/internal/outbound"
	"github.com/asnur/majoo-technical-test/internal/outbound/repository"
	mockArticleRepo "github.com/asnur/majoo-technical-test/internal/outbound/repository/articles/mock"
	mockUserRepo "github.com/asnur/majoo-technical-test/internal/outbound/repository/users/mock"
	"github.com/asnur/majoo-technical-test/pkg/resource"
	"github.com/asnur/majoo-technical-test/pkg/resource/injection"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"go.uber.org/mock/gomock"
)

type UseCaseSuite struct {
	suite.Suite
	*require.Assertions
	ctrl *gomock.Controller

	mockUserRepo    *mockUserRepo.MockRepository
	mockArticleRepo *mockArticleRepo.MockRepository

	outbound outbound.Outbound
	resource resource.Resource

	usecase Usecase
}

func TestUseCaseSuite(t *testing.T) {
	suite.Run(t, new(UseCaseSuite))
}

func (s *UseCaseSuite) SetupTest() {
	s.Assertions = require.New(s.T())
	s.ctrl = gomock.NewController(s.T())

	s.mockUserRepo = mockUserRepo.NewMockRepository(s.ctrl)
	s.mockArticleRepo = mockArticleRepo.NewMockRepository(s.ctrl)

	s.outbound = outbound.Outbound{
		Repository: repository.Repository{
			Users:    s.mockUserRepo,
			Articles: s.mockArticleRepo,
		},
	}

	logger, _ := injection.NewLogger()

	s.resource = resource.Resource{
		Logger: logger,
	}

	s.usecase = New(s.outbound, s.resource)
}

func (s *UseCaseSuite) TearDownTest() {
	s.ctrl.Finish()
}
