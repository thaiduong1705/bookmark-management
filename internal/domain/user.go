package domain

// User is an account stored in the database.
type User struct {
	Base
	Username    string `gorm:"unique;not null"`
	Password    string `gorm:"not null"`
	DisplayName string
	Email       string `gorm:"unique;not null"`
}
