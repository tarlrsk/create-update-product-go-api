package updateproduct

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/primo/create-update-product-api/internal/domain"
	"github.com/primo/create-update-product-api/internal/port/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func strPtr(s string) *string     { return &s }
func floatPtr(f float64) *float64 { return &f }

// --- Integration Tests ---

func TestUpdateProduct_Name(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	db := testutil.SetupTestDB(t)
	port := NewAdaptorPG(db)
	product := testutil.SeedProduct(t, db)

	err := port.Execute(context.Background(), &Request{
		ID:        product.ID,
		Name:      strPtr("Updated Product Name"),
		UpdatedAt: time.Now(),
	})
	assert.NoError(t, err)

	var found domain.Product
	db.Where("id = ?", product.ID).First(&found)
	assert.Equal(t, "Updated Product Name", found.Name)
	assert.Equal(t, 99.99, found.Price) // unchanged
}

func TestUpdateProduct_MultipleFields(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	db := testutil.SetupTestDB(t)
	port := NewAdaptorPG(db)
	product := testutil.SeedProduct(t, db)

	newDesc := "New description"
	err := port.Execute(context.Background(), &Request{
		ID:          product.ID,
		Name:        strPtr("Updated Name"),
		Price:       floatPtr(199.99),
		Description: &newDesc,
		UpdatedAt:   time.Now(),
	})
	assert.NoError(t, err)

	var found domain.Product
	db.Where("id = ?", product.ID).First(&found)
	assert.Equal(t, "Updated Name", found.Name)
	assert.Equal(t, 199.99, found.Price)
	assert.NotNil(t, found.Description)
	assert.Equal(t, "New description", *found.Description)
}

func TestUpdateProduct_SkipUndefinedFields(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	db := testutil.SetupTestDB(t)
	port := NewAdaptorPG(db)

	// Create product with description
	desc := "Original Description"
	salePrice := 50.0
	now := time.Now()
	product := &domain.Product{
		ID:          uuid.New().String(),
		Name:        "Product With Desc",
		Description: &desc,
		SalePrice:   &salePrice,
		Price:       100.0,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	err := db.Create(product).Error
	require.NoError(t, err)

	// Set description and sale_price to null
	err = port.Execute(context.Background(), &Request{
		ID:        product.ID,
		UpdatedAt: time.Now(),
	})
	assert.NoError(t, err)

	var found domain.Product
	db.Where("id = ?", product.ID).First(&found)
	// Fields not sent stay unchanged
	assert.NotNil(t, found.Description)
	assert.NotNil(t, found.SalePrice)
	assert.Equal(t, 100.0, found.Price) // unchanged
}

func TestUpdateProduct_NotFound(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	db := testutil.SetupTestDB(t)
	port := NewAdaptorPG(db)

	err := port.Execute(context.Background(), &Request{
		ID:        uuid.New().String(),
		Name:      strPtr("Updated"),
		UpdatedAt: time.Now(),
	})
	assert.ErrorIs(t, err, domain.ErrProductNotFound)
}

func TestUpdateProduct_DBError(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	db := testutil.SetupTestDB(t)
	port := NewAdaptorPG(db)

	// Close the underlying connection to force a DB error
	sqlDB, err := db.DB()
	assert.NoError(t, err)
	sqlDB.Close()

	dbErr := port.Execute(context.Background(), &Request{
		ID:        uuid.New().String(),
		Name:      strPtr("Updated"),
		UpdatedAt: time.Now(),
	})
	assert.Error(t, dbErr)
	assert.NotErrorIs(t, dbErr, domain.ErrProductNotFound)
}
