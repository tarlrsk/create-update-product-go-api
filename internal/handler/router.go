package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/primo/create-update-product-api/internal/middleware"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// NewRouter creates the Gin router with all routes and middleware configured.
func NewRouter(createHandler *CreateProductHandler, patchHandler *PatchProductHandler) *gin.Engine {
	r := gin.Default()
	r.Use(middleware.ResponseMiddleware())

	// Swagger API documentation
	r.GET("/api-docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Product routes
	r.POST("/product", createHandler.Handle)
	r.PATCH("/product/:id", patchHandler.Handle)

	return r
}
