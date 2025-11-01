package chat

import (
	"ilmafood/internal/model"

	"github.com/google/uuid"
)

func (r *repository) IsUnreadedExists(senderID *uuid.UUID, receiverID uuid.UUID) (bool, error) {
	var exists bool
	var model model.Chat

	query := r.db.Model(&model)
	query.Select("1").
		Where("readed_at IS NULL").
		Where("receiver_id = ?", receiverID)

	if senderID != nil {
		query.Where("sender_id = ?", &senderID)
	}

	err := r.db.Raw(`
    SELECT EXISTS(
        ?
    )`, query).Scan(&exists).Error

	if err != nil {
		return false, err
	}

	return exists, nil

}
