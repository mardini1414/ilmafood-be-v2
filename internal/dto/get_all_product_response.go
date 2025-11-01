package dto

import "github.com/google/uuid"

type GetAllProductResponse struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Discount int       `json:"discount"`
	Price    int       `json:"price"`
	Images   []string  `json:"images"`
}
