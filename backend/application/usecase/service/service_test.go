package service

import (
	"context"
	"errors"
	loginuser "github.com/andreylsant/estoque_de_chave/backend/domain/login_user"
	"testing"
)

type loginRepoFake struct {
	saved   *loginuser.Login
	saveErr error
}

func (f *loginRepoFake) SaveLogin(_ context.Context, l *loginuser.Login) error {
	f.saved = l
	return f.saveErr
}
func (f *loginRepoFake) VerificaEmail(_ context.Context, email string) (*loginuser.Login, error) {
	return nil, errors.New("not implemented")
}

type tokenFake struct{}

func (tokenFake) Generate(string) (string, error) { return "jwt-fake", nil }

type hasherFake struct{}

func (hasherFake) Hash(string) (string, error)  { return "$2a$10$hash-fake", nil }
func (hasherFake) Compare(string, string) error { return nil }

func TestCreateLoginHashesPassword(t *testing.T) {
	repo := &loginRepoFake{}
	svc := LoginService{RepositoryLogin: repo, Hasher: hasherFake{}, Token: tokenFake{}}
	email, err := svc.CreateLogin(context.Background(), LoginInput{Email: "teste@chipcode.com", Senha: "senha123"})
	if err != nil {
		t.Fatal(err)
	}
	if email != "teste@chipcode.com" {
		t.Fatalf("email inesperado: %s", email)
	}
	if repo.saved == nil || repo.saved.Senha == "senha123" {
		t.Fatal("senha não foi armazenada com hash")
	}
}
func TestCreateLoginReturnsRepositoryError(t *testing.T) {
	repo := &loginRepoFake{saveErr: errors.New("db indisponível")}
	svc := LoginService{RepositoryLogin: repo, Hasher: hasherFake{}}
	_, err := svc.CreateLogin(context.Background(), LoginInput{Email: "teste@chipcode.com", Senha: "senha123"})
	if err == nil {
		t.Fatal("esperava erro do repositório")
	}
}
