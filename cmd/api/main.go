package main

import (
	"bookmark-management/internal/api"
	"bookmark-management/internal/domain"
	"bookmark-management/pkg/jwt"
	"bookmark-management/pkg/logger"
	"bookmark-management/pkg/redis"
	"bookmark-management/pkg/sqldb"
)

// @title Bookmark Management API
// @version         1.0
// @description     API for managing bookmarks
// @BasePath /
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Enter "Bearer <access token>", using the token returned by /v1/users/login.
func main() {
	cfg, err := api.NewConfig("")
	if err != nil {
		panic(err)
	}

	redisClient, err := redis.NewClient("")
	if err != nil {
		panic(err)
	}

	db, err := sqldb.NewClient("")
	if err != nil {
		panic(err)
	}

	err = db.AutoMigrate(&domain.User{})
	if err != nil {
		panic(err)
	}

	jwtUtil, err := jwt.NewJwtUtil(cfg.PrivatePath, cfg.PublicPath)
	if err != nil {
		panic(err)
	}

	logger.SetLogLevel(cfg.LogLevel)

	app := api.NewEngine(cfg, redisClient, db, jwtUtil)
	if err := app.Start(); err != nil {
		panic(err)
	}
}
