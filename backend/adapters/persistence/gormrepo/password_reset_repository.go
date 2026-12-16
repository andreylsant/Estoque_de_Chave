package gormrepo

import (
	"context"
	"errors"
	"fmt"
	"time"

	domainuser "github.com/andreylsant/estoque_de_chave/backend/domain/user"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PasswordResetRepository struct {
	DB *gorm.DB
}

func NewPasswordResetRepository(db *gorm.DB) *PasswordResetRepository {
	return &PasswordResetRepository{DB: db}
}

func (r *PasswordResetRepository) Create(ctx context.Context, reset *domainuser.PasswordReset) error {
	if r == nil || r.DB == nil {
		return errors.New("repositório de recuperação sem conexão")
	}
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&domainuser.PasswordReset{}).
			Where("user_id = ? AND used_at IS NULL", reset.UserID).
			Update("used_at", reset.CreatedAt).Error; err != nil {
			return fmt.Errorf("invalidar tokens anteriores: %w", err)
		}
		if err := tx.Create(reset).Error; err != nil {
			return fmt.Errorf("salvar token de recuperação: %w", err)
		}
		return nil
	})
}

func (r *PasswordResetRepository) Consume(ctx context.Context, tokenHash, passwordHash string, now time.Time) error {
	if r == nil || r.DB == nil {
		return errors.New("repositório de recuperação sem conexão")
	}
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var reset domainuser.PasswordReset
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("token_hash = ? AND used_at IS NULL AND expires_at > ?", tokenHash, now).
			First(&reset).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domainuser.ErrInvalidPasswordResetToken
		}
		if err != nil {
			return fmt.Errorf("buscar token de recuperação: %w", err)
		}

		result := tx.Model(&domainuser.User{}).Where("id = ?", reset.UserID).
			Updates(map[string]interface{}{"senha_hash": passwordHash, "updated_at": now})
		if result.Error != nil {
			return fmt.Errorf("atualizar senha: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return domainuser.ErrInvalidPasswordResetToken
		}
		if err := tx.Model(&domainuser.PasswordReset{}).
			Where("id = ? AND used_at IS NULL", reset.ID).
			Update("used_at", now).Error; err != nil {
			return fmt.Errorf("consumir token de recuperação: %w", err)
		}
		return nil
	})
}

func (r *PasswordResetRepository) MarkUsed(ctx context.Context, id string, now time.Time) error {
	if r == nil || r.DB == nil {
		return errors.New("repositório de recuperação sem conexão")
	}
	if err := r.DB.WithContext(ctx).Model(&domainuser.PasswordReset{}).
		Where("id = ? AND used_at IS NULL", id).
		Update("used_at", now).Error; err != nil {
		return fmt.Errorf("invalidar token de recuperação: %w", err)
	}
	return nil
}
