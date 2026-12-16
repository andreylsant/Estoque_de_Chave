package gormrepo

import (
	"github.com/andreylsant/estoque_de_chave/backend/domain/invitation"
	"github.com/andreylsant/estoque_de_chave/backend/domain/user"
)

var (
	_ = user.RoleAdmin
	_ = invitation.Invitation{}
)

type Chave struct {
	Id         string `json:"id"`
	Marca      string `json:"marca"`
	Modelo     string `json:"modelo"`
	Quantidade int    `json:"quantidade"`
}
type Login struct {
	Id    string `json:"id"`
	Email string `json:"email"`
	Senha string `json:"senha"`
}
