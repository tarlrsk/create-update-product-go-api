package findproductbyid

import (
	"context"

	"github.com/primo/create-update-product-api/internal/domain"
)

type Port interface {
	Execute(ctx context.Context, request *Request) (*domain.Product, error)
}

type Request struct {
	ID string
}
