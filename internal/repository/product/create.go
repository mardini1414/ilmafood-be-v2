package product

import (
	"ilmafood/internal/dto"
	"ilmafood/internal/model"
)

func (r *repository) Create(req dto.CreateOrUpdateProductRequest) (model.Product, error) {

	images := make([]model.ProductImage, 0, len(req.Images))

	for _, img := range req.Images {
		images = append(images, model.ProductImage{
			URL: *img,
		})
	}

	product := model.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Category:    req.Category,
		Discount:    req.Discount,
		Images:      images,
	}

	if err := r.db.Create(&product).Error; err != nil {
		return product, err
	}

	return product, nil
}
