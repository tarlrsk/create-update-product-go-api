package updateproduct

import (
	"context"
	"time"
)

type Port interface {
	Execute(ctx context.Context, request *Request) error
}

type Request struct {
	ID          string    `gorm:"-"`
	Name        *string   `gorm:"column:name"`
	Description *string   `gorm:"column:description"`
	SalePrice   *float64  `gorm:"column:sale_price"`
	Price       *float64  `gorm:"column:price"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
}
