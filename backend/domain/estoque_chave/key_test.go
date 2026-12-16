package estoquechave

import "testing"

func TestNewChave(t *testing.T) {
	k, err := NewChave("Stam", "799", 0)
	if err != nil {
		t.Fatalf("estoque zero deve ser permitido: %v", err)
	}
	if k.Quantidade != 0 {
		t.Fatalf("quantidade=%d", k.Quantidade)
	}
}
func TestNewChaveRejectsMissingFields(t *testing.T) {
	if _, err := NewChave("", "799", 1); err == nil {
		t.Fatal("esperava erro para marca vazia")
	}
	if _, err := NewChave("Stam", "", 1); err == nil {
		t.Fatal("esperava erro para modelo vazio")
	}
}
func TestNewChaveRejectsNegativeQuantity(t *testing.T) {
	if _, err := NewChave("Stam", "799", -1); err == nil {
		t.Fatal("esperava erro para quantidade negativa")
	}
}
