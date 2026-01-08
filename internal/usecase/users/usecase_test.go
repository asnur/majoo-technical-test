package users

import (
	"testing"

	"github.com/asnur/majoo-technical-test/internal/outbound"
	"github.com/asnur/majoo-technical-test/internal/outbound/repository"
	mockUserRepo "github.com/asnur/majoo-technical-test/internal/outbound/repository/users/mock"
	"github.com/asnur/majoo-technical-test/internal/usecase/shared"
	mockShared "github.com/asnur/majoo-technical-test/internal/usecase/shared/mock"
	"github.com/asnur/majoo-technical-test/internal/usecase/token"
	mockToken "github.com/asnur/majoo-technical-test/internal/usecase/token/mock"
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

	mockUserRepo *mockUserRepo.MockRepository
	mockShared   *mockShared.MockUsecase
	mockToken    *mockToken.MockUsecase

	outbound outbound.Outbound
	resource resource.Resource
	shared   shared.Usecase
	token    token.Usecase

	usecase Usecase
}

func TestUseCaseSuite(t *testing.T) {
	suite.Run(t, new(UseCaseSuite))
}

func (s *UseCaseSuite) SetupTest() {
	s.Assertions = require.New(s.T())
	s.ctrl = gomock.NewController(s.T())

	s.mockUserRepo = mockUserRepo.NewMockRepository(s.ctrl)
	s.mockShared = mockShared.NewMockUsecase(s.ctrl)
	s.mockToken = mockToken.NewMockUsecase(s.ctrl)

	s.outbound = outbound.Outbound{
		Repository: repository.Repository{
			Users: s.mockUserRepo,
		},
	}

	logger, _ := injection.NewLogger()

	s.resource = resource.Resource{
		Logger: logger,
	}

	s.shared = s.mockShared
	s.token = s.mockToken

	s.usecase = New(s.outbound, s.resource, s.shared, s.token)
}

func (s *UseCaseSuite) TearDownTest() {
	s.ctrl.Finish()
}