package domain

// Bookmark is a shortened URL owned by a user and stored in the database.
type Bookmark struct {
	Base
	CodeInt     int64  `gorm:"column:code_int;not null"`
	Code        string `gorm:"unique;not null"`
	URL         string `gorm:"not null"`
	Description string
	UserID      string `gorm:"type:uuid;not null;index"`

	User User `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE"`
}

// BookmarkFilter controls pagination and ordering when listing bookmarks.
type BookmarkFilter struct {
	BaseFilter
}

// Columns a bookmark list can be sorted by.
const (
	BookmarkSortCreatedAt = "created_at"
	BookmarkSortUpdatedAt = "updated_at"
	BookmarkSortCode      = "code"
	BookmarkSortURL       = "url"
)
