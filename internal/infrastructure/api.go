package infrastructure

import (
	"bookmark-management/internal/api"
	"bookmark-management/pkg/logger"
)

// CreateApiConfig loads the API config from environment variables.
func CreateApiConfig() (*api.Config, error) {
	return api.NewConfig("")
}

// CreateApiEngine wires all dependencies and returns a ready-to-start API engine.
func CreateApiEngine() (api.Engine, error) {
	cfg, err := CreateApiConfig()
	if err != nil {
		return nil, err
	}

	rdb, err := CreateRedisProvider()
	if err != nil {
		return nil, err
	}

	gormDB, err := CreateDbProvider()
	if err != nil {
		return nil, err
	}

	jwtUtil, err := CreateJwtProvider(cfg)
	if err != nil {
		return nil, err
	}

	logger.SetLogLevel(cfg.LogLevel)

	return api.NewEngine(cfg, rdb, gormDB, jwtUtil), nil
}
