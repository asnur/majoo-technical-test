package config

type (
	ServerConfig struct {
		Host string `envconfig:"SERVER_HOST"`
		Port int    `envconfig:"SERVER_PORT" default:"8080"`
	}
)

func NewServerConfig() (ServerConfig, error) {
	config := ServerConfig{}
	if err := NewConfig(&config); err != nil {
		return ServerConfig{}, err
	}

	return config, nil
}
