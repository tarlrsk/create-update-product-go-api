package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/primo/create-update-product-api/internal/domain"
	"github.com/primo/create-update-product-api/internal/middleware"
	createproduct "github.com/primo/create-update-product-api/internal/service/create-product"
	patchproduct "github.com/primo/create-update-product-api/internal/service/patch-product"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// --- Mock Services ---

type MockCreateProductService struct {
	mock.Mock
}

func (m *MockCreateProductService) Execute(ctx context.Context, request *createproduct.Request) (*createproduct.Response, error) {
	args := m.Called(ctx, request)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*createproduct.Response), args.Error(1)
}

type MockPatchProductService struct {
	mock.Mock
}

func (m *MockPatchProductService) Execute(ctx context.Context, id string, request *patchproduct.Request) error {
	args := m.Called(ctx, id, request)
	return args.Error(0)
}

// --- Test Helpers ---

func setupCreateTestRouter(h *CreateProductHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.ResponseMiddleware())
	r.POST("/product", h.Handle)
	return r
}

func setupPatchTestRouter(h *PatchProductHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.ResponseMiddleware())
	r.PATCH("/product/:id", h.Handle)
	return r
}

// ===================================================================
// Component Tests (E2E within service) — Full HTTP request/response
// ===================================================================

func TestNewRouter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	createHandler := NewCreateProductHandler(new(MockCreateProductService))
	patchHandler := NewPatchProductHandler(new(MockPatchProductService))

	router := NewRouter(createHandler, patchHandler)
	assert.NotNil(t, router)
}

func TestPatchProduct_E2E_EmptyID(t *testing.T) {
	mockSvc := new(MockPatchProductService)
	h := NewPatchProductHandler(mockSvc)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.ResponseMiddleware())
	// Register without :id param so c.Param("id") returns ""
	r.PATCH("/product", h.Handle)

	body := `{"name":"Updated"}`
	req := httptest.NewRequest(http.MethodPatch, "/product", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp middleware.APIResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.False(t, resp.Successful)
	assert.Equal(t, "INVALID_REQUEST", resp.ErrorCode)
}

// --- Create Product ---

func TestCreateProduct_E2E_Success(t *testing.T) {
	mockSvc := new(MockCreateProductService)
	h := NewCreateProductHandler(mockSvc)
	router := setupCreateTestRouter(h)

	response := &createproduct.Response{
		Data1: "test-uuid",
		Data2: "Test Product",
	}
	mockSvc.On("Execute", mock.Anything, mock.AnythingOfType("*createproduct.Request")).
		Return(response, nil)

	body := `{"name":"Test Product","price":99.99}`
	req := httptest.NewRequest(http.MethodPost, "/product", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp middleware.APIResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.True(t, resp.Successful)
	assert.Equal(t, "", resp.ErrorCode)
	assert.NotNil(t, resp.Data)

	data := resp.Data.(map[string]interface{})
	assert.Equal(t, "test-uuid", data["data1"])
	assert.Equal(t, "Test Product", data["data2"])

	mockSvc.AssertExpectations(t)
}

func TestCreateProduct_E2E_WithAllFields(t *testing.T) {
	mockSvc := new(MockCreateProductService)
	h := NewCreateProductHandler(mockSvc)
	router := setupCreateTestRouter(h)

	response := &createproduct.Response{
		Data1: "test-uuid",
		Data2: "Test Product",
	}
	mockSvc.On("Execute", mock.Anything, mock.AnythingOfType("*createproduct.Request")).
		Return(response, nil)

	body := `{"name":"Test Product","description":"A great product","sale_price":79.99,"price":99.99}`
	req := httptest.NewRequest(http.MethodPost, "/product", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp middleware.APIResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.True(t, resp.Successful)

	mockSvc.AssertExpectations(t)
}

func TestCreateProduct_E2E_InvalidInput(t *testing.T) {
	mockSvc := new(MockCreateProductService)
	h := NewCreateProductHandler(mockSvc)
	router := setupCreateTestRouter(h)

	mockSvc.On("Execute", mock.Anything, mock.AnythingOfType("*createproduct.Request")).
		Return(nil, middleware.NewBadRequest("INVALID_REQUEST"))

	body := `{"price":99.99}`
	req := httptest.NewRequest(http.MethodPost, "/product", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp middleware.APIResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.False(t, resp.Successful)
	assert.Equal(t, "INVALID_REQUEST", resp.ErrorCode)
	assert.Nil(t, resp.Data)
}

func TestCreateProduct_E2E_InvalidJSON(t *testing.T) {
	mockSvc := new(MockCreateProductService)
	h := NewCreateProductHandler(mockSvc)
	router := setupCreateTestRouter(h)

	body := `not valid json`
	req := httptest.NewRequest(http.MethodPost, "/product", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp middleware.APIResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.False(t, resp.Successful)
	assert.Equal(t, "INVALID_REQUEST", resp.ErrorCode)
}

func TestCreateProduct_E2E_InternalError(t *testing.T) {
	mockSvc := new(MockCreateProductService)
	h := NewCreateProductHandler(mockSvc)
	router := setupCreateTestRouter(h)

	mockSvc.On("Execute", mock.Anything, mock.AnythingOfType("*createproduct.Request")).
		Return(nil, middleware.NewInternalError(assert.AnError))

	body := `{"name":"Test Product","price":99.99}`
	req := httptest.NewRequest(http.MethodPost, "/product", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)

	var resp middleware.APIResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.False(t, resp.Successful)
	assert.Equal(t, "INTERNAL_ERROR", resp.ErrorCode)
}

// --- Patch Product ---

func TestPatchProduct_E2E_Success(t *testing.T) {
	mockSvc := new(MockPatchProductService)
	h := NewPatchProductHandler(mockSvc)
	router := setupPatchTestRouter(h)

	mockSvc.On("Execute", mock.Anything, "test-id", mock.AnythingOfType("*domain.PatchProductInput")).
		Return(nil)

	body := `{"name":"Updated Name"}`
	req := httptest.NewRequest(http.MethodPatch, "/product/test-id", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp middleware.APIResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.True(t, resp.Successful)
	assert.Equal(t, "", resp.ErrorCode)

	mockSvc.AssertExpectations(t)
}

func TestPatchProduct_E2E_NotFound(t *testing.T) {
	mockSvc := new(MockPatchProductService)
	h := NewPatchProductHandler(mockSvc)
	router := setupPatchTestRouter(h)

	mockSvc.On("Execute", mock.Anything, "nonexistent", mock.AnythingOfType("*domain.PatchProductInput")).
		Return(middleware.NewNotFound("PRODUCT_NOT_FOUND"))

	body := `{"name":"Updated"}`
	req := httptest.NewRequest(http.MethodPatch, "/product/nonexistent", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)

	var resp middleware.APIResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.False(t, resp.Successful)
	assert.Equal(t, "PRODUCT_NOT_FOUND", resp.ErrorCode)
}

func TestPatchProduct_E2E_InvalidJSON(t *testing.T) {
	mockSvc := new(MockPatchProductService)
	h := NewPatchProductHandler(mockSvc)
	router := setupPatchTestRouter(h)

	body := `invalid`
	req := httptest.NewRequest(http.MethodPatch, "/product/test-id", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp middleware.APIResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.False(t, resp.Successful)
	assert.Equal(t, "INVALID_REQUEST", resp.ErrorCode)
}

func TestPatchProduct_E2E_NullNameRejected(t *testing.T) {
	mockSvc := new(MockPatchProductService)
	h := NewPatchProductHandler(mockSvc)
	router := setupPatchTestRouter(h)

	mockSvc.On("Execute", mock.Anything, "test-id", mock.AnythingOfType("*domain.PatchProductInput")).
		Return(middleware.NewBadRequest("INVALID_REQUEST"))

	body := `{"name":null}`
	req := httptest.NewRequest(http.MethodPatch, "/product/test-id", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp middleware.APIResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.False(t, resp.Successful)
	assert.Equal(t, "INVALID_REQUEST", resp.ErrorCode)
}

func TestPatchProduct_E2E_NullPriceRejected(t *testing.T) {
	mockSvc := new(MockPatchProductService)
	h := NewPatchProductHandler(mockSvc)
	router := setupPatchTestRouter(h)

	mockSvc.On("Execute", mock.Anything, "test-id", mock.AnythingOfType("*domain.PatchProductInput")).
		Return(middleware.NewBadRequest("INVALID_REQUEST"))

	body := `{"price":null}`
	req := httptest.NewRequest(http.MethodPatch, "/product/test-id", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp middleware.APIResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.False(t, resp.Successful)
	assert.Equal(t, "INVALID_REQUEST", resp.ErrorCode)
}

func TestPatchProduct_E2E_NoFieldsToUpdate(t *testing.T) {
	mockSvc := new(MockPatchProductService)
	h := NewPatchProductHandler(mockSvc)
	router := setupPatchTestRouter(h)

	mockSvc.On("Execute", mock.Anything, "test-id", mock.AnythingOfType("*domain.PatchProductInput")).
		Return(middleware.NewBadRequest("INVALID_REQUEST"))

	body := `{}`
	req := httptest.NewRequest(http.MethodPatch, "/product/test-id", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp middleware.APIResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.False(t, resp.Successful)
	assert.Equal(t, "INVALID_REQUEST", resp.ErrorCode)
}

func TestPatchProduct_E2E_InternalError(t *testing.T) {
	mockSvc := new(MockPatchProductService)
	h := NewPatchProductHandler(mockSvc)
	router := setupPatchTestRouter(h)

	mockSvc.On("Execute", mock.Anything, "test-id", mock.AnythingOfType("*domain.PatchProductInput")).
		Return(middleware.NewInternalError(assert.AnError))

	body := `{"name":"Updated"}`
	req := httptest.NewRequest(http.MethodPatch, "/product/test-id", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)

	var resp middleware.APIResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.False(t, resp.Successful)
	assert.Equal(t, "INTERNAL_ERROR", resp.ErrorCode)
}

func TestPatchProduct_E2E_PartialUpdate(t *testing.T) {
	mockSvc := new(MockPatchProductService)
	h := NewPatchProductHandler(mockSvc)
	router := setupPatchTestRouter(h)

	mockSvc.On("Execute", mock.Anything, "test-id", mock.MatchedBy(func(input *domain.PatchProductInput) bool {
		return input.Price != nil && input.Name == nil && *input.Price == 150.0
	})).Return(nil)

	body := `{"price":150.0}`
	req := httptest.NewRequest(http.MethodPatch, "/product/test-id", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	mockSvc.AssertExpectations(t)
}
