package dto

import "github.com/google/uuid"

type GetAllChatRequest struct {
	SenderID   uuid.UUID
	ReceiverID uuid.UUID
	Pagination Pagination
}
