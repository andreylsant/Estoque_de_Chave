package handlechave

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func (h *Handle) GetChave(c *gin.Context) {
	chaves, err := h.Service.Get(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro ao buscar produtos"})
		return
	}
	c.JSON(http.StatusOK, chaves)
}
