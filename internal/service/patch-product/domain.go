package patchproduct

import (
	"context"

	"github.com/primo/create-update-product-api/internal/domain"
)

type Service interface {
	Execute(ctx context.Context, id string, request *Request) error
}

type Request = domain.PatchProductInput
