package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`

	Email     string `gorm:"uniqueIndex;not null" json:"email"`
	Password  string `gorm:"not null" json:"-"`
	FirstName string `gorm:"size:50" json:"first_name"`
	LastName  string `gorm:"size:50" json:"last_name"`
	Phone     string `gorm:"size:20" json:"phone"`
	Role      string `gorm:"default:customer" json:"role"` // admin, staff, customer
	IsActive  bool   `gorm:"default:true" json:"is_active"`

	// Address information
	Address  string `gorm:"size:255" json:"address"`
	City     string `gorm:"size:100" json:"city"`
	District string `gorm:"size:100" json:"district"`
	Ward     string `gorm:"size:100" json:"ward"`

	// Social login
	GoogleID   string `json:"google_id"`
	FacebookID string `json:"facebook_id"`

	// Relations
	Orders    []Order    `json:"orders"`
	CartItems []CartItem `json:"cart_items"`
	Addresses []Address  `json:"addresses"`
}
