package dto

import (
	"time"

	"github.com/google/uuid"
)

type WebSocketChat struct {
	Type       string     `json:"type"`
	ID         uuid.UUID  `json:"id"`
	Message    string     `json:"message"`
	SenderID   uuid.UUID  `json:"sender_id"`
	ReceiverID uuid.UUID  `json:"receiver_id"`
	ProductID  *uuid.UUID `json:"product_id"`
	CreatedAt  time.Time  `json:"created_at"`
}
