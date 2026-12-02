package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// User is an account stored in the database.
type User struct {
	ID          string `gorm:"type:uuid;primaryKey;column:id"`
	Username    string `gorm:"unique;not null"`
	Password    string `gorm:"not null"`
	DisplayName string
	Email       string `gorm:"unique;not null"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// BeforeCreate is a GORM hook that assigns a new UUID as the ID before the user is inserted.
func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		u.ID = uuid.New().String()
	}
	return nil
}
