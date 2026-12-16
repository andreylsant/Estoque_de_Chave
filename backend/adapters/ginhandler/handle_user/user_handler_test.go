package handleuser

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/andreylsant/estoque_de_chave/backend/application/usecase/service"
	domainuser "github.com/andreylsant/estoque_de_chave/backend/domain/user"
	"github.com/gin-gonic/gin"
)

type loginUserRepoFake struct {
	user *domainuser.User
	err  error
}

func (*loginUserRepoFake) Create(context.Context, *domainuser.User) error { return nil }
func (*loginUserRepoFake) CreateInitialAdminIfNoUsers(context.Context, *domainuser.User) (bool, error) {
	return false, nil
}
func (*loginUserRepoFake) GetByID(context.Context, string) (*domainuser.User, error) {
	return nil, domainuser.ErrNotFound
}
func (r *loginUserRepoFake) GetByEmail(context.Context, string) (*domainuser.User, error) {
	return r.user, r.err
}
func (*loginUserRepoFake) List(context.Context) ([]domainuser.User, error) { return nil, nil }
func (*loginUserRepoFake) Update(context.Context, *domainuser.User) error  { return nil }
func (*loginUserRepoFake) Count(context.Context) (int64, error)            { return 0, nil }

type loginHasherFake struct{}

func (loginHasherFake) Hash(string) (string, error) { return "hash", nil }
func (loginHasherFake) Compare(string, string) error {
	return errors.New("senha incorreta")
}

func TestLoginDoesNotMapDatabaseErrorsToUnauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name       string
		repoError  error
		wantStatus int
	}{
		{name: "falha no banco", repoError: errors.New("banco indisponível"), wantStatus: http.StatusInternalServerError},
		{name: "usuário inexistente", repoError: domainuser.ErrNotFound, wantStatus: http.StatusUnauthorized},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := &loginUserRepoFake{err: test.repoError}
			handler := Handle{Service: service.UserService{Users: repo, Hasher: loginHasherFake{}}}
			router := gin.New()
			router.POST("/login", handler.Login)
			request := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(
				`{"email":"andreysantos@chipcode.com","senha":"senha-errada"}`,
			))
			request.Header.Set("Content-Type", "application/json")
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)
			if recorder.Code != test.wantStatus {
				t.Fatalf("status=%d, esperado=%d, corpo=%s", recorder.Code, test.wantStatus, recorder.Body.String())
			}
		})
	}
}

func TestLoginReturnsUnauthorizedForWrongPassword(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &loginUserRepoFake{
		user: &domainuser.User{
			ID: "user-1", Email: "andreysantos@chipcode.com", Password: "bcrypt-hash", Active: true,
		},
	}
	handler := Handle{Service: service.UserService{Users: repo, Hasher: loginHasherFake{}}}
	router := gin.New()
	router.POST("/login", handler.Login)
	request := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(
		`{"email":"andreysantos@chipcode.com","senha":"senha-errada"}`,
	))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d, esperado=%d", recorder.Code, http.StatusUnauthorized)
	}
}
