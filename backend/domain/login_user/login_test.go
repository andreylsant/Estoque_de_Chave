package loginuser

import "testing"

func TestNewLoginAcceptsValidChipcodeEmail(t *testing.T) {
	login, err := NewLogin("funcionario@chipcode.com", "senha-forte")
	if err != nil {
		t.Fatalf("não esperava erro: %v", err)
	}
	if login.Email != "funcionario@chipcode.com" {
		t.Fatalf("email inesperado: %s", login.Email)
	}
}
func TestNewLoginRejectsInvalidEmail(t *testing.T) {
	if _, err := NewLogin("email-invalido", "senha"); err == nil {
		t.Fatal("esperava erro para email inválido")
	}
}
func TestNewLoginRejectsEmptyPassword(t *testing.T) {
	if _, err := NewLogin("funcionario@chipcode.com", ""); err == nil {
		t.Fatal("esperava erro para senha vazia")
	}
}
