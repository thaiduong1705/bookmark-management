package bookmark

import "context"

const (
	// dialectSqlite is the GORM dialector name of the in-memory database used by tests.
	dialectSqlite = "sqlite"

	// nextCodeIntPostgres reserves the next value of the code_int sequence created by the BIGSERIAL column.
	nextCodeIntPostgres = "SELECT nextval(pg_get_serial_sequence('bookmarks', 'code_int'))"

	// nextCodeIntSqlite emulates the sequence for sqlite, which has no sequences. It is not safe under
	// concurrent writers, so it only suits tests.
	nextCodeIntSqlite = "SELECT COALESCE(MAX(code_int), 0) + 1 FROM bookmarks"
)

// NextCodeInt reserves the next value of the code_int sequence.
func (r *repository) NextCodeInt(ctx context.Context) (int64, error) {
	db := r.gormDB.WithContext(ctx)

	query := nextCodeIntPostgres
	if db.Dialector.Name() == dialectSqlite {
		query = nextCodeIntSqlite
	}

	var n int64
	if err := db.Raw(query).Scan(&n).Error; err != nil {
		return -1, err
	}
	return n, nil
}
