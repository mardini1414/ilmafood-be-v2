package chat

import (
	"ilmafood/internal/constant"
	"ilmafood/internal/dto"
	"ilmafood/pkg"
)

func (r *repository) GetUserChat(req dto.Pagination) ([]dto.GetUserChatResponse, dto.Pagination) {
	var count int64
	var users []dto.GetUserChatResponse

	subQuery := r.db.Table("users u").
		Select("u.id, u.name, COUNT(*) FILTER (WHERE c.readed_at IS NULL) AS unread, MAX(c.created_at) as last_message_at").
		Joins("JOIN chats c ON u.id = c.sender_id").
		Where("u.role_id != ?", constant.ROLE_ADMIN).
		Group("u.id, u.name")

	r.db.Table("(?) as sub", subQuery).Count(&count)

	subQuery.
		Scopes(pkg.Paginate(req)).
		Order("last_message_at DESC").
		Scan(&users)

	paginateResponse := dto.Pagination{
		Page:  int(req.Page),
		Size:  req.Size,
		Total: count,
	}

	return users, paginateResponse
}
