package findproductbyid

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/primo/create-update-product-api/internal/domain"
	"github.com/primo/create-update-product-api/internal/port/testutil"
	"github.com/stretchr/testify/assert"
)

// --- Integration Tests ---

func TestFindProductByID_Success(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	db := testutil.SetupTestDB(t)
	port := NewAdaptorPG(db)
	product := testutil.SeedProduct(t, db)

	found, err := port.Execute(context.Background(), &Request{ID: product.ID})
	assert.NoError(t, err)
	assert.NotNil(t, found)
	assert.Equal(t, product.Name, found.Name)
	assert.Equal(t, product.Price, found.Price)
}

func TestFindProductByID_NotFound(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	db := testutil.SetupTestDB(t)
	port := NewAdaptorPG(db)

	found, err := port.Execute(context.Background(), &Request{ID: uuid.New().String()})
	assert.Nil(t, found)
	assert.ErrorIs(t, err, domain.ErrProductNotFound)
}

func TestFindProductByID_DBError(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	db := testutil.SetupTestDB(t)
	port := NewAdaptorPG(db)

	// Close the underlying connection to force a DB error
	sqlDB, err := db.DB()
	assert.NoError(t, err)
	sqlDB.Close()

	found, dbErr := port.Execute(context.Background(), &Request{ID: uuid.New().String()})
	assert.Nil(t, found)
	assert.Error(t, dbErr)
	assert.NotErrorIs(t, dbErr, domain.ErrProductNotFound)
}
