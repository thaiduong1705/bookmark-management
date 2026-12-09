package bookmark

import "context"

// NextCodeInt reserves the next value of the code_int sequence.
func (r *repository) NextCodeInt(ctx context.Context) (int64, error) {
	var n int64
	err := r.gormDB.WithContext(ctx).
		Raw("SELECT nextval(pg_get_serial_sequence('bookmarks', 'code_int'))").
		Scan(&n).Error
	if err != nil {
		return -1, err
	}
	return n, nil
}
