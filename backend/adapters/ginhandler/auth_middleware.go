package ginhandler

import (
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"github.com/andreylsant/estoque_de_chave/backend/application/ports"
	domainuser "github.com/andreylsant/estoque_de_chave/backend/domain/user"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type tokenClaims struct {
	UserID string `json:"id"`
	jwt.RegisteredClaims
}

func AuthRequired(users ports.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"erro": "Token não informado"})
			return
		}
		secret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
		if len(secret) < 32 {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"erro": "JWT_SECRET não configurado corretamente"})
			return
		}
		claims := &tokenClaims{}
		token, err := jwt.ParseWithClaims(parts[1], claims, func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(secret), nil
		})
		if err != nil || !token.Valid || claims.UserID == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"erro": "Token inválido ou expirado"})
			return
		}
		if users == nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"erro": "Usuários não configurados"})
			return
		}
		user, err := users.GetByID(c.Request.Context(), claims.UserID)
		if err != nil {
			if errors.Is(err, domainuser.ErrNotFound) {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"erro": "Usuário inexistente"})
				return
			}
			slog.Error("falha ao validar usuário do token", "error", err)
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"erro": "Não foi possível validar usuário"})
			return
		}
		if !user.Active {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"erro": "Usuário desativado"})
			return
		}
		c.Set("userID", claims.UserID)
		c.Set("userRole", string(user.Role))
		c.Set("reportAccess", user.ReportAccess)
		c.Next()
	}
}
