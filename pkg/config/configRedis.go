package config

type (
	RedisConfig struct {
		RedisAddress     string `envconfig:"REDIS_ADDRESS" required:"true"`
		RedisPassword    string `envconfig:"REDIS_PASSWORD" default:""`
		RedisDatabase    int    `envconfig:"REDIS_DATABASE" default:"0"`
		RedisCompression bool   `envconfig:"REDIS_COMPRESSION" default:"false"`
	}
)

func NewRedisConfig() (RedisConfig, error) {
	config := RedisConfig{}
	if err := NewConfig(&config); err != nil {
		return RedisConfig{}, err
	}

	return config, nil
}
