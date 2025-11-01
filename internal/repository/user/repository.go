package user

import (
	"ilmafood/internal/model"

	"gorm.io/gorm"
)

type IRepository interface {
	GetByEmail(email string) (model.User, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) IRepository {
	return &repository{
		db: db,
	}
}
