package chat

import (
	"ilmafood/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func (r *repository) Read(senderID uuid.UUID, receiverID uuid.UUID) error {
	var chat model.Chat
	err := r.db.Model(&chat).
		Where("sender_id = ?", senderID).
		Where("receiver_id = ?", receiverID).
		Update("readed_at", gorm.Expr("NOW()")).Error
	if err != nil {
		return err
	}

	return nil
}
