package di

import (
	"fmt"
	"log"

	"github.com/primo/create-update-product-api/internal/config"
	"github.com/primo/create-update-product-api/internal/handler"
	findproductbyid "github.com/primo/create-update-product-api/internal/port/find-product-by-id"
	saveproduct "github.com/primo/create-update-product-api/internal/port/save-product"
	updateproduct "github.com/primo/create-update-product-api/internal/port/update-product"
	createproduct "github.com/primo/create-update-product-api/internal/service/create-product"
	patchproduct "github.com/primo/create-update-product-api/internal/service/patch-product"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Container holds all application dependencies wired together.
type Container struct {
	Config               *config.Config
	DB                   *gorm.DB
	CreateProductHandler *handler.CreateProductHandler
	PatchProductHandler  *handler.PatchProductHandler
}

// NewContainer initializes all dependencies and returns a ready-to-use Container.
func NewContainer(cfg *config.Config) (*Container, error) {
	// Database connection via GORM
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Println("Connected to database")

	// Port layer
	savePort := saveproduct.NewAdaptorPG(db)
	findPort := findproductbyid.NewAdaptorPG(db)
	updatePort := updateproduct.NewAdaptorPG(db)

	// Service layer
	createSvc := createproduct.New(savePort)
	patchSvc := patchproduct.New(findPort, updatePort)

	// Handler layer
	createHandler := handler.NewCreateProductHandler(createSvc)
	patchHandler := handler.NewPatchProductHandler(patchSvc)

	return &Container{
		Config:               cfg,
		DB:                   db,
		CreateProductHandler: createHandler,
		PatchProductHandler:  patchHandler,
	}, nil
}

// Close releases resources held by the container.
func (c *Container) Close() {
	if c.DB != nil {
		sqlDB, err := c.DB.DB()
		if err == nil {
			sqlDB.Close()
		}
	}
}
