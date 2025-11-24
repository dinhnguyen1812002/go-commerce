package models

import (
	"time"

	"gorm.io/gorm"
)

type Product struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`

	Name        string  `gorm:"size:255;not null" json:"name"`
	Slug        string  `gorm:"uniqueIndex;size:255" json:"slug"`
	Description string  `gorm:"type:text" json:"description"`
	Price       float64 `gorm:"not null" json:"price"`
	SalePrice   float64 `json:"sale_price"`
	SKU         string  `gorm:"uniqueIndex;size:100" json:"sku"`
	Stock       int     `gorm:"default:0" json:"stock"`
	IsActive    bool    `gorm:"default:true" json:"is_active"`
	IsFeatured  bool    `gorm:"default:false" json:"is_featured"`
	Weight      float64 `json:"weight"`
	Dimensions  string  `gorm:"size:100" json:"dimensions"`

	// SEO
	MetaTitle       string `gorm:"size:255" json:"meta_title"`
	MetaDescription string `gorm:"type:text" json:"meta_description"`

	// Category
	CategoryID uint     `json:"category_id"`
	Category   Category `gorm:"foreignKey:CategoryID" json:"category"`

	// Relations
	Images     []ProductImage `json:"images"`
	OrderItems []OrderItem    `json:"order_items"`
	CartItems  []CartItem     `json:"cart_items"`
	StockLocks []StockLock    `json:"stock_locks"`

	// Stats
	ViewCount int `gorm:"default:0" json:"view_count"`
	SaleCount int `gorm:"default:0" json:"sale_count"`
}

type ProductImage struct {
	ID        uint   `gorm:"primarykey" json:"id"`
	ProductID uint   `json:"product_id"`
	ImageURL  string `gorm:"size:255;not null" json:"image_url"`
	AltText   string `gorm:"size:255" json:"alt_text"`
	IsPrimary bool   `gorm:"default:false" json:"is_primary"`
	SortOrder int    `gorm:"default:0" json:"sort_order"`
}
