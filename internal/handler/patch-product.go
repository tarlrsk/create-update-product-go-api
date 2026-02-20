package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/primo/create-update-product-api/internal/middleware"
	patchproduct "github.com/primo/create-update-product-api/internal/service/patch-product"
)

type PatchProductHandler struct {
	service patchproduct.Service
}

func NewPatchProductHandler(service patchproduct.Service) *PatchProductHandler {
	return &PatchProductHandler{service: service}
}

func (h *PatchProductHandler) Handle(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		_ = c.Error(middleware.NewBadRequest("INVALID_REQUEST"))
		return
	}

	var request patchproduct.Request
	if err := c.ShouldBindJSON(&request); err != nil {
		_ = c.Error(middleware.NewBadRequest("INVALID_REQUEST"))
		return
	}

	err := h.service.Execute(c.Request.Context(), id, &request)
	if err != nil {
		_ = c.Error(err)
		return
	}

	middleware.SetSuccess(c, http.StatusOK, nil)
}
