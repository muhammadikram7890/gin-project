package models

import (
	"github.com/jinzhu/gorm"
)

type User struct {
	gorm.Model
	// ID       uint   `gorm:"primary_key" json:"id"`
	Username string `json:"username"`
	Email    string `jsosn:"email"`
	Password string `json:"password"`
}
