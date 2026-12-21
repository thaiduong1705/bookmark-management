package main

import (
	"bookmark-management/internal/infrastructure"
)

// @title Bookmark Management API
// @version         1.0
// @description     API for managing bookmarks
// @BasePath /
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Enter "Bearer <access token>", using an access token issued by user_service.
func main() {

	engine, err := infrastructure.CreateApiEngine()
	if err != nil {
		panic(err)
	}

	if err = engine.Start(); err != nil {
		panic(err)
	}
}
