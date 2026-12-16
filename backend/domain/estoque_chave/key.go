package estoquechave

import (
	"fmt"
	"time"

	"github.com/rs/xid"
	"gorm.io/gorm"
)

type Chave struct {
	Id         string `json:"id" gorm:"primaryKey;size:32"`
	Marca      string `json:"marca" gorm:"not null"`
	Modelo     string `json:"modelo" gorm:"not null"`
	Quantidade int    `json:"quantidade" gorm:"not null;default:0;check:chaves_quantidade_nao_negativa,quantidade >= 0"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`
}

func NewChave(marca, modelo string, quantidade int) (*Chave, error) {
	chave := &Chave{
		Id:         xid.New().String(),
		Marca:      marca,
		Modelo:     modelo,
		Quantidade: quantidade,
		CreatedAt:  time.Now(),
	}

	//chamando metodo error
	err := chave.ValidarError()
	if err != nil {
		return nil, err
	}

	return chave, nil
}

func (k *Chave) ValidarError() error {
	if k.Marca == "" || k.Modelo == "" {
		return fmt.Errorf("[Error ao Criar marca]")
	} else if k.Quantidade < 0 {
		return fmt.Errorf("quantidade não pode ser negativa")
	}

	return nil
}
