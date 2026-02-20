package saveproduct

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/primo/create-update-product-api/internal/domain"
	"github.com/primo/create-update-product-api/internal/port/testutil"
	"github.com/stretchr/testify/assert"
)

// --- Integration Tests ---

func TestSaveProduct_Success(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	db := testutil.SetupTestDB(t)
	port := NewAdaptorPG(db)
	ctx := context.Background()

	now := time.Now()
	product := &domain.Product{
		ID:        uuid.New().String(),
		Name:      "Test Product",
		Price:     99.99,
		CreatedAt: now,
		UpdatedAt: now,
	}

	err := port.Execute(ctx, product)
	assert.NoError(t, err)

	// Verify by reading back
	var found domain.Product
	err = db.Where("id = ?", product.ID).First(&found).Error
	assert.NoError(t, err)
	assert.Equal(t, product.Name, found.Name)
	assert.Equal(t, product.Price, found.Price)
}

func TestSaveProduct_WithOptionalFields(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	db := testutil.SetupTestDB(t)
	port := NewAdaptorPG(db)
	ctx := context.Background()

	desc := "A great product"
	salePrice := 79.99
	now := time.Now()
	product := &domain.Product{
		ID:          uuid.New().String(),
		Name:        "Full Product",
		Description: &desc,
		SalePrice:   &salePrice,
		Price:       99.99,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	err := port.Execute(ctx, product)
	assert.NoError(t, err)

	var found domain.Product
	err = db.Where("id = ?", product.ID).First(&found).Error
	assert.NoError(t, err)
	assert.NotNil(t, found.Description)
	assert.Equal(t, desc, *found.Description)
	assert.NotNil(t, found.SalePrice)
	assert.Equal(t, salePrice, *found.SalePrice)
}
