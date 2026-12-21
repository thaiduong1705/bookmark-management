package main

import (
	"bookmark-management/internal/infrastructure"
	"github.com/thaiduong1705/common_pkgs/sqldb"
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
