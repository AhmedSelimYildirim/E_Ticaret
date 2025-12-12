package model

type User struct {
	Base
	FirstName    string  `gorm:"type:varchar(100)" json:"first_name"`
	LastName     string  `gorm:"type:varchar(100)" json:"last_name"`
	Email        string  `gorm:"uniqueIndex;type:varchar(150);not null" json:"email"`
	PasswordHash string  `gorm:"type:varchar(255);not null" json:"-"`
	IsAdmin      bool    `gorm:"default:false" json:"is_admin"`
	Orders       []Order `gorm:"foreignKey:UserID" json:"orders,omitempty"`
}
