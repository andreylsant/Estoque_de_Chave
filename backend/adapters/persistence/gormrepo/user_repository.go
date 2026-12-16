package gormrepo

import (
	"context"
	"errors"
	"fmt"

	domainuser "github.com/andreylsant/estoque_de_chave/backend/domain/user"
	"gorm.io/gorm"
)

type UserRepository struct {
	DB *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{DB: db}
}

func (r *UserRepository) Create(ctx context.Context, u *domainuser.User) error {
	if r == nil || r.DB == nil {
		return errors.New("repositório de usuários sem conexão")
	}
	if err := r.DB.WithContext(ctx).Create(u).Error; err != nil {
		return fmt.Errorf("criar usuário: %w", err)
	}
	return nil
}

func (r *UserRepository) CreateInitialAdminIfNoUsers(ctx context.Context, u *domainuser.User) (bool, error) {
	if r == nil || r.DB == nil {
		return false, errors.New("repositório de usuários sem conexão")
	}
	created := false
	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", int64(724193640219)).Error; err != nil {
			return fmt.Errorf("bloquear criação do administrador inicial: %w", err)
		}
		var count int64
		if err := tx.Model(&domainuser.User{}).Count(&count).Error; err != nil {
			return fmt.Errorf("contar usuários: %w", err)
		}
		if count != 0 {
			return nil
		}
		if err := tx.Create(u).Error; err != nil {
			return fmt.Errorf("criar administrador inicial: %w", err)
		}
		created = true
		return nil
	})
	return created, err
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (*domainuser.User, error) {
	if r == nil || r.DB == nil {
		return nil, errors.New("repositório de usuários sem conexão")
	}
	var u domainuser.User
	err := r.DB.WithContext(ctx).First(&u, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domainuser.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("buscar usuário por ID: %w", err)
	}
	return &u, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domainuser.User, error) {
	if r == nil || r.DB == nil {
		return nil, errors.New("repositório de usuários sem conexão")
	}
	var u domainuser.User
	err := r.DB.WithContext(ctx).Where("email = ?", email).First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domainuser.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("buscar usuário por email: %w", err)
	}
	return &u, nil
}

func (r *UserRepository) List(ctx context.Context) ([]domainuser.User, error) {
	if r == nil || r.DB == nil {
		return nil, errors.New("repositório de usuários sem conexão")
	}
	var users []domainuser.User
	err := r.DB.WithContext(ctx).Order("created_at DESC").Find(&users).Error
	if err != nil {
		return nil, fmt.Errorf("listar usuários: %w", err)
	}
	return users, nil
}

func (r *UserRepository) Update(ctx context.Context, u *domainuser.User) error {
	if r == nil || r.DB == nil {
		return errors.New("repositório de usuários sem conexão")
	}
	if err := r.DB.WithContext(ctx).Save(u).Error; err != nil {
		return fmt.Errorf("atualizar usuário: %w", err)
	}
	return nil
}

func (r *UserRepository) Count(ctx context.Context) (int64, error) {
	if r == nil || r.DB == nil {
		return 0, errors.New("repositório de usuários sem conexão")
	}
	var count int64
	err := r.DB.WithContext(ctx).Model(&domainuser.User{}).Count(&count).Error
	return count, err
}
