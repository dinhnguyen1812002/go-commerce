package models

import (
	"ecommerce/config"
	"log"
)

func Migrate() {
	config.DB.AutoMigrate(
		&User{},
		&Category{},
		&Product{},
		&ProductImage{},
		&CartItem{},
		&Order{},
		&OrderItem{},
		&WishlistItem{},
	)

	log.Println("Database migration completed successfully")
}
