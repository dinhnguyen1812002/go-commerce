
package models

import (
	"ecommerce/config"
	"log"
)

func Migrate() {
	err := config.DB.AutoMigrate(
		&User{},
		&Category{},
		&Product{},
		&ProductImage{},
		&CartItem{},
		&Order{},
		&OrderItem{},
		&WishlistItem{},
	)
	
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}
	
	log.Println("Database migration completed successfully")
}
