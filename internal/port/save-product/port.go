package saveproduct

import (
	"context"

	"github.com/primo/create-update-product-api/internal/domain"
)

type Port interface {
	Execute(ctx context.Context, product *domain.Product) error
}
