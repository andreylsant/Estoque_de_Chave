package user

import (
	"errors"
	"time"
)

var ErrInvalidPasswordResetToken = errors.New("token de recuperação inválido ou expirado")

type PasswordReset struct {
	ID        string     `gorm:"primaryKey;size:32" json:"-"`
	UserID    string     `gorm:"size:32;not null;index:idx_password_resets_user_id" json:"-"`
	TokenHash string     `gorm:"size:64;not null;uniqueIndex:idx_password_resets_token_hash" json:"-"`
	ExpiresAt time.Time  `gorm:"not null" json:"-"`
	UsedAt    *time.Time `json:"-"`
	CreatedAt time.Time  `json:"-"`
	User      User       `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
}
