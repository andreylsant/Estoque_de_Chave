package ports

import (
	"context"
	estoquechave "github.com/andreylsant/estoque_de_chave/backend/domain/estoque_chave"
	"github.com/andreylsant/estoque_de_chave/backend/domain/invitation"
	loginuser "github.com/andreylsant/estoque_de_chave/backend/domain/login_user"
	"github.com/andreylsant/estoque_de_chave/backend/domain/user"
	"time"
)

type ChaveRepository interface {
	Save(context.Context, *estoquechave.Chave) error
	Update(context.Context, *estoquechave.Chave) error
	Get(context.Context) ([]estoquechave.Chave, error)
	GetKeyID(context.Context, string) (*estoquechave.Chave, error)
	DeleteID(context.Context, string) error
	AdjustStock(context.Context, string, int, string) (*estoquechave.Chave, error)
}
type LoginRepository interface {
	SaveLogin(context.Context, *loginuser.Login) error
	VerificaEmail(context.Context, string) (*loginuser.Login, error)
}
type PasswordHasher interface {
	Hash(string) (string, error)
	Compare(hash, plain string) error
}
type TokenGenerator interface {
	Generate(userID string) (string, error)
}

type UserRepository interface {
	Create(context.Context, *user.User) error
	CreateInitialAdminIfNoUsers(context.Context, *user.User) (bool, error)
	GetByID(context.Context, string) (*user.User, error)
	GetByEmail(context.Context, string) (*user.User, error)
	List(context.Context) ([]user.User, error)
	Update(context.Context, *user.User) error
	Count(context.Context) (int64, error)
}

type InvitationRepository interface {
	Create(context.Context, *invitation.Invitation) error
	GetActiveByHash(context.Context, string) (*invitation.Invitation, error)
	Revoke(context.Context, string) error
	MarkUsed(context.Context, string) error
}

type PasswordResetRepository interface {
	Create(context.Context, *user.PasswordReset) error
	Consume(context.Context, string, string, time.Time) error
	MarkUsed(context.Context, string, time.Time) error
}

type PasswordResetSender interface {
	SendPasswordReset(context.Context, string, string) error
}
