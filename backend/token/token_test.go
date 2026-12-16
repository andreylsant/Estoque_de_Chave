package token

import (
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

func TestServiceClaimsGeneratesSignedExpiringToken(t *testing.T) {
	service, err := NewServiceClaims("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := service.Generate("user-123")
	if err != nil {
		t.Fatal(err)
	}
	claims := &Claims{}
	parsed, err := jwt.ParseWithClaims(raw, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte("0123456789abcdef0123456789abcdef"), nil
	})
	if err != nil || !parsed.Valid {
		t.Fatalf("token não validado: %v", err)
	}
	if claims.UserID != "user-123" || claims.ExpiresAt == nil {
		t.Fatalf("claims inesperados: %+v", claims)
	}
}

func TestNewServiceClaimsRejectsShortSecret(t *testing.T) {
	if _, err := NewServiceClaims("curto"); err == nil {
		t.Fatal("segredo curto foi aceito")
	}
}
