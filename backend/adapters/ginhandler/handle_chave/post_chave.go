package handlechave

import (
	"github.com/andreylsant/estoque_de_chave/backend/application/usecase/service"
	"github.com/gin-gonic/gin"
	"net/http"
)

type Handle struct{ Service service.Service }

func (h *Handle) PostChave(c *gin.Context) {
	var input service.ProdutoInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "Dados do produto inválidos"})
		return
	}
	if err := h.Service.Create(c.Request.Context(), input); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"erro": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"mensagem": "Produto cadastrado com sucesso"})
}

func (h *Handle) UpdateChave(c *gin.Context) {
	var input service.ProdutoInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "Dados do produto inválidos"})
		return
	}
	if err := h.Service.Update(c.Request.Context(), c.Param("id"), input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}
	produto, err := h.Service.ServiceGetId(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Não foi possível carregar o produto"})
		return
	}
	c.JSON(http.StatusOK, produto)
}

func (h *Handle) DeleteChave(c *gin.Context) {
	if err := h.Service.ServiceDeleteID(c.Request.Context(), c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "Produto não encontrado"})
		return
	}
	c.Status(http.StatusNoContent)
}
