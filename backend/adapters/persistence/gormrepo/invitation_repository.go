package gormrepo

import (
	"context"
	"errors"

	domaininvitation "github.com/andreylsant/estoque_de_chave/backend/domain/invitation"
	"gorm.io/gorm"
)

type InvitationRepository struct {
	DB *gorm.DB
}

func NewInvitationRepository(db *gorm.DB) *InvitationRepository {
	return &InvitationRepository{DB: db}
}

func (r *InvitationRepository) Create(ctx context.Context, i *domaininvitation.Invitation) error {
	return r.DB.WithContext(ctx).Create(i).Error
}

func (r *InvitationRepository) GetActiveByHash(ctx context.Context, hash string) (*domaininvitation.Invitation, error) {
	var i domaininvitation.Invitation
	err := r.DB.WithContext(ctx).
		Where("token_hash = ? AND used_at IS NULL AND revoked_at IS NULL", hash).
		First(&i).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, gorm.ErrRecordNotFound
	}
	return &i, err
}

func (r *InvitationRepository) Revoke(ctx context.Context, id string) error {
	return r.DB.WithContext(ctx).Model(&domaininvitation.Invitation{}).
		Where("id = ?", id).
		Update("revoked_at", gorm.Expr("CURRENT_TIMESTAMP")).Error
}

func (r *InvitationRepository) MarkUsed(ctx context.Context, id string) error {
	return r.DB.WithContext(ctx).Model(&domaininvitation.Invitation{}).
		Where("id = ?", id).
		Update("used_at", gorm.Expr("CURRENT_TIMESTAMP")).Error
}
