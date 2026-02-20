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
	result := a.db.WithContext(ctx).Model(&domain.Product{}).Where("id = ?", request.ID).Updates(request)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrProductNotFound
	}
	return nil
}
