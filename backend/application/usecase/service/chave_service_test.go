package service

import (
	"context"
	"errors"
	"testing"

	estoquechave "github.com/andreylsant/estoque_de_chave/backend/domain/estoque_chave"
)

type chaveRepoFake struct {
	adjusted  *estoquechave.Chave
	adjustErr error
}

func (f *chaveRepoFake) Save(context.Context, *estoquechave.Chave) error   { return nil }
func (f *chaveRepoFake) Update(context.Context, *estoquechave.Chave) error { return nil }
func (f *chaveRepoFake) Get(context.Context) ([]estoquechave.Chave, error) { return nil, nil }
func (f *chaveRepoFake) GetKeyID(context.Context, string) (*estoquechave.Chave, error) {
	return nil, nil
}
func (f *chaveRepoFake) DeleteID(context.Context, string) error { return nil }
func (f *chaveRepoFake) AdjustStock(context.Context, string, int, string) (*estoquechave.Chave, error) {
	return f.adjusted, f.adjustErr
}

func TestAdjustStockRejectsZeroQuantity(t *testing.T) {
	svc := Service{Repository: &chaveRepoFake{}}
	_, err := svc.AdjustStock(context.Background(), "id", 0, "entrada")
	if err == nil {
		t.Fatal("esperava erro para quantidade zero")
	}
}

func TestAdjustStockRejectsInvalidType(t *testing.T) {
	svc := Service{Repository: &chaveRepoFake{}}
	_, err := svc.AdjustStock(context.Background(), "id", 5, "ajuste")
	if err == nil {
		t.Fatal("esperava erro para tipo inválido")
	}
}

func TestAdjustStockRejectsNegativeQuantity(t *testing.T) {
	svc := Service{Repository: &chaveRepoFake{}}
	_, err := svc.AdjustStock(context.Background(), "id", -5, "entrada")
	if err == nil {
		t.Fatal("esperava erro para quantidade negativa")
	}
}

func TestAdjustStockPropagatesRepositoryError(t *testing.T) {
	repo := &chaveRepoFake{adjustErr: errors.New("estoque insuficiente")}
	svc := Service{Repository: repo}
	_, err := svc.AdjustStock(context.Background(), "id", 5, "saida")
	if err == nil {
		t.Fatal("esperava erro do repositório")
	}
}
