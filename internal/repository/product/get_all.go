package product

import (
	"ilmafood/internal/dto"
	"ilmafood/internal/model"
	"ilmafood/pkg"
)

func (r *repository) GetAll(req dto.GetAllProductRequest) ([]dto.GetAllProductResponse, dto.Pagination) {
	var count int64

	var product []model.Product
	query := r.db.Model(&product)

	if req.Name != "" {
		query.Where("name ilike ?", "%"+req.Name+"%")
	}

	if req.Category != "" {
		query.Where("category = ?", req.Category)
	}

	if req.DiscountGreaterThanEqual > 0 {
		query.Where("discount >= ?", req.DiscountGreaterThanEqual)
	}

	query.Count(&count)
	query.Scopes(pkg.Paginate(req.Pagination)).Order("created_at DESC").Preload("Images").Find(&product)

	paginateResponse := dto.Pagination{
		Page:  int(req.Pagination.Page),
		Size:  req.Pagination.Size,
		Total: count,
	}

	responses := mapProductsToDTO(product)

	return responses, paginateResponse
}

func mapProductsToDTO(products []model.Product) []dto.GetAllProductResponse {
	responses := make([]dto.GetAllProductResponse, 0, len(products))
	for _, p := range products {
		imageUrls := make([]string, len(p.Images))
		for i, img := range p.Images {
			imageUrls[i] = img.URL
		}

		responses = append(responses, dto.GetAllProductResponse{
			ID:       p.ID,
			Name:     p.Name,
			Discount: p.Discount,
			Price:    p.Price,
			Images:   imageUrls,
		})
	}
	return responses
}
