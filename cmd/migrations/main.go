package main

import (
	"bookmark-management/internal/infrastructure"
	"bookmark-management/pkg/sqldb"
)

func main() {
	gormDB, err := infrastructure.CreateDbProvider()
	if err != nil {
		panic(err)
	}
	err = sqldb.MigrateUp(gormDB)
	if err != nil {
		panic(err)
	}
}
