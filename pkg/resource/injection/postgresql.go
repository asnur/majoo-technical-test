package injection

import (
	"fmt"

	"github.com/asnur/majoo-technical-test/pkg/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Postgresql struct {
	DB *gorm.DB
}

func NewPostgresql(config config.PostgreConfig) (Postgresql, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		config.PostgresHost, config.PostgresPort, config.PostgresUsername,
		config.PostgresPassword, config.PostgresDatabase, config.PostgresSSLMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return Postgresql{}, err
	}

	return Postgresql{DB: db}, nil
}
