package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func strPtr(s string) *string     { return &s }
func floatPtr(f float64) *float64 { return &f }

func TestPatchProductInput_Validate(t *testing.T) {
	tests := []struct {
		name    string
		input   PatchProductInput
		wantErr error
	}{
		{
			name:    "valid patch with name",
			input:   PatchProductInput{Name: strPtr("Updated")},
			wantErr: nil,
		},
		{
			name:    "no fields returns error",
			input:   PatchProductInput{},
			wantErr: ErrNoFieldsToUpdate,
		},
		{
			name:    "empty name returns error",
			input:   PatchProductInput{Name: strPtr("")},
			wantErr: ErrInvalidInput,
		},
		{
			name:    "multiple fields valid",
			input:   PatchProductInput{Name: strPtr("Updated"), Price: floatPtr(200.0)},
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Validate()
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestProduct_TableName(t *testing.T) {
	p := Product{}
	assert.Equal(t, "products", p.TableName())
}
