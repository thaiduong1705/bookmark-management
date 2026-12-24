package infrastructure

import (
	"github.com/thaiduong1705/common_pkgs/sqldb"

	"gorm.io/gorm"
)

// CreateDbProvider creates the SQL database client.
func CreateDbProvider() (*gorm.DB, error) {
	gormDb, err := sqldb.NewClient("")
	if err != nil {
		return nil, err
	}

	return gormDb, nil
}
