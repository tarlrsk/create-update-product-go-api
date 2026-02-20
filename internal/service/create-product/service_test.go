package createproduct

import (
	"context"
	"errors"
	"testing"

	"github.com/primo/create-update-product-api/internal/domain"
	"github.com/primo/create-update-product-api/internal/middleware"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// --- Mock Port ---

type MockSaveProductPort struct {
	mock.Mock
}

func (m *MockSaveProductPort) Execute(ctx context.Context, product *domain.Product) error {
	args := m.Called(ctx, product)
	return args.Error(0)
}

// --- Tests ---

func TestCreateProduct_Success(t *testing.T) {
	mockPort := new(MockSaveProductPort)
	svc := New(mockPort)

	mockPort.On("Execute", mock.Anything, mock.AnythingOfType("*domain.Product")).Return(nil)

	price := 100.0
	request := &Request{
		Name:  "Test Product",
		Price: &price,
	}

	response, err := svc.Execute(context.Background(), request)

	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, "Test Product", response.Data2)
	assert.NotEmpty(t, response.Data1)
	mockPort.AssertExpectations(t)
}

func TestCreateProduct_WithOptionalFields(t *testing.T) {
	mockPort := new(MockSaveProductPort)
	svc := New(mockPort)

	mockPort.On("Execute", mock.Anything, mock.AnythingOfType("*domain.Product")).Return(nil)

	desc := "A great product"
	salePrice := 79.99
	price := 100.0
	request := &Request{
		Name:        "Test Product",
		Description: &desc,
		SalePrice:   &salePrice,
		Price:       &price,
	}

	response, err := svc.Execute(context.Background(), request)

	assert.NoError(t, err)
	assert.NotNil(t, response)
	mockPort.AssertExpectations(t)
}

func TestCreateProduct_EmptyName(t *testing.T) {
	mockPort := new(MockSaveProductPort)
	svc := New(mockPort)

	price := 100.0
	request := &Request{
		Name:  "",
		Price: &price,
	}

	response, err := svc.Execute(context.Background(), request)

	assert.Error(t, err)
	assert.Nil(t, response)
	var appErr *middleware.AppError
	assert.True(t, errors.As(err, &appErr))
	assert.Equal(t, 400, appErr.Status)
	assert.Equal(t, "INVALID_REQUEST", appErr.ErrorCode)
}

func TestCreateProduct_NilPrice(t *testing.T) {
	mockPort := new(MockSaveProductPort)
	svc := New(mockPort)

	request := &Request{
		Name:  "Test Product",
		Price: nil,
	}

	response, err := svc.Execute(context.Background(), request)

	assert.Error(t, err)
	assert.Nil(t, response)
	var appErr *middleware.AppError
	assert.True(t, errors.As(err, &appErr))
	assert.Equal(t, 400, appErr.Status)
}

func TestCreateProduct_PortError(t *testing.T) {
	mockPort := new(MockSaveProductPort)
	svc := New(mockPort)

	mockPort.On("Execute", mock.Anything, mock.AnythingOfType("*domain.Product")).
		Return(errors.New("db connection error"))

	price := 100.0
	request := &Request{
		Name:  "Test Product",
		Price: &price,
	}

	response, err := svc.Execute(context.Background(), request)

	assert.Error(t, err)
	assert.Nil(t, response)
	var appErr *middleware.AppError
	assert.True(t, errors.As(err, &appErr))
	assert.Equal(t, 500, appErr.Status)
	mockPort.AssertExpectations(t)
}
