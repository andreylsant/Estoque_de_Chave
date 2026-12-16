package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/andreylsant/estoque_de_chave/backend/application/ports"
	domaininvitation "github.com/andreylsant/estoque_de_chave/backend/domain/invitation"
	domainuser "github.com/andreylsant/estoque_de_chave/backend/domain/user"
	"github.com/rs/xid"
)

var ErrInvalidCredentials = errors.New("email ou senha inválidos")
var ErrAccountDisabled = errors.New("usuário desativado")

const BootstrapAdminEmail = "andreysantos@chipcode.com"

type InviteInput struct {
	Email            string `json:"email"`
	Papel            string `json:"papel"`
	AcessoRelatorios bool   `json:"acessoRelatorios"`
}

type AcceptInviteInput struct {
	Nome  string `json:"nome"`
	Senha string `json:"senha"`
}

type UserService struct {
	Users       ports.UserRepository
	Invitations ports.InvitationRepository
	Hasher      ports.PasswordHasher
	Token       ports.TokenGenerator
}

func (s *UserService) CreateInvitation(ctx context.Context, input InviteInput) (*domaininvitation.Invitation, string, error) {
	role := domainuser.Role(strings.TrimSpace(input.Papel))
	if err := domaininvitation.Validate(input.Email, role); err != nil {
		return nil, "", err
	}
	rawToken, err := randomToken()
	if err != nil {
		return nil, "", err
	}
	hash := hashInvitationToken(rawToken)
	now := time.Now()
	invite := &domaininvitation.Invitation{
		ID:           xid.New().String(),
		Email:        strings.TrimSpace(input.Email),
		TokenHash:    hash,
		Role:         role,
		ReportAccess: input.AcessoRelatorios,
		ExpiresAt:    now.Add(24 * time.Hour),
		CreatedAt:    now,
	}
	if err := s.Invitations.Create(ctx, invite); err != nil {
		return nil, "", err
	}
	return invite, rawToken, nil
}

func (s *UserService) AcceptInvitation(ctx context.Context, rawToken string, input AcceptInviteInput) (*domainuser.User, error) {
	if s == nil || s.Users == nil || s.Invitations == nil || s.Hasher == nil {
		return nil, errors.New("serviço de usuários não configurado")
	}
	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" {
		return nil, errors.New("convite inválido")
	}
	invite, err := s.Invitations.GetActiveByHash(ctx, hashInvitationToken(rawToken))
	if err != nil {
		return nil, errors.New("convite inválido ou expirado")
	}
	if !invite.ExpiresAt.After(time.Now()) {
		return nil, errors.New("convite expirado")
	}
	if err := domainuser.ValidateNewUser(input.Nome, invite.Email, input.Senha); err != nil {
		return nil, err
	}
	if _, err := s.Users.GetByEmail(ctx, invite.Email); err == nil {
		return nil, errors.New("já existe uma conta para este e-mail")
	} else if !errors.Is(err, domainuser.ErrNotFound) {
		return nil, fmt.Errorf("verificar usuário existente: %w", err)
	}
	passwordHash, err := s.Hasher.Hash(input.Senha)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	user := &domainuser.User{
		ID:           xid.New().String(),
		Name:         strings.TrimSpace(input.Nome),
		Email:        invite.Email,
		Password:     passwordHash,
		Role:         invite.Role,
		Active:       true,
		ReportAccess: invite.ReportAccess,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.Users.Create(ctx, user); err != nil {
		return nil, err
	}
	if err := s.Invitations.MarkUsed(ctx, invite.ID); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) Authenticate(ctx context.Context, email, password string) (*domainuser.User, error) {
	if s == nil || s.Users == nil || s.Hasher == nil {
		return nil, errors.New("serviço de usuários não configurado")
	}
	user, err := s.Users.GetByEmail(ctx, strings.TrimSpace(email))
	if err != nil {
		if errors.Is(err, domainuser.ErrNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, fmt.Errorf("buscar usuário para autenticação: %w", err)
	}
	if !user.Active {
		return nil, ErrAccountDisabled
	}
	if err := s.Hasher.Compare(user.Password, password); err != nil {
		return nil, ErrInvalidCredentials
	}
	return user, nil
}

func (s *UserService) BootstrapInitialAdmin(ctx context.Context, password string) (bool, error) {
	if s == nil || s.Users == nil || s.Hasher == nil {
		return false, errors.New("serviço de bootstrap não configurado")
	}
	count, err := s.Users.Count(ctx)
	if err != nil {
		return false, fmt.Errorf("verificar usuários para bootstrap: %w", err)
	}
	if count > 0 {
		return false, nil
	}
	if strings.TrimSpace(password) == "" {
		return false, errors.New("BOOTSTRAP_ADMIN_PASSWORD é obrigatório quando o banco não possui usuários")
	}
	if err := domainuser.ValidateNewUser("Administrador KeyStock", BootstrapAdminEmail, password); err != nil {
		return false, fmt.Errorf("senha inicial do administrador inválida: %w", err)
	}
	passwordHash, err := s.Hasher.Hash(password)
	if err != nil {
		return false, fmt.Errorf("gerar hash do administrador inicial: %w", err)
	}
	now := time.Now()
	initialAdmin := &domainuser.User{
		ID:           xid.New().String(),
		Name:         "Administrador KeyStock",
		Email:        BootstrapAdminEmail,
		Password:     passwordHash,
		Role:         domainuser.RoleAdmin,
		Active:       true,
		ReportAccess: true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	created, err := s.Users.CreateInitialAdminIfNoUsers(ctx, initialAdmin)
	if err != nil {
		return false, fmt.Errorf("criar administrador inicial: %w", err)
	}
	return created, nil
}

func (s *UserService) List(ctx context.Context) ([]domainuser.User, error) {
	return s.Users.List(ctx)
}

func (s *UserService) UpdateAccess(ctx context.Context, id string, active bool, reportAccess bool) (*domainuser.User, error) {
	user, err := s.Users.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	user.Active = active
	user.ReportAccess = reportAccess
	user.UpdatedAt = time.Now()
	if err := s.Users.Update(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) RevokeInvitation(ctx context.Context, id string) error {
	if s == nil || s.Invitations == nil {
		return errors.New("serviço de convites não configurado")
	}
	if strings.TrimSpace(id) == "" {
		return errors.New("convite não informado")
	}
	return s.Invitations.Revoke(ctx, id)
}

func randomToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(bytes), nil
}

func hashInvitationToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
