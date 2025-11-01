package product

import (
	"ilmafood/internal/dto"
	"ilmafood/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func (r *repository) Update(req dto.CreateOrUpdateProductRequest, id uuid.UUID) (model.Product, error) {

	images := make([]model.ProductImage, 0, len(req.Images))

	for _, img := range req.Images {
		images = append(images, model.ProductImage{
			URL: *img,
		})
	}

	product := model.Product{
		ID:          id,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Category:    req.Category,
		Discount:    req.Discount,
		Images:      images,
	}

	err := r.db.Transaction(func(tx *gorm.DB) error {
		var err error

		if err := tx.Model(model.ProductImage{}).Where("product_id = ? AND url NOT IN ?", id, req.Images).
			Delete(&model.ProductImage{}).Error; err != nil {
			return err
		}

		if err := tx.Session(&gorm.Session{FullSaveAssociations: true}).Where("id = ?", id).Updates(&product).Error; err != nil {
			return err
		}
		return err
	})

	if err != nil {
		return product, err
	}

	return product, nil
}
