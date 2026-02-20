package updateproduct

import (
	"context"
	"time"
)

type Port interface {
	Execute(ctx context.Context, request *Request) error
}

type Request struct {
	ID          string
	Name        *string
	Description *string
	SalePrice   *float64
	Price       *float64
	UpdatedAt   time.Time
}
