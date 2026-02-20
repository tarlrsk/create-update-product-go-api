package patchproduct

import (
	"context"
	"errors"
	"time"

	"github.com/primo/create-update-product-api/internal/domain"
	"github.com/primo/create-update-product-api/internal/middleware"
	findproductbyid "github.com/primo/create-update-product-api/internal/port/find-product-by-id"
	updateproduct "github.com/primo/create-update-product-api/internal/port/update-product"
)

type service struct {
	find   findproductbyid.Port
	update updateproduct.Port
}

func New(find findproductbyid.Port, update updateproduct.Port) Service {
	return &service{find: find, update: update}
}

func (s *service) Execute(ctx context.Context, id string, request *Request) error {
	if err := request.Validate(); err != nil {
		return middleware.NewBadRequest("INVALID_REQUEST")
	}

	_, err := s.find.Execute(ctx, &findproductbyid.Request{ID: id})
	if err != nil {
		if errors.Is(err, domain.ErrProductNotFound) {
			return middleware.NewNotFound("PRODUCT_NOT_FOUND")
		}
		return middleware.NewInternalError(err)
	}

	if err := s.update.Execute(ctx, &updateproduct.Request{
		ID:          id,
		Name:        request.Name,
		Description: request.Description,
		SalePrice:   request.SalePrice,
		Price:       request.Price,
		UpdatedAt:   time.Now(),
	}); err != nil {
		return middleware.NewInternalError(err)
	}

	return nil
}
