package dto

import "github.com/google/uuid"

type CreateChatRequest struct {
	Message    string     `json:"message" binding:"required"`
	SenderID   uuid.UUID  `json:"sender_id" binding:"required"`
	ReceiverID uuid.UUID  `json:"receiver_id" binding:"required"`
	ProductID  *uuid.UUID `json:"product_id"`
}
