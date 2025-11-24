
package models

import (
	"time"
	"gorm.io/gorm"
)

type Category struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`
	
	Name             string `gorm:"size:100;not null" json:"name"`
	Slug             string `gorm:"uniqueIndex;size:100" json:"slug"`
	Description      string `gorm:"type:text" json:"description"`
	Image            string `gorm:"size:255" json:"image"`
	IsActive         bool   `gorm:"default:true" json:"is_active"`
	ParentID         *uint  `json:"parent_id"`
	// MetaTitle        string `gorm:"size:255" json:"meta_title"`
	// MetaDescription  string `gorm:"type:text" json:"meta_description"`
	
	// Relations
	Parent   *Category  `gorm:"foreignKey:ParentID" json:"parent"`
	Children []Category `gorm:"foreignKey:ParentID" json:"children"`
	Products []Product  `json:"products"`
}
