package product

import (
	"ilmafood/internal/dto"
	"ilmafood/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IRepository interface {
	Create(req dto.CreateOrUpdateProductRequest) (model.Product, error)
	Update(req dto.CreateOrUpdateProductRequest, id uuid.UUID) (model.Product, error)
	GetById(id uuid.UUID) (dto.ProductResponse, error)
	GetAll(req dto.GetAllProductRequest) ([]dto.GetAllProductResponse, dto.Pagination)
	DeleteById(id uuid.UUID)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) IRepository {
	return &repository{
		db: db,
	}
}
