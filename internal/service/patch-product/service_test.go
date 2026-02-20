package patchproduct

import (
	"context"
	"errors"
	"testing"

	"github.com/primo/create-update-product-api/internal/domain"
	"github.com/primo/create-update-product-api/internal/middleware"
	findproductbyid "github.com/primo/create-update-product-api/internal/port/find-product-by-id"
	updateproduct "github.com/primo/create-update-product-api/internal/port/update-product"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// --- Mock Ports ---

type MockFindProductByIDPort struct {
	mock.Mock
}

func (m *MockFindProductByIDPort) Execute(ctx context.Context, request *findproductbyid.Request) (*domain.Product, error) {
	args := m.Called(ctx, request)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Product), args.Error(1)
}

type MockUpdateProductPort struct {
	mock.Mock
}

func (m *MockUpdateProductPort) Execute(ctx context.Context, request *updateproduct.Request) error {
	args := m.Called(ctx, request)
	return args.Error(0)
}

// --- Tests ---

func TestPatchProduct_Success(t *testing.T) {
	mockFind := new(MockFindProductByIDPort)
	mockUpdate := new(MockUpdateProductPort)
	svc := New(mockFind, mockUpdate)

	existingProduct := &domain.Product{
		ID:    "test-id",
		Name:  "Old Name",
		Price: 50.0,
	}

	newName := "New Name"
	request := &Request{
		Name: &newName,
	}

	mockFind.On("Execute", mock.Anything, mock.MatchedBy(func(req *findproductbyid.Request) bool {
		return req.ID == "test-id"
	})).Return(existingProduct, nil)
	mockUpdate.On("Execute", mock.Anything, mock.MatchedBy(func(req *updateproduct.Request) bool {
		return req.ID == "test-id" && req.Name != nil && *req.Name == "New Name"
	})).Return(nil)

	err := svc.Execute(context.Background(), "test-id", request)

	assert.NoError(t, err)
	mockFind.AssertExpectations(t)
	mockUpdate.AssertExpectations(t)
}

func TestPatchProduct_NotFound(t *testing.T) {
	mockFind := new(MockFindProductByIDPort)
	mockUpdate := new(MockUpdateProductPort)
	svc := New(mockFind, mockUpdate)

	newName := "New Name"
	request := &Request{
		Name: &newName,
	}

	mockFind.On("Execute", mock.Anything, mock.MatchedBy(func(req *findproductbyid.Request) bool {
		return req.ID == "nonexistent"
	})).Return(nil, domain.ErrProductNotFound)

	err := svc.Execute(context.Background(), "nonexistent", request)

	var appErr *middleware.AppError
	assert.True(t, errors.As(err, &appErr))
	assert.Equal(t, 404, appErr.Status)
	assert.Equal(t, "PRODUCT_NOT_FOUND", appErr.ErrorCode)
	mockFind.AssertExpectations(t)
}

func TestPatchProduct_FindInternalError(t *testing.T) {
	mockFind := new(MockFindProductByIDPort)
	mockUpdate := new(MockUpdateProductPort)
	svc := New(mockFind, mockUpdate)

	newName := "New Name"
	request := &Request{
		Name: &newName,
	}

	mockFind.On("Execute", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	err := svc.Execute(context.Background(), "test-id", request)

	var appErr *middleware.AppError
	assert.True(t, errors.As(err, &appErr))
	assert.Equal(t, 500, appErr.Status)
	assert.Equal(t, "INTERNAL_ERROR", appErr.ErrorCode)
	mockFind.AssertExpectations(t)
}

func TestPatchProduct_NoFields(t *testing.T) {
	mockFind := new(MockFindProductByIDPort)
	mockUpdate := new(MockUpdateProductPort)
	svc := New(mockFind, mockUpdate)

	request := &Request{}

	err := svc.Execute(context.Background(), "test-id", request)

	var appErr *middleware.AppError
	assert.True(t, errors.As(err, &appErr))
	assert.Equal(t, 400, appErr.Status)
	assert.Equal(t, "INVALID_REQUEST", appErr.ErrorCode)
}

func TestPatchProduct_EmptyNameValidation(t *testing.T) {
	mockFind := new(MockFindProductByIDPort)
	mockUpdate := new(MockUpdateProductPort)
	svc := New(mockFind, mockUpdate)

	emptyName := ""
	request := &Request{
		Name: &emptyName,
	}

	err := svc.Execute(context.Background(), "test-id", request)

	var appErr *middleware.AppError
	assert.True(t, errors.As(err, &appErr))
	assert.Equal(t, 400, appErr.Status)
}

func TestPatchProduct_MultipleFields(t *testing.T) {
	mockFind := new(MockFindProductByIDPort)
	mockUpdate := new(MockUpdateProductPort)
	svc := New(mockFind, mockUpdate)

	existingProduct := &domain.Product{
		ID:    "test-id",
		Name:  "Old Name",
		Price: 50.0,
	}

	newName := "New Name"
	newPrice := 75.0
	request := &Request{
		Name:  &newName,
		Price: &newPrice,
	}

	mockFind.On("Execute", mock.Anything, mock.MatchedBy(func(req *findproductbyid.Request) bool {
		return req.ID == "test-id"
	})).Return(existingProduct, nil)
	mockUpdate.On("Execute", mock.Anything, mock.MatchedBy(func(req *updateproduct.Request) bool {
		return req.ID == "test-id" && req.Name != nil && *req.Name == "New Name" && req.Price != nil && *req.Price == 75.0
	})).Return(nil)

	err := svc.Execute(context.Background(), "test-id", request)

	assert.NoError(t, err)
	mockFind.AssertExpectations(t)
	mockUpdate.AssertExpectations(t)
}

func TestPatchProduct_SalePriceUpdate(t *testing.T) {
	mockFind := new(MockFindProductByIDPort)
	mockUpdate := new(MockUpdateProductPort)
	svc := New(mockFind, mockUpdate)

	existingProduct := &domain.Product{
		ID:    "test-id",
		Name:  "Product",
		Price: 50.0,
	}

	salePrice := 39.99
	request := &Request{
		SalePrice: &salePrice,
	}

	mockFind.On("Execute", mock.Anything, mock.MatchedBy(func(req *findproductbyid.Request) bool {
		return req.ID == "test-id"
	})).Return(existingProduct, nil)
	mockUpdate.On("Execute", mock.Anything, mock.MatchedBy(func(req *updateproduct.Request) bool {
		return req.ID == "test-id" && req.SalePrice != nil && *req.SalePrice == 39.99
	})).Return(nil)

	err := svc.Execute(context.Background(), "test-id", request)

	assert.NoError(t, err)
	mockFind.AssertExpectations(t)
	mockUpdate.AssertExpectations(t)
}

func TestPatchProduct_DescriptionUpdate(t *testing.T) {
	mockFind := new(MockFindProductByIDPort)
	mockUpdate := new(MockUpdateProductPort)
	svc := New(mockFind, mockUpdate)

	existingProduct := &domain.Product{
		ID:    "test-id",
		Name:  "Product",
		Price: 50.0,
	}

	desc := "New description"
	request := &Request{
		Description: &desc,
	}

	mockFind.On("Execute", mock.Anything, mock.Anything).Return(existingProduct, nil)
	mockUpdate.On("Execute", mock.Anything, mock.MatchedBy(func(req *updateproduct.Request) bool {
		return req.ID == "test-id" && req.Description != nil && *req.Description == "New description"
	})).Return(nil)

	err := svc.Execute(context.Background(), "test-id", request)

	assert.NoError(t, err)
	mockFind.AssertExpectations(t)
	mockUpdate.AssertExpectations(t)
}

func TestPatchProduct_UpdateError(t *testing.T) {
	mockFind := new(MockFindProductByIDPort)
	mockUpdate := new(MockUpdateProductPort)
	svc := New(mockFind, mockUpdate)

	existingProduct := &domain.Product{
		ID:    "test-id",
		Name:  "Product",
		Price: 50.0,
	}

	name := "New Name"
	request := &Request{
		Name: &name,
	}

	mockFind.On("Execute", mock.Anything, mock.Anything).Return(existingProduct, nil)
	mockUpdate.On("Execute", mock.Anything, mock.Anything).Return(assert.AnError)

	err := svc.Execute(context.Background(), "test-id", request)

	var appErr *middleware.AppError
	assert.True(t, errors.As(err, &appErr))
	assert.Equal(t, 500, appErr.Status)
	mockFind.AssertExpectations(t)
	mockUpdate.AssertExpectations(t)
}
