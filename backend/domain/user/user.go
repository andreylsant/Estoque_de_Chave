package user

import (
	"errors"
	"net/mail"
	"strings"
	"time"
)

var ErrNotFound = errors.New("usuário não encontrado")

type Role string

const (
	RoleAdmin       Role = "administrador"
	RoleFuncionario Role = "funcionario"
)

type User struct {
	ID           string    `gorm:"primaryKey;size:32" json:"id"`
	Name         string    `gorm:"not null" json:"nome"`
	Email        string    `gorm:"uniqueIndex:idx_users_email;not null" json:"email"`
	Password     string    `gorm:"column:senha_hash;not null" json:"-"`
	Role         Role      `gorm:"size:32;not null" json:"papel"`
	Active       bool      `gorm:"not null;default:true" json:"ativo"`
	ReportAccess bool      `gorm:"not null;default:false" json:"acessoRelatorios"`
	CreatedAt    time.Time `json:"criadoEm"`
	UpdatedAt    time.Time `json:"atualizadoEm"`
}

func ValidateNewUser(name, email, password string) error {
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)
	password = strings.TrimSpace(password)
	if name == "" {
		return errors.New("nome é obrigatório")
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return errors.New("email inválido")
	}
	if !strings.HasSuffix(strings.ToLower(email), "@chipcode.com") {
		return errors.New("email inválido: utilize um email @chipcode.com")
	}
	if len(password) < 8 {
		return errors.New("senha deve ter pelo menos 8 caracteres")
	}
	if len(password) > 72 {
		return errors.New("senha deve ter no máximo 72 bytes")
	}
	return nil
}
