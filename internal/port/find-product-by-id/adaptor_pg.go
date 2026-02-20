package findproductbyid

import (
	"context"
	"errors"

	"github.com/primo/create-update-product-api/internal/domain"
	"gorm.io/gorm"
)

type adaptorPG struct {
	db *gorm.DB
}

func NewAdaptorPG(db *gorm.DB) Port {
	return &adaptorPG{db: db}
}

func (a *adaptorPG) Execute(ctx context.Context, request *Request) (*domain.Product, error) {
	var p domain.Product
	err := a.db.WithContext(ctx).Where("id = ?", request.ID).First(&p).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrProductNotFound
		}
		return nil, err
	}
	return &p, nil
}
