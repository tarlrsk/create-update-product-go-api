package testutil

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/primo/create-update-product-api/internal/domain"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// SetupTestDB starts (or reuses) a shared PostgreSQL container and returns
// a *gorm.DB ready for testing. The container is named so that all port
// packages reuse the same one during a single go test run instead of
// starting a new container per package or test.
//
// Each call truncates the products table to guarantee a clean state.
func SetupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	ctx := context.Background()

	req := testcontainers.ContainerRequest{
		Name:         "product-api-test-postgres",
		Image:        "postgres:15-alpine",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_USER":     "test",
			"POSTGRES_PASSWORD": "test",
			"POSTGRES_DB":       "testdb",
		},
		WaitingFor: wait.ForListeningPort("5432/tcp").WithStartupTimeout(60 * time.Second),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
		Reuse:            true,
	})
	require.NoError(t, err)

	host, err := container.Host(ctx)
	require.NoError(t, err)

	port, err := container.MappedPort(ctx, "5432")
	require.NoError(t, err)

	dsn := fmt.Sprintf("host=%s port=%s user=test password=test dbname=testdb sslmode=disable", host, port.Port())

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	// Run migrations from the project's migrations folder
	runMigrations(t, db)

	// Clean state for each test
	db.Exec("DELETE FROM products")

	t.Cleanup(func() {
		sqlDB, _ := db.DB()
		if sqlDB != nil {
			sqlDB.Close()
		}
		// Do not terminate the container - it is reused across packages.
	})

	return db
}

// runMigrations reads all .sql files from the project's migrations/ folder
// and executes them. The SQL files should be idempotent (use IF NOT EXISTS).
func runMigrations(t *testing.T, db *gorm.DB) {
	t.Helper()

	// Resolve project root relative to this source file
	_, thisFile, _, _ := runtime.Caller(0)
	projectRoot := filepath.Join(filepath.Dir(thisFile), "..", "..", "..")
	migrationsDir := filepath.Join(projectRoot, "migrations")

	entries, err := os.ReadDir(migrationsDir)
	require.NoError(t, err, "failed to read migrations directory")

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".sql" {
			continue
		}
		sql, err := os.ReadFile(filepath.Join(migrationsDir, entry.Name()))
		require.NoError(t, err, "failed to read migration file %s", entry.Name())
		result := db.Exec(string(sql))
		require.NoError(t, result.Error, "failed to execute migration %s", entry.Name())
	}
}

// SeedProduct inserts a basic product and returns it.
func SeedProduct(t *testing.T, db *gorm.DB) *domain.Product {
	t.Helper()
	now := time.Now()
	product := &domain.Product{
		ID:        uuid.New().String(),
		Name:      "Test Product",
		Price:     99.99,
		CreatedAt: now,
		UpdatedAt: now,
	}
	err := db.Create(product).Error
	require.NoError(t, err)
	return product
}
