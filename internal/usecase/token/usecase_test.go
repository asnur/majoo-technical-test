package token

import (
	"crypto/rand"
	"crypto/rsa"
	"testing"
	"time"

	"github.com/asnur/majoo-technical-test/pkg/config"
	"github.com/asnur/majoo-technical-test/pkg/resource"
	"github.com/asnur/majoo-technical-test/pkg/resource/injection"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type UseCaseSuite struct {
	suite.Suite
	*require.Assertions

	resource resource.Resource
	usecase  Usecase
}

func TestUseCaseSuite(t *testing.T) {
	suite.Run(t, new(UseCaseSuite))
}

func (s *UseCaseSuite) SetupTest() {
	s.Assertions = require.New(s.T())

	logger, _ := injection.NewLogger()

	// Generate test RSA key pair
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	s.Require().NoError(err)

	s.resource = resource.Resource{
		Logger: logger,
		TokenConfig: config.TokenConfig{
			AccessValidFor:  time.Hour,
			RefreshValidFor: 24 * time.Hour,
			IatLeeway:       time.Minute,
			Issuer:          "majoo-test",
			Audiences:       []string{"majoo-test"},
			KeyId:           "test-key-id",
		},
		Jwt: injection.Jwt{
			RsaPrivateKey: privateKey,
			RsaPublicKey:  &privateKey.PublicKey,
		},
	}

	s.usecase = New(s.resource)
}
