package saveproduct

import (
	"context"

	"github.com/primo/create-update-product-api/internal/domain"
	"gorm.io/gorm"
)

type adaptorPG struct {
	db *gorm.DB
}

func NewAdaptorPG(db *gorm.DB) Port {
	return &adaptorPG{db: db}
}

func (a *adaptorPG) Execute(ctx context.Context, product *domain.Product) error {
	return a.db.WithContext(ctx).Create(product).Error

}
