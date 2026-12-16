package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/andreylsant/estoque_de_chave/backend/application/ports"
	loginuser "github.com/andreylsant/estoque_de_chave/backend/domain/login_user"
)

type LoginInput struct {
	Email string `json:"email"`
	Senha string `json:"senha"`
}
type LoginService struct {
	RepositoryLogin ports.LoginRepository
	Hasher          ports.PasswordHasher
	Token           ports.TokenGenerator
}

func (l *LoginService) CreateLogin(ctx context.Context, input LoginInput) (string, error) {
	newLogin, err := loginuser.NewLogin(input.Email, input.Senha)
	if err != nil {
		return "", err
	}
	if l.Hasher == nil {
		return "", errors.New("serviço de senhas não configurado")
	}
	hash, err := l.Hasher.Hash(newLogin.Senha)
	if err != nil {
		return "", err
	}
	newLogin.Senha = hash
	if err = l.RepositoryLogin.SaveLogin(ctx, newLogin); err != nil {
		return "", fmt.Errorf("salvar usuário: %w", err)
	}
	return newLogin.Email, nil
}
func (l *LoginService) ValidarLogin(ctx context.Context, input LoginInput) (string, error) {
	usuario, err := l.RepositoryLogin.VerificaEmail(ctx, input.Email)
	if err != nil {
		return "", err
	}
	if l.Hasher == nil {
		return "", errors.New("serviço de senhas não configurado")
	}
	if err = l.Hasher.Compare(usuario.Senha, input.Senha); err != nil {
		return "", errors.New("email ou senha inválidos")
	}
	if l.Token == nil {
		return "", errors.New("serviço de tokens não configurado")
	}
	token, err := l.Token.Generate(usuario.Id)
	if err != nil {
		return "", fmt.Errorf("gerar token: %w", err)
	}
	return token, nil
}
