package user

import "testing"

func TestValidateNewUserAcceptsValidData(t *testing.T) {
	if err := ValidateNewUser("Andrey", "andreysantos@chipcode.com", "senha-forte"); err != nil {
		t.Fatalf("não esperava erro: %v", err)
	}
}

func TestValidateNewUserRejectsShortPassword(t *testing.T) {
	if err := ValidateNewUser("Andrey", "andreysantos@chipcode.com", "123"); err == nil {
		t.Fatal("esperava erro para senha curta")
	}
}

func TestValidateNewUserRejectsPasswordLongerThanBcryptLimit(t *testing.T) {
	if err := ValidateNewUser("Andrey", "andreysantos@chipcode.com", string(make([]byte, 73))); err == nil {
		t.Fatal("esperava erro para senha acima do limite bcrypt")
	}
}

func TestValidateNewUserRejectsEmailOutsideChipcode(t *testing.T) {
	if err := ValidateNewUser("Andrey", "andrey@gmail.com", "senha-forte"); err == nil {
		t.Fatal("esperava erro para domínio externo")
	}
}
