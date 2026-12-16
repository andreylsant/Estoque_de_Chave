package invitation

import (
	"testing"

	"github.com/andreylsant/estoque_de_chave/backend/domain/user"
)

func TestValidateAcceptsEmployee(t *testing.T) {
	if err := Validate("funcionario@chipcode.com", user.RoleFuncionario); err != nil {
		t.Fatalf("não esperava erro: %v", err)
	}
}

func TestValidateRejectsInvalidRole(t *testing.T) {
	if err := Validate("funcionario@chipcode.com", user.Role("outro")); err == nil {
		t.Fatal("esperava erro para papel inválido")
	}
}
