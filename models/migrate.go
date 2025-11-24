package models

import (
	"ecommerce/config"
	"log"
)

func Migrate() {
	if err := config.DB.AutoMigrate(
		&User{},
		&Category{},
		&Product{},
		&ProductImage{},
		&CartItem{},
		&Order{},
		&OrderItem{},
		&OrderStatusHistory{},
		&Address{},
		&Voucher{},
		&OrderVoucher{},
		&Payment{},
		&ShippingMethod{},
		&StockLock{},
		&WishlistItem{},
	); 
    err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// Ensure optional columns for guest cart flow exist
	// if err := config.DB.Exec(`ALTER TABLE cart_items ADD COLUMN IF NOT EXISTS session_id VARCHAR(255);`).Error; err != nil {
	// 	log.Printf("Failed to ensure session_id column on cart_items: %v", err)
	// }

	log.Println("Database migration completed successfully")
}
