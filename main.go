package main

import (
	"log"

	_ "github.com/primo/create-update-product-api/docs"
	"github.com/primo/create-update-product-api/internal/config"
	"github.com/primo/create-update-product-api/internal/di"
	"github.com/primo/create-update-product-api/internal/handler"
)

func main() {
	cfg := config.Load()

	container, err := di.NewContainer(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize dependencies: %v", err)
	}
	defer container.Close()

	router := handler.NewRouter(container.CreateProductHandler, container.PatchProductHandler)

	log.Printf("Server starting on port %s", cfg.ServerPort)
	log.Printf("Swagger docs available at http://localhost:%s/api-docs/index.html", cfg.ServerPort)

	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
