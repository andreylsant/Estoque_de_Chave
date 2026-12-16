package handlechave

import (
	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"net/http"
)

type stockMovementInput struct {
	Quantidade int    `json:"quantidade" binding:"required,gt=0"`
	Tipo       string `json:"tipo" binding:"required,oneof=entrada saida"`
}

func (h *Handle) MovimentarEstoque(c *gin.Context) {
	var input stockMovementInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "Informe uma quantidade maior que zero e tipo entrada ou saida"})
		return
	}
	produto, err := h.Service.AdjustStock(c.Request.Context(), c.Param("id"), input.Quantidade, input.Tipo)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"erro": "Produto não encontrado"})
			return
		}
		if err.Error() == "estoque insuficiente" {
			c.JSON(http.StatusConflict, gin.H{"erro": err.Error()})
			return
		}
		c.JSON(http.StatusUnprocessableEntity, gin.H{"erro": "Não foi possível movimentar o estoque"})
		return
	}
	c.JSON(http.StatusOK, produto)
}
