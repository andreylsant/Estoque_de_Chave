package gormrepo

import (
	"context"
	"errors"
	"fmt"
	estoquechave "github.com/andreylsant/estoque_de_chave/backend/domain/estoque_chave"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type DBDeChave struct{ DB *gorm.DB }

func NewDBDeChave(db *gorm.DB) *DBDeChave { return &DBDeChave{DB: db} }
func (r *DBDeChave) Save(ctx context.Context, k *estoquechave.Chave) error {
	return r.DB.WithContext(ctx).Create(k).Error
}

func (r *DBDeChave) Update(ctx context.Context, k *estoquechave.Chave) error {
	return r.DB.WithContext(ctx).Model(k).Select("Marca", "Modelo", "Quantidade", "UpdatedAt").Updates(k).Error
}

func (r *DBDeChave) Get(ctx context.Context) ([]estoquechave.Chave, error) {
	var list []estoquechave.Chave
	err := r.DB.WithContext(ctx).Find(&list).Error
	return list, err
}

func (r *DBDeChave) GetKeyID(ctx context.Context, id string) (*estoquechave.Chave, error) {
	var k estoquechave.Chave
	err := r.DB.WithContext(ctx).First(&k, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, gorm.ErrRecordNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("buscar chave por ID: %w", err)
	}
	return &k, nil
}

func (r *DBDeChave) DeleteID(ctx context.Context, id string) error {
	res := r.DB.WithContext(ctx).Delete(&estoquechave.Chave{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *DBDeChave) AdjustStock(ctx context.Context, id string, qty int, kind string) (*estoquechave.Chave, error) {
	var updated estoquechave.Chave
	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&updated, "id = ?", id).Error; err != nil {
			return err
		}
		if kind == "saida" && updated.Quantidade < qty {
			return errors.New("estoque insuficiente")
		}
		if kind == "entrada" {
			updated.Quantidade += qty
		} else {
			updated.Quantidade -= qty
		}
		return tx.Model(&updated).Update("quantidade", updated.Quantidade).Error
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}
