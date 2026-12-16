package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"strings"
	"time"

	"github.com/andreylsant/estoque_de_chave/backend/application/ports"
	domainuser "github.com/andreylsant/estoque_de_chave/backend/domain/user"
	"github.com/rs/xid"
)

var ErrPasswordRecoveryUnavailable = errors.New("recuperação de senha indisponível")
var ErrPasswordTooShort = errors.New("a senha deve ter pelo menos 8 caracteres")
var ErrPasswordTooLong = errors.New("a senha deve ter no máximo 72 bytes")

type PasswordResetService struct {
	Users       ports.UserRepository
	Resets      ports.PasswordResetRepository
	Hasher      ports.PasswordHasher
	Sender      ports.PasswordResetSender
	FrontendURL string
}

func (s *PasswordResetService) Request(ctx context.Context, email string) error {
	if s == nil || s.Users == nil || s.Resets == nil || s.Hasher == nil || s.Sender == nil {
		return ErrPasswordRecoveryUnavailable
	}
	resetURL, err := url.Parse(strings.TrimRight(s.FrontendURL, "/") + "/redefinir-senha")
	if err != nil || resetURL.Scheme == "" || resetURL.Host == "" {
		return ErrPasswordRecoveryUnavailable
	}
	email = strings.TrimSpace(email)
	if _, err := mail.ParseAddress(email); err != nil {
		return nil
	}

	user, err := s.Users.GetByEmail(ctx, email)
	if errors.Is(err, domainuser.ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("buscar usuário para recuperação: %w", err)
	}
	if !user.Active {
		return nil
	}

	rawToken, err := randomToken()
	if err != nil {
		return fmt.Errorf("gerar token de recuperação: %w", err)
	}
	now := time.Now()
	reset := &domainuser.PasswordReset{
		ID:        xid.New().String(),
		UserID:    user.ID,
		TokenHash: hashInvitationToken(rawToken),
		ExpiresAt: now.Add(time.Hour),
		CreatedAt: now,
	}
	if err := s.Resets.Create(ctx, reset); err != nil {
		return fmt.Errorf("salvar token de recuperação: %w", err)
	}

	query := resetURL.Query()
	query.Set("token", rawToken)
	resetURL.RawQuery = query.Encode()
	if err := s.Sender.SendPasswordReset(ctx, user.Email, resetURL.String()); err != nil {
		if invalidateErr := s.Resets.MarkUsed(ctx, reset.ID, time.Now()); invalidateErr != nil {
			return fmt.Errorf("enviar recuperação: %v; invalidar token: %w", err, invalidateErr)
		}
		return fmt.Errorf("enviar recuperação de senha: %w", err)
	}
	return nil
}

func (s *PasswordResetService) Reset(ctx context.Context, rawToken, password string) error {
	if s == nil || s.Resets == nil || s.Hasher == nil {
		return ErrPasswordRecoveryUnavailable
	}
	if strings.TrimSpace(rawToken) == "" {
		return domainuser.ErrInvalidPasswordResetToken
	}
	if len(strings.TrimSpace(password)) < 8 {
		return ErrPasswordTooShort
	}
	if len(password) > 72 {
		return ErrPasswordTooLong
	}
	passwordHash, err := s.Hasher.Hash(password)
	if err != nil {
		return fmt.Errorf("gerar hash da nova senha: %w", err)
	}
	if err := s.Resets.Consume(ctx, hashInvitationToken(strings.TrimSpace(rawToken)), passwordHash, time.Now()); err != nil {
		return err
	}
	return nil
}
