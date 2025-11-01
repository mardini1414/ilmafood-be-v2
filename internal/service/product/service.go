package product

import (
	"ilmafood/internal/dto"
	"ilmafood/internal/model"
	"ilmafood/internal/repository/product"

	"github.com/google/uuid"
)

type IService interface {
	Create(req dto.CreateOrUpdateProductRequest) (model.Product, error)
	Update(req dto.CreateOrUpdateProductRequest, id uuid.UUID) (model.Product, error)
	GetAll(req dto.GetAllProductRequest) ([]dto.GetAllProductResponse, dto.Pagination)
	GetDetail(id uuid.UUID) (dto.ProductResponse, error)
	DeleteById(id uuid.UUID) (dto.ProductResponse, error)
}

type service struct {
	repo product.IRepository
}

func NewService(repo product.IRepository) IService {
	return &service{
		repo: repo,
	}
}
