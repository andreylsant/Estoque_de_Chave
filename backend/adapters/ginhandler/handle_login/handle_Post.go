package handlelogin

import (
	"github.com/andreylsant/estoque_de_chave/backend/application/usecase/service"
	"github.com/gin-gonic/gin"
	"net/http"
)

type HandleLogin struct{ LoginService service.LoginService }

func (h *HandleLogin) Post_Login(c *gin.Context) {
	var input service.LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "Dados de cadastro inválidos"})
		return
	}
	email, err := h.LoginService.CreateLogin(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"email": email, "mensagem": "Conta criada com sucesso"})
}

func (h *HandleLogin) LoginDeUsuario(c *gin.Context) {
	var input service.LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "Dados de login inválidos"})
		return
	}
	token, err := h.LoginService.ValidarLogin(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"erro": "Email ou senha inválidos"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token, "mensagem": "Login recebido"})
}
