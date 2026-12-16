package handleuser

import (
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"github.com/andreylsant/estoque_de_chave/backend/application/usecase/service"
	domainuser "github.com/andreylsant/estoque_de_chave/backend/domain/user"
	"github.com/gin-gonic/gin"
)

type Handle struct {
	Service              service.UserService
	PasswordResetService service.PasswordResetService
}

type loginInput struct {
	Email string `json:"email"`
	Senha string `json:"senha"`
}

type updateAccessInput struct {
	Ativo            bool `json:"ativo"`
	AcessoRelatorios bool `json:"acessoRelatorios"`
}

func (h *Handle) Login(c *gin.Context) {
	var input loginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "Dados de login inválidos"})
		return
	}
	user, err := h.Service.Authenticate(c.Request.Context(), input.Email, input.Senha)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidCredentials):
			c.JSON(http.StatusUnauthorized, gin.H{"erro": "Email ou senha inválidos"})
		case errors.Is(err, service.ErrAccountDisabled):
			c.JSON(http.StatusForbidden, gin.H{"erro": "Usuário desativado"})
		default:
			slog.Error("falha ao autenticar usuário", "error", err)
			c.JSON(http.StatusInternalServerError, gin.H{"erro": "Não foi possível autenticar"})
		}
		return
	}
	token, err := h.Service.Token.Generate(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Não foi possível gerar o token"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token, "usuario": user})
}

func (h *Handle) RequestPasswordReset(c *gin.Context) {
	var input struct {
		Email string `json:"email"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "Dados de recuperação inválidos"})
		return
	}
	if err := h.PasswordResetService.Request(c.Request.Context(), input.Email); err != nil {
		if errors.Is(err, service.ErrPasswordRecoveryUnavailable) {
			c.JSON(http.StatusServiceUnavailable, gin.H{"erro": "Recuperação de senha temporariamente indisponível"})
			return
		}
		slog.Error("falha ao solicitar recuperação de senha", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Não foi possível processar a solicitação"})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"mensagem": "Se o email estiver cadastrado, você receberá as instruções para recuperar sua senha."})
}

func (h *Handle) ResetPassword(c *gin.Context) {
	var input struct {
		Token string `json:"token"`
		Senha string `json:"senha"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "Dados para redefinição inválidos"})
		return
	}
	if err := h.PasswordResetService.Reset(c.Request.Context(), input.Token, input.Senha); err != nil {
		if errors.Is(err, domainuser.ErrInvalidPasswordResetToken) {
			c.JSON(http.StatusBadRequest, gin.H{"erro": "Token inválido ou expirado"})
			return
		}
		if errors.Is(err, service.ErrPasswordTooShort) || errors.Is(err, service.ErrPasswordTooLong) {
			c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
			return
		}
		if errors.Is(err, service.ErrPasswordRecoveryUnavailable) {
			c.JSON(http.StatusServiceUnavailable, gin.H{"erro": "Recuperação de senha temporariamente indisponível"})
			return
		}
		slog.Error("falha ao redefinir senha", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Não foi possível redefinir a senha"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"mensagem": "Senha redefinida com sucesso"})
}

func (h *Handle) CreateInvitation(c *gin.Context) {
	var input service.InviteInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "Dados do convite inválidos"})
		return
	}
	invite, rawToken, err := h.Service.CreateInvitation(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}
	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("FRONTEND_URL")), "/")
	if baseURL == "" {
		baseURL = "http://localhost:5173"
	}
	c.JSON(http.StatusCreated, gin.H{
		"convite": invite,
		"link":    baseURL + "/convite/" + rawToken,
	})
}

func (h *Handle) AcceptInvitation(c *gin.Context) {
	var input service.AcceptInviteInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "Dados de cadastro inválidos"})
		return
	}
	user, err := h.Service.AcceptInvitation(c.Request.Context(), c.Param("token"), input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"usuario": user, "mensagem": "Conta criada com sucesso"})
}

func (h *Handle) ListUsers(c *gin.Context) {
	users, err := h.Service.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Não foi possível listar usuários"})
		return
	}
	c.JSON(http.StatusOK, users)
}

func (h *Handle) CurrentUser(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"erro": "Usuário não informado"})
		return
	}
	id, ok := userID.(string)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"erro": "Usuário não informado"})
		return
	}
	user, err := h.Service.Users.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, domainuser.ErrNotFound) {
			c.JSON(http.StatusUnauthorized, gin.H{"erro": "Usuário inexistente"})
			return
		}
		slog.Error("falha ao buscar usuário autenticado", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Não foi possível buscar usuário"})
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *Handle) UpdateAccess(c *gin.Context) {
	var input updateAccessInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "Dados de acesso inválidos"})
		return
	}
	user, err := h.Service.UpdateAccess(c.Request.Context(), c.Param("id"), input.Ativo, input.AcessoRelatorios)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "Usuário não encontrado"})
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *Handle) RevokeInvitation(c *gin.Context) {
	if err := h.Service.RevokeInvitation(c.Request.Context(), c.Param("id")); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"mensagem": "Convite revogado"})
}

func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		value, exists := c.Get("userRole")
		if !exists || value != role {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"erro": "Permissão insuficiente"})
			return
		}
		c.Next()
	}
}

func RequireReportAccess() gin.HandlerFunc {
	return func(c *gin.Context) {
		value, exists := c.Get("reportAccess")
		role, roleExists := c.Get("userRole")
		if !exists || !roleExists {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"erro": "Permissão insuficiente"})
			return
		}
		if role == "administrador" {
			c.Next()
			return
		}
		allowed, ok := value.(bool)
		if !ok || !allowed {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"erro": "Permissão insuficiente"})
			return
		}
		c.Next()
	}
}
