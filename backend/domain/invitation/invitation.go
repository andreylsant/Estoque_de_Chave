package invitation

import (
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/andreylsant/estoque_de_chave/backend/domain/user"
)

type Invitation struct {
	ID           string     `gorm:"primaryKey;size:32" json:"id"`
	Email        string     `gorm:"index:idx_invitations_email;not null" json:"email"`
	TokenHash    string     `gorm:"size:64;not null;uniqueIndex:idx_invitations_token_hash" json:"-"`
	Role         user.Role  `gorm:"size:32;not null" json:"papel"`
	ReportAccess bool       `gorm:"not null;default:false" json:"acessoRelatorios"`
	ExpiresAt    time.Time  `gorm:"not null" json:"expiraEm"`
	UsedAt       *time.Time `json:"usadoEm"`
	RevokedAt    *time.Time `json:"revogadoEm"`
	CreatedAt    time.Time  `gorm:"not null" json:"criadoEm"`
}

func Validate(email string, role user.Role) error {
	email = strings.TrimSpace(email)
	if _, err := mail.ParseAddress(email); err != nil {
		return errors.New("email inválido")
	}
	if !strings.HasSuffix(strings.ToLower(email), "@chipcode.com") {
		return errors.New("email inválido: utilize um email @chipcode.com")
	}
	if role != user.RoleAdmin && role != user.RoleFuncionario {
		return errors.New("papel inválido")
	}
	return nil
}
