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
// @description                 Enter "Bearer <access token>", using the token returned by /v1/users/login.
func main() {

	engine, err := infrastructure.CreateApiEngine()
	if err != nil {
		panic(err)
	}

	if err = engine.Start(); err != nil {
		panic(err)
	}
}
