package database

import (
	"ilmafood/internal/model"
	"log"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) {
	err := db.AutoMigrate(
		model.User{},
		model.Role{},
		model.Product{},
		model.ProductImage{},
		model.Chat{},
	)

	if err != nil {
		log.Fatal("Migrate failed")
	}
}
