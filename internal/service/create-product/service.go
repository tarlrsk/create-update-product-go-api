package createproduct

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/primo/create-update-product-api/internal/domain"
	"github.com/primo/create-update-product-api/internal/middleware"
	saveproduct "github.com/primo/create-update-product-api/internal/port/save-product"
)

type service struct {
	save saveproduct.Port
}

func New(save saveproduct.Port) Service {
	return &service{save: save}
}

func (s *service) Execute(ctx context.Context, request *Request) (*Response, error) {
	if request.Name == "" {
		return nil, middleware.NewBadRequest("INVALID_REQUEST")
	}
	if request.Price == nil {
		return nil, middleware.NewBadRequest("INVALID_REQUEST")
	}

	now := time.Now()
	product := &domain.Product{
		ID:          uuid.New().String(),
		Name:        request.Name,
		Description: request.Description,
		SalePrice:   request.SalePrice,
		Price:       *request.Price,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.save.Execute(ctx, product); err != nil {
		return nil, middleware.NewInternalError(err)
	}

	return &Response{
		Data1: product.ID,
		Data2: product.Name,
	}, nil
}
