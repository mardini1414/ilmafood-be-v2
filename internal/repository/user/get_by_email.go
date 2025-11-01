package user

import (
	"errors"
	"ilmafood/internal/model"

	"gorm.io/gorm"
)

func (r *repository) GetByEmail(email string) (model.User, error) {
	user := model.User{}
	err := r.db.Take(&user, "email = ?", email).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return user, err
	}

	return user, nil
}
