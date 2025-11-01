package dto

import (
	"time"

	"github.com/google/uuid"
)

type GetUserChatResponse struct {
	ID            uuid.UUID `json:"id"`
	Name          string    `json:"name"`
	Unread        int       `json:"unread"`
	LastMessageAt time.Time `json:"last_message_at"`
}
