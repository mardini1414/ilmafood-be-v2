package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Chat struct {
	ID         uuid.UUID  `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Message    string     `gorm:"type:text;not null"`
	SenderID   uuid.UUID  `gorm:"type:uuid;not null"`
	ReceiverID uuid.UUID  `gorm:"type:uuid;not null"`
	ProductID  *uuid.UUID `gorm:"type:uuid"`
	ReadedAt   *time.Time

	CreatedAt time.Time      `gorm:"autoCreateTime"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
}
