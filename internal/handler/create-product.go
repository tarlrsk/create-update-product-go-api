package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/primo/create-update-product-api/internal/middleware"
	createproduct "github.com/primo/create-update-product-api/internal/service/create-product"
)

type CreateProductHandler struct {
	service createproduct.Service
}

func NewCreateProductHandler(service createproduct.Service) *CreateProductHandler {
	return &CreateProductHandler{service: service}
}

func (h *CreateProductHandler) Handle(c *gin.Context) {
	var request createproduct.Request
	if err := c.ShouldBindJSON(&request); err != nil {
		_ = c.Error(middleware.NewBadRequest("INVALID_REQUEST"))
		return
	}

	response, err := h.service.Execute(c.Request.Context(), &request)
	if err != nil {
		_ = c.Error(err)
		return
	}

	middleware.SetSuccess(c, http.StatusCreated, response)
}
