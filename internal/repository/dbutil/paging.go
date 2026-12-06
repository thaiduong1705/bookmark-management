// Package dbutil holds helpers shared by the repositories: DB error translation and list paging.
package dbutil

import (
	"bookmark-management/internal/domain"

	"gorm.io/gorm"
)

// ApplyFilter adds ORDER BY, LIMIT and OFFSET from the filter to db. allowedSort is the whitelist of
// sortable columns (the value is interpolated into SQL, so it must never come straight from the
// caller) and defaultSort is used when f.SortBy is empty
// id breaks ties so pages stay stable when many rows share the sort value.
func ApplyFilter(db *gorm.DB, f domain.BaseFilter, allowedSort map[string]bool, defaultSort string) *gorm.DB {
	sortBy := f.SortBy
	if sortBy == "" || !allowedSort[sortBy] {
		sortBy = defaultSort
	}

	sortOrder := f.SortOrder
	if sortOrder == "" {
		sortOrder = domain.SortDesc
	}
	if sortOrder != domain.SortDesc && sortOrder != domain.SortAsc {
		sortOrder = domain.SortDesc
	}

	return db.
		Order(sortBy + " " + sortOrder + ", id " + sortOrder).
		Limit(f.EffectiveLimit()).
		Offset(f.Offset())
}
