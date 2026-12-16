package ginhandler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	domainuser "github.com/andreylsant/estoque_de_chave/backend/domain/user"
	"github.com/andreylsant/estoque_de_chave/backend/token"
	"github.com/gin-gonic/gin"
)

type authUserRepositoryFake struct {
	user *domainuser.User
	err  error
}

func (*authUserRepositoryFake) Create(context.Context, *domainuser.User) error { return nil }
func (*authUserRepositoryFake) CreateInitialAdminIfNoUsers(context.Context, *domainuser.User) (bool, error) {
	return false, nil
}
func (r *authUserRepositoryFake) GetByID(context.Context, string) (*domainuser.User, error) {
	return r.user, r.err
}
func (*authUserRepositoryFake) GetByEmail(context.Context, string) (*domainuser.User, error) {
	return nil, domainuser.ErrNotFound
}
func (*authUserRepositoryFake) List(context.Context) ([]domainuser.User, error) { return nil, nil }
func (*authUserRepositoryFake) Update(context.Context, *domainuser.User) error  { return nil }
func (*authUserRepositoryFake) Count(context.Context) (int64, error)            { return 0, nil }

func TestAuthRequiredValidatesJWTAndSeparatesRepositoryErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const secret = "0123456789abcdef0123456789abcdef"
	t.Setenv("JWT_SECRET", secret)
	tokenService, err := token.NewServiceClaims(secret)
	if err != nil {
		t.Fatal(err)
	}
	validToken, err := tokenService.Generate("user-1")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		token      string
		repoError  error
		wantStatus int
	}{
		{name: "token válido", token: validToken, wantStatus: http.StatusOK},
		{name: "token inválido", token: "token-falso", wantStatus: http.StatusUnauthorized},
		{name: "falha no banco", token: validToken, repoError: errors.New("banco indisponível"), wantStatus: http.StatusInternalServerError},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := &authUserRepositoryFake{
				user: &domainuser.User{ID: "user-1", Role: domainuser.RoleAdmin, Active: true},
				err:  test.repoError,
			}
			router := gin.New()
			router.Use(AuthRequired(repo))
			router.GET("/protegido", func(c *gin.Context) {
				c.Status(http.StatusOK)
			})
			request := httptest.NewRequest(http.MethodGet, "/protegido", nil)
			request.Header.Set("Authorization", "Bearer "+test.token)
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)
			if recorder.Code != test.wantStatus {
				t.Fatalf("status=%d, esperado=%d", recorder.Code, test.wantStatus)
			}
		})
	}
}
