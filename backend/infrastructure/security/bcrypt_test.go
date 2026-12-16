package security

import "testing"

func TestBcryptHasherHashesAndValidatesPassword(t *testing.T) {
	hasher := NewBcryptHasher()
	hash, err := hasher.Hash("senha-forte-para-teste")
	if err != nil {
		t.Fatal(err)
	}
	if hash == "senha-forte-para-teste" {
		t.Fatal("a senha não deve ser armazenada em texto puro")
	}
	if err := hasher.Compare(hash, "senha-forte-para-teste"); err != nil {
		t.Fatalf("senha correta rejeitada: %v", err)
	}
	if err := hasher.Compare(hash, "senha-incorreta"); err == nil {
		t.Fatal("senha incorreta foi aceita")
	}
}
