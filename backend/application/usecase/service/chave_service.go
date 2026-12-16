package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/andreylsant/estoque_de_chave/backend/application/ports"
	estoquechave "github.com/andreylsant/estoque_de_chave/backend/domain/estoque_chave"
)

type ProdutoInput struct {
	Marca      string `json:"marca"`
	Modelo     string `json:"modelo"`
	Quantidade int    `json:"quantidade"`
}
type Service struct{ Repository ports.ChaveRepository }

func (s *Service) Create(ctx context.Context, input ProdutoInput) error {
	chave, err := estoquechave.NewChave(input.Marca, input.Modelo, input.Quantidade)
	if err != nil {
		return err
	}
	return s.Repository.Save(ctx, chave)
}

func (s *Service) Get(ctx context.Context) ([]estoquechave.Chave, error) {
	return s.Repository.Get(ctx)
}

func (s *Service) Update(ctx context.Context, id string, input ProdutoInput) error {
	if id == "" {
		return errors.New("ID da chave não informado")
	}
	chave, err := s.Repository.GetKeyID(ctx, id)
	if err != nil {
		return err
	}
	updated, err := estoquechave.NewChave(input.Marca, input.Modelo, input.Quantidade)
	if err != nil {
		return err
	}
	chave.Marca, chave.Modelo, chave.Quantidade = updated.Marca, updated.Modelo, updated.Quantidade
	return s.Repository.Update(ctx, chave)
}

func (s *Service) AdjustStock(ctx context.Context, id string, quantidade int, tipo string) (*estoquechave.Chave, error) {
	if quantidade <= 0 {
		return nil, errors.New("quantidade deve ser maior que zero")
	}
	if tipo != "entrada" && tipo != "saida" {
		return nil, errors.New("tipo deve ser entrada ou saida")
	}
	return s.Repository.AdjustStock(ctx, id, quantidade, tipo)
}

func (s *Service) ServiceGetId(ctx context.Context, id string) (*estoquechave.Chave, error) {
	if id == "" {
		return nil, fmt.Errorf("ID da chave não informado")
	}
	return s.Repository.GetKeyID(ctx, id)
}

func (s *Service) ServiceDeleteID(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("ID da chave não informado")
	}
	return s.Repository.DeleteID(ctx, id)
}
