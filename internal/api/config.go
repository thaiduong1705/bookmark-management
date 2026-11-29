package api

import (
	"github.com/google/uuid"

	"github.com/kelseyhightower/envconfig"
)

// Config holds the API server settings loaded from environment variables.
type Config struct {
	Port        string `envconfig:"APP_PORT" required:"true"`
	ServiceName string `envconfig:"APP_SERVICE_NAME" default:"bookmark_service"`
	InstanceId  string `envconfig:"APP_INSTANCE_ID"`
	BasePath    string `envconfig:"APP_BASE_PATH" default:"/"`
	LogLevel    string `envconfig:"APP_LOG_LEVEL" default:"info"`
	// PrivatePath and PublicPath locate the PEM-encoded RSA keys used for JWTs.
	PrivatePath string `envconfig:"APP_PRIVATE_PATH" required:"true"`
	PublicPath  string `envconfig:"APP_PUBLIC_PATH" required:"true"`
}

// NewConfig loads Config from environment variables.
func NewConfig(envPrefix string) (*Config, error) {
	cfg := &Config{}
	if err := envconfig.Process(envPrefix, cfg); err != nil {
		return nil, err
	}

	if cfg.InstanceId == "" {
		cfg.InstanceId = uuid.New().String()
	}

	return cfg, nil
}
