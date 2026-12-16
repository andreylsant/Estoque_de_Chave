package service

import (
	"context"
	"errors"
	"net/url"
	"testing"
	"time"

	"github.com/andreylsant/estoque_de_chave/backend/application/ports"
	domaininvitation "github.com/andreylsant/estoque_de_chave/backend/domain/invitation"
	domainuser "github.com/andreylsant/estoque_de_chave/backend/domain/user"
)

type userRepoFake struct {
	users          map[string]*domainuser.User
	lookupErr      error
	countErr       error
	bootstrapCalls int
}

func (f *userRepoFake) Create(_ context.Context, user *domainuser.User) error {
	f.users[user.Email] = user
	return nil
}
func (f *userRepoFake) CreateInitialAdminIfNoUsers(_ context.Context, user *domainuser.User) (bool, error) {
	f.bootstrapCalls++
	if len(f.users) != 0 {
		return false, nil
	}
	f.users[user.Email] = user
	return true, nil
}
func (f *userRepoFake) GetByID(_ context.Context, id string) (*domainuser.User, error) {
	for _, user := range f.users {
		if user.ID == id {
			return user, nil
		}
	}
	return nil, domainuser.ErrNotFound
}
func (f *userRepoFake) GetByEmail(_ context.Context, email string) (*domainuser.User, error) {
	if f.lookupErr != nil {
		return nil, f.lookupErr
	}
	user, ok := f.users[email]
	if !ok {
		return nil, domainuser.ErrNotFound
	}
	return user, nil
}
func (f *userRepoFake) List(context.Context) ([]domainuser.User, error) {
	result := make([]domainuser.User, 0, len(f.users))
	for _, user := range f.users {
		result = append(result, *user)
	}
	return result, nil
}
func (f *userRepoFake) Update(_ context.Context, user *domainuser.User) error {
	f.users[user.Email] = user
	return nil
}
func (f *userRepoFake) Count(context.Context) (int64, error) {
	if f.countErr != nil {
		return 0, f.countErr
	}
	return int64(len(f.users)), nil
}

type authHasherFake struct {
	hashCalls int
}

func (h *authHasherFake) Hash(password string) (string, error) {
	h.hashCalls++
	return "hashed:" + password, nil
}
func (*authHasherFake) Compare(hash, password string) error {
	if hash != "hashed:"+password {
		return errors.New("senha incorreta")
	}
	return nil
}

var _ ports.UserRepository = (*userRepoFake)(nil)
var _ ports.PasswordHasher = (*authHasherFake)(nil)
var _ ports.InvitationRepository = (*invitationRepoFake)(nil)

type invitationRepoFake struct {
	invitation *domaininvitation.Invitation
	getErr     error
	used       bool
}

func (*invitationRepoFake) Create(context.Context, *domaininvitation.Invitation) error { return nil }
func (f *invitationRepoFake) GetActiveByHash(context.Context, string) (*domaininvitation.Invitation, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	return f.invitation, nil
}
func (*invitationRepoFake) Revoke(context.Context, string) error { return nil }
func (f *invitationRepoFake) MarkUsed(context.Context, string) error {
	f.used = true
	return nil
}

func TestAuthenticateDistinguishesCredentialsFromDatabaseFailures(t *testing.T) {
	user := &domainuser.User{
		ID: "user-1", Email: "andreysantos@chipcode.com", Password: "hashed:senha-certa", Active: true,
	}
	repo := &userRepoFake{users: map[string]*domainuser.User{user.Email: user}}
	service := UserService{Users: repo, Hasher: &authHasherFake{}}

	if _, err := service.Authenticate(context.Background(), user.Email, "senha-errada"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("senha incorreta deve ser erro de credencial: %v", err)
	}
	repo.lookupErr = errors.New("banco indisponível")
	if _, err := service.Authenticate(context.Background(), user.Email, "senha-certa"); err == nil || errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("falha do banco não deve ser erro de credencial: %v", err)
	}
}

func TestBootstrapInitialAdminIsCreatedOnlyOnce(t *testing.T) {
	repo := &userRepoFake{users: make(map[string]*domainuser.User)}
	hasher := &authHasherFake{}
	service := UserService{Users: repo, Hasher: hasher}

	created, err := service.BootstrapInitialAdmin(context.Background(), "senha-inicial-forte")
	if err != nil || !created {
		t.Fatalf("primeiro bootstrap: criado=%v erro=%v", created, err)
	}
	created, err = service.BootstrapInitialAdmin(context.Background(), "")
	if err != nil || created {
		t.Fatalf("bootstrap repetido: criado=%v erro=%v", created, err)
	}
	admin := repo.users[BootstrapAdminEmail]
	if admin == nil || admin.Role != domainuser.RoleAdmin || admin.Password != "hashed:senha-inicial-forte" {
		t.Fatalf("administrador inicial não foi salvo corretamente: %+v", admin)
	}
	if hasher.hashCalls != 1 || repo.bootstrapCalls != 1 {
		t.Fatalf("hashes=%d tentativas de criação=%d", hasher.hashCalls, repo.bootstrapCalls)
	}
}

func TestBootstrapInitialAdminRequiresPasswordOnlyForEmptyDatabase(t *testing.T) {
	service := UserService{
		Users:  &userRepoFake{users: make(map[string]*domainuser.User)},
		Hasher: &authHasherFake{},
	}
	if _, err := service.BootstrapInitialAdmin(context.Background(), ""); err == nil {
		t.Fatal("bootstrap sem senha deveria falhar")
	}
}

func TestAcceptInvitationCreatesUserWithHashedPassword(t *testing.T) {
	now := time.Now()
	invitations := &invitationRepoFake{
		invitation: &domaininvitation.Invitation{
			ID: "invite-1", Email: "novo@chipcode.com", Role: domainuser.RoleFuncionario,
			ExpiresAt: now.Add(time.Hour),
		},
	}
	users := &userRepoFake{users: make(map[string]*domainuser.User)}
	service := UserService{Users: users, Invitations: invitations, Hasher: &authHasherFake{}}
	created, err := service.AcceptInvitation(context.Background(), "one-time-token", AcceptInviteInput{
		Nome: "Novo usuário", Senha: "senha-forte",
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.Password != "hashed:senha-forte" || created.Role != domainuser.RoleFuncionario {
		t.Fatalf("usuário criado incorretamente: %+v", created)
	}
	if !invitations.used {
		t.Fatal("convite não foi marcado como usado")
	}
}

type passwordResetRepoFake struct {
	reset        *domainuser.PasswordReset
	tokenHash    string
	passwordHash string
	consumed     bool
}

func (f *passwordResetRepoFake) Create(_ context.Context, reset *domainuser.PasswordReset) error {
	f.reset = reset
	f.tokenHash = reset.TokenHash
	return nil
}
func (f *passwordResetRepoFake) Consume(_ context.Context, hash, passwordHash string, _ time.Time) error {
	if f.consumed || hash != f.tokenHash {
		return domainuser.ErrInvalidPasswordResetToken
	}
	f.consumed = true
	f.passwordHash = passwordHash
	return nil
}
func (*passwordResetRepoFake) MarkUsed(context.Context, string, time.Time) error { return nil }

type resetSenderFake struct {
	recipient string
	link      string
}

func (f *resetSenderFake) SendPasswordReset(_ context.Context, recipient, link string) error {
	f.recipient, f.link = recipient, link
	return nil
}

func TestPasswordResetRequestDoesNotRevealUnknownEmail(t *testing.T) {
	users := &userRepoFake{users: make(map[string]*domainuser.User)}
	resets := &passwordResetRepoFake{}
	service := PasswordResetService{
		Users: users, Resets: resets, Hasher: &authHasherFake{}, Sender: &resetSenderFake{},
		FrontendURL: "https://keystock.example",
	}
	if err := service.Request(context.Background(), "nao-existe@chipcode.com"); err != nil {
		t.Fatalf("a resposta para email inexistente deve ser genérica: %v", err)
	}
	if resets.reset != nil {
		t.Fatal("não deveria persistir token para usuário inexistente")
	}
}

func TestPasswordResetStoresOnlyHashAndConsumesToken(t *testing.T) {
	user := &domainuser.User{ID: "user-1", Email: "andreysantos@chipcode.com", Active: true}
	users := &userRepoFake{users: map[string]*domainuser.User{user.Email: user}}
	resets := &passwordResetRepoFake{}
	sender := &resetSenderFake{}
	hasher := &authHasherFake{}
	service := PasswordResetService{
		Users: users, Resets: resets, Hasher: hasher, Sender: sender,
		FrontendURL: "https://keystock.example",
	}
	if err := service.Request(context.Background(), user.Email); err != nil {
		t.Fatal(err)
	}
	if resets.reset == nil || resets.reset.TokenHash == "" || sender.link == "" {
		t.Fatal("token de recuperação não foi criado e enviado")
	}
	parsedLink, err := url.Parse(sender.link)
	if err != nil {
		t.Fatal(err)
	}
	rawToken := parsedLink.Query().Get("token")
	if rawToken == "" || resets.reset.TokenHash != hashInvitationToken(rawToken) {
		t.Fatal("o token armazenado não corresponde ao hash do link")
	}
	if err := service.Reset(context.Background(), rawToken, "nova-senha-forte"); err != nil {
		t.Fatal(err)
	}
	if resets.passwordHash != "hashed:nova-senha-forte" || !resets.consumed {
		t.Fatal("token não foi consumido com senha em hash")
	}
}
