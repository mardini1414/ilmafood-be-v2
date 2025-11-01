package database

import (
	"errors"
	"ilmafood/internal/constant"
	"ilmafood/internal/model"
	"log"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func InitData(db *gorm.DB) {

	password, err := bcrypt.GenerateFromPassword([]byte("sangat rahasia"), bcrypt.DefaultCost)

	if err != nil {
		log.Fatal("Failed generate admin password")
	}

	admin := model.Role{
		ID:   constant.ADMIN_ID,
		Name: "ADMIN",
	}

	if err := db.Take(&admin, constant.ADMIN_ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			db.Create(&admin)
		}
	}

	standardUser := model.Role{
		ID:   constant.ROLE_STANDARD,
		Name: "STANDARD_USER",
	}

	if err := db.Take(&standardUser, constant.ROLE_STANDARD).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			db.Create(&standardUser)
		}

		user := model.User{
			ID:       constant.ADMIN_ID,
			Name:     "Dian Bayu Nugroho",
			Email:    "bayu111222@gmail.com",
			Password: string(password),
			RoleID:   constant.ADMIN_ID,
		}

		if err := db.Take(&user, constant.ADMIN_ID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				db.Create(&user)
			}

		}

	}
}
