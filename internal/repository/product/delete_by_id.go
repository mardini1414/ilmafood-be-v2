package product

import (
	"ilmafood/internal/model"

	"github.com/google/uuid"
)

func (r *repository) DeleteById(id uuid.UUID) {
	var product model.Product
	r.db.Delete(&product, id)
}
