package bookmark

import (
	"bookmark-management/internal/domain"
	"bookmark-management/pkg/sqldb"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

var errDb = errors.New("db error")

const (
	userA = "00000000-0000-0000-0000-00000000000a"
	userB = "00000000-0000-0000-0000-00000000000b"
	bm1   = "10000000-0000-0000-0000-000000000001"
	bm2   = "10000000-0000-0000-0000-000000000002"
	bmB   = "10000000-0000-0000-0000-0000000000bb"
)

// setupDb returns an in-memory database with users A and B, bookmarks bm1 and bm2 owned by A and bmB owned by B.
func setupDb(t *testing.T) *gorm.DB {
	t.Helper()
	db := sqldb.InitMockDatabase(t)
	assert.NoError(t, db.AutoMigrate(&domain.User{}, &domain.Bookmark{}))
	assert.NoError(t, db.Create(&[]domain.User{
		{ID: userA, Username: "a", Email: "a@gmail.com", Password: "password"},
		{ID: userB, Username: "b", Email: "b@gmail.com", Password: "password"},
	}).Error)

	now := time.Now()
	assert.NoError(t, db.Create(&[]domain.Bookmark{
		{ID: bm1, CreatedAt: now.Add(-time.Hour), UserID: userA, Code: "code1", URL: "https://one.com", Description: "one"},
		{ID: bm2, CreatedAt: now, UserID: userA, Code: "code2", URL: "https://two.com", Description: "two"},
		{ID: bmB, UserID: userB, Code: "codeB", URL: "https://b.com", Description: "b"},
	}).Error)
	return db
}
