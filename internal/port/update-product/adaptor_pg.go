package updateproduct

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

func (a *adaptorPG) Execute(ctx context.Context, request *Request) error {
	updates := map[string]interface{}{}

	if request.Name != nil {
		updates["name"] = *request.Name
	}
	if request.Description != nil {
		updates["description"] = *request.Description
	}
	if request.SalePrice != nil {
		updates["sale_price"] = *request.SalePrice
	}
	if request.Price != nil {
		updates["price"] = *request.Price
	}

	updates["updated_at"] = request.UpdatedAt

	result := a.db.WithContext(ctx).Model(&domain.Product{}).Where("id = ?", request.ID).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrProductNotFound
	}
	return nil
}
