package domain

import (
	"errors"
	"time"
)

// Domain errors
var (
	ErrProductNotFound  = errors.New("product not found")
	ErrNoFieldsToUpdate = errors.New("no fields to update")
	ErrInvalidInput     = errors.New("invalid input")
)

// Product represents a product entity in the domain.
type Product struct {
	ID          string   `gorm:"type:uuid;primaryKey"`
	Name        string   `gorm:"type:varchar(255);not null"`
	Description *string  `gorm:"type:text"`
	SalePrice   *float64 `gorm:"type:double precision;column:sale_price"`
	Price       float64  `gorm:"type:double precision;not null"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// TableName specifies the table name for GORM.
func (Product) TableName() string {
	return "products"
}

// PatchProductInput holds partial update data for a product.
// Nil pointer means the field was not sent (skip update).
type PatchProductInput struct {
	Name        *string  `json:"name"`
	Description *string  `json:"description"`
	SalePrice   *float64 `json:"sale_price"`
	Price       *float64 `json:"price"`
}

// HasUpdates returns true if at least one field is non-nil.
func (i *PatchProductInput) HasUpdates() bool {
	return i.Name != nil || i.Description != nil || i.SalePrice != nil || i.Price != nil
}

// Validate checks the business rules for patching a product.
func (i *PatchProductInput) Validate() error {
	if !i.HasUpdates() {
		return ErrNoFieldsToUpdate
	}
	if i.Name != nil && *i.Name == "" {
		return ErrInvalidInput
	}
	return nil
}
